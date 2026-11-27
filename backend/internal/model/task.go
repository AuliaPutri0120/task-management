package model

import "time"

type Task struct {
	ID          int64
	UserID      int64
	CategoryID  *int64
	Title       string
	Description *string
	Priority    string
	Status      string
	DueDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
