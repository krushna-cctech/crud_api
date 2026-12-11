package model

import "time"

type Todo struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Discription string    `json:"discription"`
	
	Created_at  time.Time `json:"created_at"`
	Deleted_at  time.Time `json:"deleted_at"`
}
