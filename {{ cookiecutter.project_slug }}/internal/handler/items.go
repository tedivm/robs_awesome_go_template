package handler

import (
	"context"
	"net/http"

	"{{ cookiecutter.import_path }}/internal/service"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

// ListResponse wraps a paginated list with metadata.
type ListResponse struct {
	Items  []service.ItemRead `json:"items" doc:"List of items"`
	Total  int64              `json:"total" doc:"Total number of items"`
	Limit  int64              `json:"limit" doc:"Items per page"`
	Offset int64              `json:"offset" doc:"Current offset"`
}

func (s *Server) registerItems(api huma.API) {
	huma.Register(api, operation("list-items", http.MethodGet, "/api/v1/items", "List items", http.StatusOK, true), func(ctx context.Context, input *struct {
		Limit  int `query:"limit" minimum:"1" maximum:"100" default:"20" doc:"Max items to return"`
		Offset int `query:"offset" minimum:"0" default:"0" doc:"Offset for pagination"`
	}) (*struct {
		Body ListResponse
	}, error) {
		items, total, err := s.Services.Items.ListItemsWithCount(ctx, int64(input.Limit), int64(input.Offset))
		if err != nil {
			return nil, s.httpErr(err)
		}
		return &struct{ Body ListResponse }{
			Body: ListResponse{
				Items:  items,
				Total:  total,
				Limit:  int64(input.Limit),
				Offset: int64(input.Offset),
			},
		}, nil
	})

	huma.Register(api, operation("create-item", http.MethodPost, "/api/v1/items", "Create an item", http.StatusCreated, true), func(ctx context.Context, input *struct {
		Body struct {
			Name        string `json:"name" required:"true" maxLength:"255" doc:"Item name"`
			Description string `json:"description" required:"false" maxLength:"10000" doc:"Item description"`
		}
	}) (*struct {
		Body service.ItemRead
	}, error) {
		item, err := s.Services.Items.CreateItem(ctx, input.Body.Name, input.Body.Description)
		if err != nil {
			return nil, s.httpErr(err)
		}
		return &struct{ Body service.ItemRead }{Body: item}, nil
	})

	huma.Register(api, operation("get-item", http.MethodGet, "/api/v1/items/{id}", "Get an item", http.StatusOK, true), func(ctx context.Context, input *struct {
		ID uuid.UUID `path:"id" doc:"Item ID"`
	}) (*struct {
		Body service.ItemRead
	}, error) {
		item, err := s.Services.Items.GetItem(ctx, input.ID)
		if err != nil {
			return nil, s.httpErr(err)
		}
		return &struct{ Body service.ItemRead }{Body: item}, nil
	})

	huma.Register(api, operation("update-item", http.MethodPut, "/api/v1/items/{id}", "Update an item", http.StatusOK, true), func(ctx context.Context, input *struct {
		ID   uuid.UUID `path:"id" doc:"Item ID"`
		Body struct {
			Name        *string `json:"name" required:"false" maxLength:"255" doc:"Item name"`
			Description *string `json:"description" required:"false" maxLength:"10000" doc:"Item description"`
		}
	}) (*struct {
		Body service.ItemRead
	}, error) {
		item, err := s.Services.Items.UpdateItem(ctx, input.ID, input.Body.Name, input.Body.Description)
		if err != nil {
			return nil, s.httpErr(err)
		}
		return &struct{ Body service.ItemRead }{Body: item}, nil
	})

	huma.Register(api, operation("delete-item", http.MethodDelete, "/api/v1/items/{id}", "Delete an item", http.StatusNoContent, true), func(ctx context.Context, input *struct {
		ID uuid.UUID `path:"id" doc:"Item ID"`
	}) (*struct{}, error) {
		if err := s.Services.Items.DeleteItem(ctx, input.ID); err != nil {
			return nil, s.httpErr(err)
		}
		return nil, nil
	})
}
