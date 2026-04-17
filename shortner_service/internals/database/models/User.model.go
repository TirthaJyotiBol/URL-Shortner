package models

type User struct {
	ID     int    `gorm:"column:id"`
	Name   string `gorm:"column:name"`
	Status int    `gorm:"column:status"`
}

type ApiKeys struct {
	ID     int    `gorm:"column:id"`
	UserId string `gorm:"column:user_id"`
	ApiKey string    `gorm:"column:api_key"`
}
