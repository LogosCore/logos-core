package messaging

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/wagslane/go-rabbitmq"
	"go.uber.org/zap"
)

// Dead letters (docs: contracts/amqp-conventions, Reliability).
//
// logos.core.rpc sends what it does not take to logos.dlx: a request core
// refused (one it cannot parse, one with no reply_to: handleDelivery warned
// as it refused it) and a request that expired in the queue unread (modules
// publish theirs with the call's deadline as expiration, so they expire while
// core is away). Core declares the exchange and a queue behind it, both
// durable, through a consumer on the RPC server's connection: go-rabbitmq
// declares them again whenever it reconnects, so a broker that came back
// without its state has them as soon as it has logos.core.rpc. Core reads the
// queue and logs each dead letter: a refused one as a warning, with what it
// was; an expired one at debug, as a request that waited out core's restart
// is no fault. While core is away the queue keeps the newest
// deadLetterMaxLen.
const (
	deadLetterQueue   = "logos.dlx"
	deadLetterMaxLen  = 10000
	deadLetterExcerpt = 256
)

// deadLetter is what core logs of one.
type deadLetter struct {
	// Reason is RabbitMQ's: rejected, expired, maxlen or delivery_limit.
	Reason string
	// Queue is the queue it died in (logos.core.rpc).
	Queue string
	// Type, CorrelationID and Instance are its envelope's, when it is one.
	Type, CorrelationID, Instance string
	Bytes                         int
	// Excerpt is the start of a body that is no envelope: what core could
	// not parse. An envelope's payload is never logged.
	Excerpt string
}

// deadLetterOf reads a dead letter's headers (the first death's reason and
// queue, which RabbitMQ sets as x-first-death-*, else the x-death list) and
// body.
func deadLetterOf(h amqp.Table, body []byte) deadLetter {
	d := deadLetter{Reason: str(h["x-first-death-reason"]), Queue: str(h["x-first-death-queue"]), Bytes: len(body)}
	if d.Reason == "" {
		if deaths, ok := h["x-death"].([]any); ok && len(deaths) > 0 {
			if first, ok := deaths[0].(amqp.Table); ok {
				d.Reason, d.Queue = str(first["reason"]), str(first["queue"])
			}
		}
	}
	var env Envelope
	if err := json.Unmarshal(body, &env); err == nil && env.Type != "" {
		d.Type, d.CorrelationID, d.Instance = env.Type, env.CorrelationID, env.Source.Instance
		return d
	}
	d.Excerpt = excerpt(body, deadLetterExcerpt)
	return d
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// excerpt is the start of body, at most n bytes, cut at a rune and quoted.
func excerpt(body []byte, n int) string {
	if len(body) > n {
		body = body[:n]
		for len(body) > 0 && !utf8.Valid(body) {
			body = body[:len(body)-1]
		}
	}
	return fmt.Sprintf("%q", body)
}

// startDeadLetters declares logos.dlx and its queue and logs what comes.
func (s *RPCServer) startDeadLetters() error {
	consumer, err := rabbitmq.NewConsumer(
		s.conn,
		deadLetterQueue,
		rabbitmq.WithConsumerOptionsExchangeName(deadLetterXName),
		rabbitmq.WithConsumerOptionsExchangeKind("fanout"),
		rabbitmq.WithConsumerOptionsExchangeDurable,
		rabbitmq.WithConsumerOptionsExchangeDeclare,
		rabbitmq.WithConsumerOptionsRoutingKey(""),
		rabbitmq.WithConsumerOptionsQueueDurable,
		rabbitmq.WithConsumerOptionsQueueArgs(rabbitmq.Table{"x-max-length": deadLetterMaxLen}),
	)
	if err != nil {
		return fmt.Errorf("dead-letter consumer: %w", err)
	}
	s.deadLetters = consumer
	go func() {
		runErr := consumer.Run(func(d rabbitmq.Delivery) rabbitmq.Action {
			s.logDeadLetter(deadLetterOf(d.Headers, d.Body))
			return rabbitmq.Ack
		})
		if runErr != nil {
			s.logger.Error("dead-letter consumer stopped", zap.Error(runErr))
		}
	}()
	return nil
}

func (s *RPCServer) logDeadLetter(d deadLetter) {
	fields := []zap.Field{zap.String("reason", d.Reason), zap.String("queue", d.Queue), zap.Int("bytes", d.Bytes)}
	if d.Type != "" {
		fields = append(fields, zap.String("type", d.Type), zap.String("correlation_id", d.CorrelationID), zap.String("instance", d.Instance))
	} else {
		fields = append(fields, zap.String("body_start", d.Excerpt))
	}
	if d.Reason == "expired" {
		s.logger.Debug("dead letter: a request expired before core read it", fields...)
		return
	}
	s.logger.Warn("dead letter: a request core did not take", fields...)
}
