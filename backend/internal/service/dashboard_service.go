package service

import (
	"context"

	"task-management/internal/dto"
	"task-management/internal/model"
	"task-management/internal/repository"
)

type DashboardService struct {
	tasks *repository.TaskRepository
}

func NewDashboardService(tasks *repository.TaskRepository) *DashboardService {
	return &DashboardService{tasks: tasks}
}

func toTaskResponses(tasks []model.Task) []dto.TaskResponse {
	res := make([]dto.TaskResponse, 0, len(tasks))
	for i := range tasks {
		res = append(res, toTaskResponse(&tasks[i]))
	}
	return res
}

func (s *DashboardService) Get(ctx context.Context, userID int64) (*dto.DashboardResponse, error) {
	counts, err := s.tasks.CountByStatus(ctx, userID)
	if err != nil {
		return nil, err
	}

	upcoming, err := s.tasks.Upcoming(ctx, userID, 5)
	if err != nil {
		return nil, err
	}

	recent, err := s.tasks.Recent(ctx, userID, 5)
	if err != nil {
		return nil, err
	}

	return &dto.DashboardResponse{
		TotalTasks:    counts["TODO"] + counts["IN_PROGRESS"] + counts["DONE"],
		Todo:          counts["TODO"],
		InProgress:    counts["IN_PROGRESS"],
		Done:          counts["DONE"],
		UpcomingTasks: toTaskResponses(upcoming),
		RecentTasks:   toTaskResponses(recent),
	}, nil
}
