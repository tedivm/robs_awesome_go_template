package service_test

import (
	"context"
	"strconv"
	"testing"

	"{{ cookiecutter.import_path }}/internal/service"
	"{{ cookiecutter.import_path }}/test/util"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestService(t *testing.T) *service.ItemService {
	t.Helper()
	env := util.NewTestEnv(t)
	return env.Services.Items
}

func TestListItemsEmpty(t *testing.T) {
	svc := setupTestService(t)
	items, err := svc.ListItems(context.Background(), 20, 0)
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestCreateAndListItems(t *testing.T) {
	svc := setupTestService(t)
	item, err := svc.CreateItem(context.Background(), "Test Item", "A test item")
	require.NoError(t, err)
	assert.NotEmpty(t, item.ID)
	assert.Equal(t, "Test Item", item.Name)
	assert.Equal(t, "A test item", item.Description)
	assert.Nil(t, item.CreatedBy)
	assert.NotZero(t, item.CreatedAt)

	items, err := svc.ListItems(context.Background(), 20, 0)
	require.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, item.ID, items[0].ID)
}

func TestCreateItemEmptyName(t *testing.T) {
	svc := setupTestService(t)
	_, err := svc.CreateItem(context.Background(), "", "A test item")
	assert.ErrorIs(t, err, service.ErrInvalid)
}

func TestGetItem(t *testing.T) {
	svc := setupTestService(t)
	item, err := svc.CreateItem(context.Background(), "Test Item", "A test item")
	require.NoError(t, err)
	got, err := svc.GetItem(context.Background(), item.ID)
	require.NoError(t, err)
	assert.Equal(t, item.ID, got.ID)
	assert.Equal(t, "Test Item", got.Name)
}

func TestGetItemNotFound(t *testing.T) {
	svc := setupTestService(t)
	_, err := svc.GetItem(context.Background(), uuid.New())
	assert.ErrorIs(t, err, service.ErrNotFound)
}

func TestUpdateItem(t *testing.T) {
	svc := setupTestService(t)
	item, err := svc.CreateItem(context.Background(), "Original", "Description")
	require.NoError(t, err)
	name := "Updated"
	updated, err := svc.UpdateItem(context.Background(), item.ID, &name, nil)
	require.NoError(t, err)
	assert.Equal(t, "Updated", updated.Name)
	assert.Equal(t, "Description", updated.Description)
}

func TestUpdateItemNotFound(t *testing.T) {
	svc := setupTestService(t)
	name := "Updated"
	_, err := svc.UpdateItem(context.Background(), uuid.New(), &name, nil)
	assert.ErrorIs(t, err, service.ErrNotFound)
}

func TestDeleteItem(t *testing.T) {
	svc := setupTestService(t)
	item, err := svc.CreateItem(context.Background(), "Test Item", "A test item")
	require.NoError(t, err)
	require.NoError(t, svc.DeleteItem(context.Background(), item.ID))
	_, err = svc.GetItem(context.Background(), item.ID)
	assert.ErrorIs(t, err, service.ErrNotFound)
}

func TestDeleteItemNotFound(t *testing.T) {
	svc := setupTestService(t)
	err := svc.DeleteItem(context.Background(), uuid.New())
	assert.ErrorIs(t, err, service.ErrNotFound)
}

func TestSoftDeleteFiltering(t *testing.T) {
	svc := setupTestService(t)
	_, err := svc.CreateItem(context.Background(), "Active 1", "")
	require.NoError(t, err)
	_, err = svc.CreateItem(context.Background(), "Active 2", "")
	require.NoError(t, err)
	item3, err := svc.CreateItem(context.Background(), "To Delete", "")
	require.NoError(t, err)

	items, total, err := svc.ListItemsWithCount(context.Background(), 20, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, items, 3)

	require.NoError(t, svc.DeleteItem(context.Background(), item3.ID))
	items, total, err = svc.ListItemsWithCount(context.Background(), 20, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, items, 2)
	for _, item := range items {
		assert.NotEqual(t, item3.ID, item.ID, "soft-deleted item should not appear in list")
	}
}

func TestListItemsPagination(t *testing.T) {
	svc := setupTestService(t)
	for i := 0; i < 5; i++ {
		_, err := svc.CreateItem(context.Background(), "Item "+strconv.Itoa(i), "")
		require.NoError(t, err)
	}
	items, err := svc.ListItems(context.Background(), 2, 0)
	require.NoError(t, err)
	assert.Len(t, items, 2)
	items, err = svc.ListItems(context.Background(), 2, 2)
	require.NoError(t, err)
	assert.Len(t, items, 2)
	items, err = svc.ListItems(context.Background(), 2, 4)
	require.NoError(t, err)
	assert.Len(t, items, 1)
}

func TestListItemsWithCount(t *testing.T) {
	svc := setupTestService(t)
	items, total, err := svc.ListItemsWithCount(context.Background(), 20, 0)
	require.NoError(t, err)
	assert.Empty(t, items)
	assert.Equal(t, int64(0), total)
	for i := 0; i < 5; i++ {
		_, err = svc.CreateItem(context.Background(), "Item "+strconv.Itoa(i), "")
		require.NoError(t, err)
	}
	items, total, err = svc.ListItemsWithCount(context.Background(), 2, 0)
	require.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, int64(5), total)
	items, total, err = svc.ListItemsWithCount(context.Background(), 2, 4)
	require.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, int64(5), total)
}
