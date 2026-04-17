package repo;

import (
	events "clicks_tracker/Events"
	"clicks_tracker/internals/database/connection"
	"time"

	"context"
	"log"
)

func InsertClicks(event *events.ClicksEvent) {
	log.Println("Incoming Event",event);
	
	conn, err := connection.ClickhouseClicksConnection()
	if err != nil {
		log.Println("Error in creating clickhouse connection:", err)
		return
	}
	defer conn.Close()

	batch, err := conn.PrepareBatch(context.Background(),
		"INSERT INTO shortner_url.clicks (alias, browser, kafka_datetime, devices)")
	if err != nil {
		log.Println("Error in preparing batch:", err)
		return
	}

	t, err := time.Parse(time.RFC3339, event.DateTime)
	if err != nil {
		log.Println("Error parsing datetime:", err)
		return
	}

	err = batch.Append(event.Alias, event.Browser, t, event.Device)
	if err != nil {
		log.Println("Error appending to batch:", err)
		return
	}

	if err := batch.Send(); err != nil {
		log.Println("Error sending batch:", err)
		return
	}

	log.Println("Inserted click successfully:", event.Alias)
}

// todo:
// need to store clicks in clcickhouse
