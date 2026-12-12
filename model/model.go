package model

import "time"

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone 	Status = "done"
}


type Todo struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status Status  `json:"status"`
	Created_at  time.Time `json:"created_at"`
	Deleted_at  *time.Time `json:"deleted_at,omitempty"`
}

