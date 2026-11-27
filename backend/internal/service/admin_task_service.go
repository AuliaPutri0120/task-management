package service

import (
	"context"
	"fmt"
	"strings"

	"task-management/internal/dto"
	"task-management/internal/repository"
)

type AdminTaskService struct {
	tasks *repository.TaskRepository
}

func NewAdminTaskService(tasks *repository.TaskRepository) *AdminTaskService {
	return &AdminTaskService{tasks: tasks}
}

func toAdminTaskResponse(row *repository.AdminTaskRow) dto.AdminTaskResponse {
	return dto.AdminTaskResponse{
		TaskResponse: toTaskResponse(&row.Task),
		UserID:       row.Task.UserID,
		OwnerName:    row.OwnerName,
	}
}

func (s *AdminTaskService) List(ctx context.Context, q dto.AdminTaskQuery) (*dto.AdminTaskListResponse, error) {
	status := strings.ToUpper(strings.TrimSpace(q.Status))
	if status != "" && !validStatus[status] {
		return nil, fmt.Errorf("%w: status tidak valid", ErrInvalidInput)
	}

	priority := strings.ToUpper(strings.TrimSpace(q.Priority))
	if priority != "" && !validPriority[priority] {
		return nil, fmt.Errorf("%w: priority tidak valid", ErrInvalidInput)
	}

	sortBy := strings.ToLower(strings.TrimSpace(q.SortBy))
	if sortBy == "" {
		sortBy = "created_at"
	}
	if !validSortBy[sortBy] {
		return nil, fmt.Errorf("%w: sort_by harus created_at, due_date, atau title", ErrInvalidInput)
	}

	sortOrder := strings.ToLower(strings.TrimSpace(q.SortOrder))
	if sortOrder == "" {
		sortOrder = "desc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		return nil, fmt.Errorf("%w: sort_order harus asc atau desc", ErrInvalidInput)
	}

	page, limit := q.Page, q.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	rows, total, err := s.tasks.ListAll(ctx, repository.AdminTaskFilter{
		UserID:    q.UserID,
		Search:    strings.TrimSpace(q.Search),
		Status:    status,
		Priority:  priority,
		SortBy:    sortBy,
		SortOrder: strings.ToUpper(sortOrder),
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})
	if err != nil {
		return nil, err
	}

	data := make([]dto.AdminTaskResponse, 0, len(rows))
	for i := range rows {
		data = append(data, toAdminTaskResponse(&rows[i]))
	}

	return &dto.AdminTaskListResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: (total + limit - 1) / limit,
	}, nil
}

func (s *AdminTaskService) Get(ctx context.Context, id int64) (*dto.AdminTaskResponse, error) {
	row, err := s.tasks.FindByIDForAdmin(ctx, id)
	if err != nil {
		return nil, err
	}
	res := toAdminTaskResponse(row)
	return &res, nil
}
func (s *AdminTaskService) Delete(ctx context.Context, id int64) error {
	return s.tasks.DeleteAny(ctx, id)
}
