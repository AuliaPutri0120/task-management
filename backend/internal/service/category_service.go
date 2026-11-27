package service

import (
	"context"
	"errors"
	"strings"

	"task-management/internal/dto"
	"task-management/internal/model"
	"task-management/internal/repository"
)

var ErrInvalidInput = errors.New("input tidak valid")

type CategoryService struct {
	repo *repository.CategoryRepository
}

func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func toCategoryResponse(c *model.Category) dto.CategoryResponse {
	return dto.CategoryResponse{
		ID:        c.ID,
		Name:      c.Name,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func (s *CategoryService) Create(ctx context.Context, userID int64, req dto.CategoryRequest) (*dto.CategoryResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrInvalidInput
	}

	id, err := s.repo.Create(ctx, userID, name)
	if err != nil {
		return nil, err
	}

	c, err := s.repo.FindByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	res := toCategoryResponse(c)
	return &res, nil
}

func (s *CategoryService) List(ctx context.Context, userID int64) ([]dto.CategoryResponse, error) {
	cats, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	res := make([]dto.CategoryResponse, 0, len(cats))
	for i := range cats {
		res = append(res, toCategoryResponse(&cats[i]))
	}
	return res, nil
}

func (s *CategoryService) Get(ctx context.Context, id, userID int64) (*dto.CategoryResponse, error) {
	c, err := s.repo.FindByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	res := toCategoryResponse(c)
	return &res, nil
}

func (s *CategoryService) Update(ctx context.Context, id, userID int64, req dto.CategoryRequest) (*dto.CategoryResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrInvalidInput
	}
	if _, err := s.repo.FindByID(ctx, id, userID); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, id, userID, name); err != nil {
		return nil, err
	}

	return s.Get(ctx, id, userID)
}

func (s *CategoryService) Delete(ctx context.Context, id, userID int64) error {
	return s.repo.Delete(ctx, id, userID)
}
