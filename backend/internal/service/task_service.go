package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"task-management/internal/dto"
	"task-management/internal/model"
	"task-management/internal/repository"
)

var ErrInvalidCategory = errors.New("kategori tidak valid")

var (
	validPriority = map[string]bool{"LOW": true, "MEDIUM": true, "HIGH": true}
	validStatus   = map[string]bool{"TODO": true, "IN_PROGRESS": true, "DONE": true}
	validSortBy   = map[string]bool{"created_at": true, "due_date": true, "title": true}
)

type TaskService struct {
	tasks      *repository.TaskRepository
	categories *repository.CategoryRepository
}

func NewTaskService(tasks *repository.TaskRepository, categories *repository.CategoryRepository) *TaskService {
	return &TaskService{tasks: tasks, categories: categories}
}

func toTaskResponse(t *model.Task) dto.TaskResponse {
	res := dto.TaskResponse{
		ID:          t.ID,
		CategoryID:  t.CategoryID,
		Title:       t.Title,
		Description: t.Description,
		Priority:    t.Priority,
		Status:      t.Status,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
	if t.DueDate != nil {
		d := t.DueDate.Format("2006-01-02")
		res.DueDate = &d
	}
	return res
}

func (s *TaskService) buildTask(ctx context.Context, userID int64, req dto.TaskRequest) (*model.Task, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: title wajib diisi", ErrInvalidInput)
	}

	priority := strings.ToUpper(strings.TrimSpace(req.Priority))
	if priority == "" {
		priority = "MEDIUM"
	}
	if !validPriority[priority] {
		return nil, fmt.Errorf("%w: priority harus LOW, MEDIUM, atau HIGH", ErrInvalidInput)
	}

	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status == "" {
		status = "TODO"
	}
	if !validStatus[status] {
		return nil, fmt.Errorf("%w: status harus TODO, IN_PROGRESS, atau DONE", ErrInvalidInput)
	}

	var due *time.Time
	if req.DueDate != nil && strings.TrimSpace(*req.DueDate) != "" {
		d, err := time.Parse("2006-01-02", strings.TrimSpace(*req.DueDate))
		if err != nil {
			return nil, fmt.Errorf("%w: due_date harus berformat YYYY-MM-DD", ErrInvalidInput)
		}
		due = &d
	}

	// category_id wajib milik user yang sama
	if req.CategoryID != nil {
		if _, err := s.categories.FindByID(ctx, *req.CategoryID, userID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, ErrInvalidCategory
			}
			return nil, err
		}
	}

	return &model.Task{
		UserID:      userID,
		CategoryID:  req.CategoryID,
		Title:       title,
		Description: req.Description,
		Priority:    priority,
		Status:      status,
		DueDate:     due,
	}, nil
}

func (s *TaskService) Create(ctx context.Context, userID int64, req dto.TaskRequest) (*dto.TaskResponse, error) {
	t, err := s.buildTask(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	id, err := s.tasks.Create(ctx, t)
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id, userID)
}

func (s *TaskService) Get(ctx context.Context, id, userID int64) (*dto.TaskResponse, error) {
	t, err := s.tasks.FindByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	res := toTaskResponse(t)
	return &res, nil
}

func (s *TaskService) Update(ctx context.Context, id, userID int64, req dto.TaskRequest) (*dto.TaskResponse, error) {
	if _, err := s.tasks.FindByID(ctx, id, userID); err != nil {
		return nil, err
	}

	t, err := s.buildTask(ctx, userID, req)
	if err != nil {
		return nil, err
	}
	t.ID = id

	if err := s.tasks.Update(ctx, t); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, userID)
}

func (s *TaskService) Delete(ctx context.Context, id, userID int64) error {
	return s.tasks.Delete(ctx, id, userID)
}

func (s *TaskService) List(ctx context.Context, userID int64, q dto.TaskQuery) (*dto.TaskListResponse, error) {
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

	tasks, total, err := s.tasks.List(ctx, repository.TaskFilter{
		UserID:     userID,
		Search:     strings.TrimSpace(q.Search),
		Status:     status,
		Priority:   priority,
		CategoryID: q.CategoryID,
		SortBy:     sortBy,
		SortOrder:  strings.ToUpper(sortOrder),
		Limit:      limit,
		Offset:     (page - 1) * limit,
	})
	if err != nil {
		return nil, err
	}

	data := make([]dto.TaskResponse, 0, len(tasks))
	for i := range tasks {
		data = append(data, toTaskResponse(&tasks[i]))
	}

	totalPages := (total + limit - 1) / limit

	return &dto.TaskListResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}
