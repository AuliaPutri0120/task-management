package dto

import "time"

type TaskRequest struct {
	Title       string  `json:"title" binding:"required,max=200"`
	Description *string `json:"description"`
	CategoryID  *int64  `json:"category_id"`
	Priority    string  `json:"priority"`
	Status      string  `json:"status"`
	DueDate     *string `json:"due_date"`
}

type TaskQuery struct {
	Page       int
	Limit      int
	Search     string
	Status     string
	Priority   string
	CategoryID int64
	SortBy     string
	SortOrder  string
}

type TaskResponse struct {
	ID          int64     `json:"id"`
	CategoryID  *int64    `json:"category_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"`
	DueDate     *string   `json:"due_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TaskListResponse struct {
	Data       []TaskResponse `json:"data"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}
