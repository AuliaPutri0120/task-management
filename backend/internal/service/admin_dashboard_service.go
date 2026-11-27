package service

import (
	"context"

	"task-management/internal/dto"
	"task-management/internal/repository"
)

type AdminDashboardService struct {
	users *repository.UserRepository
	tasks *repository.TaskRepository
}

func NewAdminDashboardService(users *repository.UserRepository, tasks *repository.TaskRepository) *AdminDashboardService {
	return &AdminDashboardService{users: users, tasks: tasks}
}

func (s *AdminDashboardService) Get(ctx context.Context) (*dto.AdminDashboardResponse, error) {
	stats, err := s.users.Stats(ctx)
	if err != nil {
		return nil, err
	}

	counts, err := s.tasks.CountAllByStatus(ctx)
	if err != nil {
		return nil, err
	}

	latest, _, err := s.users.List(ctx, repository.UserFilter{
		SortBy:    "created_at",
		SortOrder: "DESC",
		Limit:     5,
		Offset:    0,
	})
	if err != nil {
		return nil, err
	}

	latestRes := make([]dto.AdminUserResponse, 0, len(latest))
	for i := range latest {
		latestRes = append(latestRes, toAdminUserResponse(&latest[i]))
	}

	return &dto.AdminDashboardResponse{
		TotalUsers:        stats.Total,
		ActiveUsers:       stats.Active,
		InactiveUsers:     stats.Inactive,
		TotalAdmins:       stats.Admins,
		NewUsersLast7Days: stats.NewLast7Days,
		TotalTasks:        counts["TODO"] + counts["IN_PROGRESS"] + counts["DONE"],
		Todo:              counts["TODO"],
		InProgress:        counts["IN_PROGRESS"],
		Done:              counts["DONE"],
		LatestUsers:       latestRes,
	}, nil
}
