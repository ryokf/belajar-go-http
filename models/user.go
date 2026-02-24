package models

type User struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Name string `json:"name"`
	Job string `json:"job"`
	Age int `json:"age"`
}