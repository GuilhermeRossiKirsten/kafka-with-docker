package main

import (
	"fmt"
	"github.com/IBM/sarama"
)

func main() {
	fmt.Println("Hello, World!")
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true

	consumer, err := sarama.NewConsumer([]string{"localhost:9092"}, config)
	if err != nil {
		panic(err)
	}
	defer consumer.Close()

	partitionConsumer, err := consumer.ConsumePartition("test-topic", 0, sarama.OffsetOldest)
	if err != nil {
		panic(err)
	}
	defer partitionConsumer.Close()

	for {
		select {
		case msg := <-partitionConsumer.Messages():
			fmt.Printf("Received message: %s - Key: %d\n", string(msg.Value), int(msg.Offset))
		case err := <-partitionConsumer.Errors():
			fmt.Printf("Error: %s\n", err.Err)
		}
	}
}
