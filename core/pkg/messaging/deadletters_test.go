package messaging

import (
	"strings"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestDeadLetterOfAnEnvelope(t *testing.T) {
	body := []byte(`{"message_id":"m","correlation_id":"c-1","type":"module.heartbeat","version":"1","timestamp":"t",` +
		`"source":{"service":"channel","instance":"http-local"},"payload":{"secret":"kept out"}}`)
	d := deadLetterOf(amqp.Table{"x-first-death-reason": "expired", "x-first-death-queue": "logos.core.rpc"}, body)
	want := deadLetter{Reason: "expired", Queue: "logos.core.rpc", Type: "module.heartbeat", CorrelationID: "c-1",
		Instance: "http-local", Bytes: len(body)}
	if d != want {
		t.Fatalf("dead letter = %+v, want %+v", d, want)
	}
}

func TestDeadLetterOfWhatIsNoEnvelope(t *testing.T) {
	body := []byte(strings.Repeat("é", 200)) // 400 bytes, two a rune
	d := deadLetterOf(amqp.Table{"x-death": []any{amqp.Table{"reason": "rejected", "queue": "logos.core.rpc"}}}, body)
	if d.Reason != "rejected" || d.Queue != "logos.core.rpc" || d.Type != "" || d.Bytes != 400 {
		t.Fatalf("dead letter = %+v", d)
	}
	if want := `"` + strings.Repeat("é", 128) + `"`; d.Excerpt != want {
		t.Fatalf("excerpt = %s, want the first 256 bytes whole", d.Excerpt)
	}
}
