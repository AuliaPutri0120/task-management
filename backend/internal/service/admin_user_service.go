package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"task-management/internal/dto"
	"task-management/internal/model"
	"task-management/internal/repository"
)

var ErrSelfAction = errors.New("tidak boleh mengubah akun sendiri")

var validRole = map[string]bool{"USER": true, "ADMIN": true}
var validUserSortBy = map[string]bool{"created_at": true, "name": true}

type AdminUserService struct {
	users *repository.UserRepository
	tasks *repository.TaskRepository
}

func NewAdminUserService(users *repository.UserRepository, tasks *repository.TaskRepository) *AdminUserService {
	return &AdminUserService{users: users, tasks: tasks}
}

func toAdminUserResponse(u *model.User) dto.AdminUserResponse {
	return dto.AdminUserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Role:      u.Role,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
	}
}

func (s *AdminUserService) List(ctx context.Context, q dto.AdminUserQuery) (*dto.AdminUserListResponse, error) {
	role := strings.ToUpper(strings.TrimSpace(q.Role))
	if role != "" && !validRole[role] {
		return nil, fmt.Errorf("%w: role harus USER atau ADMIN", ErrInvalidInput)
	}

	sortBy := strings.ToLower(strings.TrimSpace(q.SortBy))
	if sortBy == "" {
		sortBy = "created_at"
	}
	if !validUserSortBy[sortBy] {
		return nil, fmt.Errorf("%w: sort_by harus created_at atau name", ErrInvalidInput)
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

	users, total, err := s.users.List(ctx, repository.UserFilter{
		Search:    strings.TrimSpace(q.Search),
		Role:      role,
		IsActive:  q.IsActive,
		SortBy:    sortBy,
		SortOrder: strings.ToUpper(sortOrder),
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})
	if err != nil {
		return nil, err
	}

	data := make([]dto.AdminUserResponse, 0, len(users))
	for i := range users {
		data = append(data, toAdminUserResponse(&users[i]))
	}

	return &dto.AdminUserListResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: (total + limit - 1) / limit,
	}, nil
}

func (s *AdminUserService) Get(ctx context.Context, id int64) (*dto.AdminUserDetailResponse, error) {
	u, err := s.users.GetForAdmin(ctx, id)
	if err != nil {
		return nil, err
	}

	counts, err := s.tasks.CountByStatus(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.AdminUserDetailResponse{
		AdminUserResponse: toAdminUserResponse(u),
		TaskSummary: dto.TaskSummary{
			Total:      counts["TODO"] + counts["IN_PROGRESS"] + counts["DONE"],
			Todo:       counts["TODO"],
			InProgress: counts["IN_PROGRESS"],
			Done:       counts["DONE"],
		},
	}, nil
}

func (s *AdminUserService) UpdateRole(ctx context.Context, actorID, targetID int64, req dto.UpdateRoleRequest) (*dto.AdminUserDetailResponse, error) {
	role := strings.ToUpper(strings.TrimSpace(req.Role))
	if !validRole[role] {
		return nil, fmt.Errorf("%w: role harus USER atau ADMIN", ErrInvalidInput)
	}
	if actorID == targetID {
		return nil, ErrSelfAction
	}

	if err := s.users.ChangeRole(ctx, targetID, role); err != nil {
		return nil, err
	}
	return s.Get(ctx, targetID)
}

func (s *AdminUserService) UpdateStatus(ctx context.Context, actorID, targetID int64, req dto.UpdateStatusRequest) (*dto.AdminUserDetailResponse, error) {
	if req.IsActive == nil {
		return nil, fmt.Errorf("%w: is_active wajib diisi", ErrInvalidInput)
	}
	if actorID == targetID {
		return nil, ErrSelfAction
	}

	if err := s.users.ChangeStatus(ctx, targetID, *req.IsActive); err != nil {
		return nil, err
	}
	return s.Get(ctx, targetID)
}
