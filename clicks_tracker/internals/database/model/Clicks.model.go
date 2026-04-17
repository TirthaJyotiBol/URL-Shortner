package model

import "time"

type ClicksEvent struct {
    ID              uint64    `json:"id"`
    Alias           string    `json:"alias"`
    Browser         string    `json:"browser"`
    KafkaDateTime   time.Time `json:"kafka_datetime"`
    CurrentDateTime time.Time `json:"current_datetime"` 
    Devices         string    `json:"devices"`
}
