package service

import (
	"context"
	"time"

	"{{ cookiecutter.import_path }}/internal/db"
	"{{ cookiecutter.import_path }}/internal/model"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// ItemRead is the output schema for returning an item.
type ItemRead struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CreatedBy   *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ItemService owns item persistence and validation.
type ItemService struct {
	db *bun.DB
}

// NewItemService creates an ItemService over a bun handle.
func NewItemService(database *bun.DB) *ItemService {
	return &ItemService{db: database}
}

func toItemRead(item model.Item) ItemRead {
	return ItemRead{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		CreatedBy:   item.CreatedBy,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

// GetItem retrieves an item by ID.
func (s *ItemService) GetItem(ctx context.Context, id uuid.UUID) (ItemRead, error) {
	item := &model.Item{}
	if err := s.db.NewSelect().Model(item).Where("id = ?", id).Scan(ctx); err != nil {
		if db.IsNotFound(err) {
			return ItemRead{}, ErrNotFound
		}
		return ItemRead{}, err
	}
	return toItemRead(*item), nil
}

// ListItems returns a list of items with pagination.
func (s *ItemService) ListItems(ctx context.Context, limit, offset int64) ([]ItemRead, error) {
	var items []model.Item
	if err := s.db.NewSelect().Model(&items).Limit(limit).Offset(offset).OrderExpr("created_at DESC").Scan(ctx); err != nil {
		return nil, err
	}
	result := make([]ItemRead, 0, len(items))
	for _, item := range items {
		result = append(result, toItemRead(item))
	}
	return result, nil
}

// ListItemsWithCount returns items and total count for pagination metadata.
func (s *ItemService) ListItemsWithCount(ctx context.Context, limit, offset int64) ([]ItemRead, int64, error) {
	var items []model.Item
	q := s.db.NewSelect().Model(&items)
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if err := q.Limit(limit).Offset(offset).OrderExpr("created_at DESC").Scan(ctx); err != nil {
		return nil, 0, err
	}
	result := make([]ItemRead, 0, len(items))
	for _, item := range items {
		result = append(result, toItemRead(item))
	}
	return result, total, nil
}

// CreateItem creates a new item.
func (s *ItemService) CreateItem(ctx context.Context, name, description string) (ItemRead, error) {
	if name == "" {
		return ItemRead{}, ErrInvalid
	}
	item := model.Item{
		BaseModel:   model.BaseModel{ID: uuid.New()},
		Name:        name,
		Description: description,
	}
	if _, err := s.db.NewInsert().Model(&item).Exec(ctx); err != nil {
		return ItemRead{}, err
	}
	return toItemRead(item), nil
}

// UpdateItem updates an existing item.
func (s *ItemService) UpdateItem(ctx context.Context, id uuid.UUID, name, description *string) (ItemRead, error) {
	item := &model.Item{}
	if err := s.db.NewSelect().Model(item).Where("id = ?", id).Scan(ctx); err != nil {
		if db.IsNotFound(err) {
			return ItemRead{}, ErrNotFound
		}
		return ItemRead{}, err
	}
	if name != nil {
		item.Name = *name
	}
	if description != nil {
		item.Description = *description
	}
	if _, err := s.db.NewUpdate().Model(item).Where("id = ?", item.ID).Exec(ctx); err != nil {
		return ItemRead{}, err
	}
	return toItemRead(*item), nil
}

// DeleteItem soft-deletes an item.
func (s *ItemService) DeleteItem(ctx context.Context, id uuid.UUID) error {
	item := &model.Item{}
	if err := s.db.NewSelect().Model(item).Where("id = ?", id).Scan(ctx); err != nil {
		if db.IsNotFound(err) {
			return ErrNotFound
		}
		return err
	}
	_, err := s.db.NewDelete().Model(item).Where("id = ?", id).Exec(ctx)
	return err
}
