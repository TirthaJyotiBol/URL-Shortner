package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)


func SendClicksEvent(payload ClicksEvent) {
	producer:= CreateClicksProducer();
	
	jsonBytes,err:= json.Marshal(payload);
	if err!= nil{
		log.Println("Error in decoding payload.....",payload);
		return;
	}

	err = producer.WriteMessages(
		context.Background(),
		kafka.Message{
			Value: jsonBytes,
		},
	);

	if err!= nil{
		log.Println("Error in writing in kafka....")
		return;
	}

	log.Println("Written in kafka successfuly")
	defer producer.Close();
}