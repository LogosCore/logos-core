package messaging

import (
	"fmt"

	"github.com/logoscore/logos-golang-protocol/protocol"
	amqp "github.com/rabbitmq/amqp091-go"
)

// sharedModuleExchanges are the durable direct exchanges shared between core
// and modules. Core declares them eagerly at startup so modules do not need
// RabbitMQ configure permission on shared exchanges in strict auth mode.
var sharedModuleExchanges = []string{
	coreRPCExchange,
	"logos." + protocol.ServiceChannel + ".rpc",
	"logos." + protocol.ServiceFactory + ".rpc",
	protocol.LogsExchange,
}

// EnsureSharedExchanges idempotently declares all shared control-plane direct
// exchanges on the RabbitMQ broker.
func EnsureSharedExchanges(cfg Config) error {
	conn, err := amqp.Dial(cfg.amqpURL())
	if err != nil {
		return fmt.Errorf("dial rabbitmq for topology: %w", err)
	}
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open channel for topology: %w", err)
	}
	defer func() { _ = ch.Close() }()

	for _, name := range sharedModuleExchanges {
		if err := ch.ExchangeDeclare(name, "direct", true, false, false, false, nil); err != nil {
			return fmt.Errorf("declare exchange %q: %w", name, err)
		}
	}
	return nil
}
