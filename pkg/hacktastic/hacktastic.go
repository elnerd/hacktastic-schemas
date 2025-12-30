package hacktastic

import (
	"context"
	"encoding/json"
	"hacktastic-schemas/pkg/topics"
)

var defaultProvider MQProvider

// MQProvider is an interface that the underlying MQ (Kafka/NATS) should implement.
type MQProvider interface {
	Subscribe(ctx context.Context, topic topics.TopicInfo, groupID string, handler func([]byte)) error
	Publish(ctx context.Context, topic topics.TopicInfo, data []byte) error
}

// RegisterProvider sets the global MQ provider.
func RegisterProvider(provider MQProvider) {
	defaultProvider = provider
}

// On is a helper function to subscribe to a topic using its definition.
func On[T any](topic topics.TopicConfiguration[T], groupID string, callback func(context.Context, T)) {
	if defaultProvider == nil {
		panic("no MQ provider registered")
	}

	// In a real implementation, you would:
	// 1. Subscribe to topic.
	// 2. Unmarshal the []byte to T.
	// 3. Call the callback.
	defaultProvider.Subscribe(context.Background(), topic.TopicInfo, groupID, func(data []byte) {
		var msg T
		if err := json.Unmarshal(data, &msg); err != nil {
			// Handle error
			return
		}
		callback(context.Background(), msg)
	})
}

// Publish is a helper function to send data to a topic.
func Publish[T any](ctx context.Context, topic topics.TopicConfiguration[T], data T) error {
	if defaultProvider == nil {
		panic("no MQ provider registered")
	}

	marshaledData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return defaultProvider.Publish(ctx, topic.TopicInfo, marshaledData)
}
