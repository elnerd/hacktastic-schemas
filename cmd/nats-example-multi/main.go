package main

import (
	"context"
	"fmt"
	"hacktastic-schemas/pkg/hacktastic"
	nmap_v1 "hacktastic-schemas/pkg/models/nmap/v1"
	"hacktastic-schemas/pkg/mq/nats"
	"log"
	"sync"
	"time"
)

func main() {
	// 1. Register the NATS provider
	// The NATS server is started by docker-compose on localhost:4222
	provider, err := nats.NewNatsProvider("nats://localhost:4222")
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer provider.Close()

	hacktastic.RegisterProvider(provider)

	const totalMessages = 10
	var wg sync.WaitGroup
	wg.Add(totalMessages)

	// Define a shared group ID for load balancing
	// We use a unique ID for each run to avoid receiving messages from previous runs
	groupID := fmt.Sprintf("multi-consumer-group-%d", time.Now().UnixNano())

	// 2. Start two consumers
	createConsumer := func(id int) {
		fmt.Printf("Consumer %d: Subscribing to nmap results...\n", id)
		hacktastic.On(nmap_v1.Topic, groupID, func(ctx context.Context, msg nmap_v1.NmapResult) {
			fmt.Printf("Consumer %d received message %d\n", id, msg.ID)
			wg.Done()
		})
	}

	createConsumer(1)
	createConsumer(2)

	// 3. Publish 10 messages
	fmt.Printf("Producer: Publishing %d messages...\n", totalMessages)
	for i := 1; i <= totalMessages; i++ {
		err = hacktastic.Publish(context.Background(), nmap_v1.Topic, nmap_v1.NmapResult{
			ID:   i,
			When: time.Now(),
		})
		if err != nil {
			log.Fatalf("Failed to publish message %d: %v", i, err)
		}
	}

	// Wait for all messages to be processed
	wg.Wait()
	fmt.Println("All messages processed. Done.")
}
