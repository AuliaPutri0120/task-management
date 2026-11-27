package dto

type AdminTaskQuery struct {
	Page      int
	Limit     int
	Search    string
	Status    string
	Priority  string
	UserID    int64
	SortBy    string
	SortOrder string
}

type AdminTaskResponse struct {
	TaskResponse
	UserID    int64  `json:"user_id"`
	OwnerName string `json:"owner_name"`
}

type AdminTaskListResponse struct {
	Data       []AdminTaskResponse `json:"data"`
	Total      int                 `json:"total"`
	Page       int                 `json:"page"`
	Limit      int                 `json:"limit"`
	TotalPages int                 `json:"total_pages"`
}
