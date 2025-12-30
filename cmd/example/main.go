package main

import (
	"context"
	"fmt"
	"hacktastic-schemas/pkg/hacktastic"
	nmap_v1 "hacktastic-schemas/pkg/models/nmap/v1"
	"hacktastic-schemas/pkg/topics"
)

// DummyProvider implements hacktastic.MQProvider for demonstration.
type DummyProvider struct{}

func (d *DummyProvider) Subscribe(ctx context.Context, topic topics.TopicInfo, groupID string, handler func([]byte)) error {
	fmt.Printf("Subscribed to %s with group %s\n", topic.FullTopicName(), groupID)
	return nil
}

func (d *DummyProvider) Publish(ctx context.Context, topic topics.TopicInfo, data []byte) error {
	fmt.Printf("Published to %s\n", topic.FullTopicName())
	return nil
}

func callback(ctx context.Context, msg nmap_v1.NmapResult) {
	fmt.Println("Received nmap result")
}

func main() {
	// 1. Register a provider (Kafka or NATS implementation)
	// To use NATS:
	// provider, err := nats.NewNatsProvider("nats://localhost:4222")
	// if err != nil {
	// 	panic(err)
	// }
	// hacktastic.RegisterProvider(provider)

	hacktastic.RegisterProvider(&DummyProvider{})

	// 2. Use the high-level API to subscribe
	// The type of 'msg' in callback is automatically inferred/checked via generics.
	hacktastic.On(nmap_v1.Topic, "example-group", callback)

	// 3. Use the high-level API to publish
	hacktastic.Publish(context.Background(), nmap_v1.Topic, nmap_v1.NmapResult{})
}
