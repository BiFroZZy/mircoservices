package models

import (
	"time"
	"github.com/google/uuid"
)

type User struct{
	ID 			uuid.UUID
	Name 		string
	RegDate 	time.Time
}

type Order struct{
	ID 			uuid.UUID
	Name 		string
	Date 		time.Time
	Description string
}