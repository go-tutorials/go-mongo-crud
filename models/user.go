package models

import (
	"time"
)

type User struct {
	ID          string    `json:"id" bson:"_id,omitempty"`
	Username    string    `json:"username" bson:"username"`
	Email       string    `json:"email" bson:"email"`
	Phone       string    `json:"phone" bson:"phone"`
	DateOfBirth time.Time `json:"dateOfBirth" bson:"dateOfBirth"`
}
