package kafka

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"
)

// helper function that is used to create connection to producer
func createProducer(brokers []string, topic string) *kafka.Writer {
	conn := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  brokers,
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	})
	return conn
}

// clicks kafka connection
func CreateClicksProducer() *kafka.Writer{
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	brokers := os.Getenv("KAFKA_BROKER")
	topics:= os.Getenv("CLICKS_TOPIC");

	producer:= createProducer([]string{brokers},topics);
	return producer;
}
