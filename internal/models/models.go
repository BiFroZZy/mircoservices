package models

import (
	"time"
	"github.com/google/uuid"
)

type User struct{
	ID 			uuid.UUID
	Name 		string
	RegDate 	time.Time
	Order
}

type Order struct{
	ID 			uuid.UUID
	Date 		time.Time
	Description string
}