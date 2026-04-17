package kafka

import (
	events "clicks_tracker/Events"
	repo "clicks_tracker/internals/Repo"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"
)

func ReadClicksEvents() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	broker := os.Getenv("KAFKA_BROKER")
	topic := os.Getenv("CLICKS_TOPIC")
	groupID := "clicks-consumer-group"

	if broker == "" || topic == "" {
		log.Fatalf("Missing KAFKA_BROKER or CLICKS_TOPIC in .env")
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{broker},
		Topic:          topic,
		GroupID:        groupID,
		StartOffset:    kafka.FirstOffset,
		CommitInterval: time.Second,
	})
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Error reading message: %v", err)
			continue
		}

		var event events.ClicksEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("Failed to unmarshal ClicksEvent: %v", err)
			continue
		}
		// insert event to kafka
		repo.InsertClicks(&event)
		fmt.Printf("Received ClicksEvent: %+v\n", event)
	}
}
