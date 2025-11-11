package models

import "time"

type User struct {
	ID    string    `json:"customId,omitempty" bson:"customId,omitempty"`
	Name  string    `json:"name" bson:"name"`
	Email string    `json:"email" bson:"email"`
	Age   int       `json:"age" bson:"age"`
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
}
