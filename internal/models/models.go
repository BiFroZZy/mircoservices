package models

import (
	"time"
)

type User struct{
	Name string
	
}

type Order struct{
	Date time.Time
	Description string

}