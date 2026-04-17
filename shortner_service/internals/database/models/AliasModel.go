package models

import "time"

type Alias struct {
	Id     int    `gorm:"column:id"`
	Url    string `gorm:"column:url"`
	Status int    `gorm:"column:status"`
	UserId string `gorm:"column:user_id"`
	Alias  string `gorm:"column:alias"`
}

func (Alias) TableName() string {
	return "url_alias"
}

// for mongo-db storage
type AliasMapping struct {
	Alias     string    `bson:"alias"`
	LongURL   string    `bson:"long_url"`
	CreatedAt time.Time `bson:"created_at"`
	UserId    string    `bson:"user_id"`
	Status    int       `bson:"status"`
}
