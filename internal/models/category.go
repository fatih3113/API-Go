package models

import "time"

type Category struct {
	Id			uint	`gorm:"primaryKey" json:"id"`
	Name 		string	`gorm:"size:100;uniqueIndex;not null" json:"name"`
	Description	string	`gorm:"type:text" json:"description"`
	Products	[]Product	`json:"products,omitempty"`
	CreatedAt	time.Time	`json:"created_at"`
	Updatedat 	time.Time	`json:"created_at"`
}