package main

import (
	"fmt"

	"github.com/IBM/sarama"
)

func main() {
	fmt.Println("Hello, World!")
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer([]string{"localhost:9092"}, config)
	if err != nil {
		panic(err)
	}
	defer producer.Close()

	for {

		msg := &sarama.ProducerMessage{
			Topic: "test-topic",
			Value: sarama.StringEncoder("Hello, Kafka!"),
		}

		partition, offset, err := producer.SendMessage(msg)
		if err != nil {
			panic(err)
		}

		fmt.Printf("Message is stored in topic(%s)/partition(%d)/offset(%d)\n", "test-topic", partition, offset)
	}

}
