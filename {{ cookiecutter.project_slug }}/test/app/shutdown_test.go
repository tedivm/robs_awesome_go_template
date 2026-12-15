package app_test

import (
	"context"
	"testing"

	"{{ cookiecutter.import_path }}/internal/app"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShutdownAllRunsInOrder(t *testing.T) {
	t.Parallel()
	var order []string
	err := app.ShutdownAll(context.Background(), []app.Closer{
		{Name: "http", Close: func(context.Context) error { order = append(order, "http"); return nil }},
		{Name: "db", Close: func(context.Context) error { order = append(order, "db"); return nil }},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"http", "db"}, order)
}
