package dto

type AdminDashboardResponse struct {
	TotalUsers        int                 `json:"total_users"`
	ActiveUsers       int                 `json:"active_users"`
	InactiveUsers     int                 `json:"inactive_users"`
	TotalAdmins       int                 `json:"total_admins"`
	NewUsersLast7Days int                 `json:"new_users_last_7_days"`
	TotalTasks        int                 `json:"total_tasks"`
	Todo              int                 `json:"todo"`
	InProgress        int                 `json:"in_progress"`
	Done              int                 `json:"done"`
	LatestUsers       []AdminUserResponse `json:"latest_users"`
}
