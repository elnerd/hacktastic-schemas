package main

import (
	"context"
	"fmt"
	"hacktastic-schemas/pkg/hacktastic"
	nmap_v1 "hacktastic-schemas/pkg/models/nmap/v1"
	"hacktastic-schemas/pkg/mq/nats"
	"log"
	"time"
)

func callback(ctx context.Context, msg nmap_v1.NmapResult) {
	fmt.Printf("Received nmap result: %+v\n", msg)
}

func main() {
	// 1. Register the NATS provider
	// The NATS server is started by docker-compose on localhost:4222
	provider, err := nats.NewNatsProvider("nats://localhost:4222")
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer provider.Close()

	hacktastic.RegisterProvider(provider)

	// 2. Use the high-level API to subscribe
	// This will also ensure the stream exists in NATS JetStream
	fmt.Println("Subscribing to nmap results...")
	hacktastic.On(nmap_v1.Topic, "nats-example-group", callback)

	// 3. Use the high-level API to publish
	fmt.Println("Publishing an empty nmap result...")
	err = hacktastic.Publish(context.Background(), nmap_v1.Topic, nmap_v1.NmapResult{
		ID:   1,
		When: time.Now(),
	})
	if err != nil {
		log.Fatalf("Failed to publish: %v", err)
	}

	// Wait a bit to receive the message
	time.Sleep(2 * time.Second)
	fmt.Println("Done.")
}
