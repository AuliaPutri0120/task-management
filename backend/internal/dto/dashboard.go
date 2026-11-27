package dto

type DashboardResponse struct {
	TotalTasks    int            `json:"total_tasks"`
	Todo          int            `json:"todo"`
	InProgress    int            `json:"in_progress"`
	Done          int            `json:"done"`
	UpcomingTasks []TaskResponse `json:"upcoming_tasks"`
	RecentTasks   []TaskResponse `json:"recent_tasks"`
}
