package nats

import (
	"context"
	"hacktastic-schemas/pkg/topics"

	"github.com/nats-io/nats.go"
)

// NatsProvider implements hacktastic.MQProvider using NATS JetStream.
type NatsProvider struct {
	nc *nats.Conn
	js nats.JetStreamContext
}

// NewNatsProvider creates a new NatsProvider.
func NewNatsProvider(url string) (*NatsProvider, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, err
	}
	return &NatsProvider{nc: nc, js: js}, nil
}

// Close closes the NATS connection.
func (p *NatsProvider) Close() {
	p.nc.Close()
}

func (p *NatsProvider) ensureStream(topic topics.TopicInfo) error {
	fullTopicName := topic.FullTopicName()

	// Check if stream exists
	_, err := p.js.StreamInfo(fullTopicName)
	if err != nil {
		// Stream doesn't exist or other error, try to create it
		_, err = p.js.AddStream(&nats.StreamConfig{
			Name:     fullTopicName,
			Subjects: []string{fullTopicName},
			MaxBytes: topic.MaxStorageSize,
			MaxAge:   topic.MaxRetentionTime,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Subscribe subscribes to a topic using NATS JetStream.
// If groupID is provided, it uses it as a durable consumer name and queue group for load balancing.
func (p *NatsProvider) Subscribe(ctx context.Context, topic topics.TopicInfo, groupID string, handler func([]byte)) error {
	if err := p.ensureStream(topic); err != nil {
		return err
	}

	fullTopicName := topic.FullTopicName()

	var opts []nats.SubOpt
	// For resumable delivery, we should use a durable consumer.
	// If groupID is provided, we use it as the durable name.
	if groupID != "" {
		opts = append(opts, nats.Durable(groupID))
	}

	// Use ManualAck for reliable delivery
	opts = append(opts, nats.ManualAck())

	// Start by only receiving new messages by default
	opts = append(opts, nats.DeliverNew())

	// JetStream QueueSubscribe allows multiple workers to share the load.
	_, err := p.js.QueueSubscribe(fullTopicName, groupID, func(msg *nats.Msg) {
		handler(msg.Data)
		msg.Ack()
	}, opts...)

	return err
}

// Publish publishes a message to a topic using NATS JetStream.
func (p *NatsProvider) Publish(ctx context.Context, topic topics.TopicInfo, data []byte) error {
	if err := p.ensureStream(topic); err != nil {
		return err
	}

	fullTopicName := topic.FullTopicName()
	_, err := p.js.Publish(fullTopicName, data, nats.Context(ctx))
	return err
}
