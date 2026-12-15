package app

import (
	"context"
	"errors"
	"fmt"
)

// Closer is one named shutdown step.
type Closer struct {
	Name  string
	Close func(context.Context) error
}

// ShutdownAll runs closers in order and joins any errors. Callers pass them in
// dependency order (listeners before resources).
func ShutdownAll(ctx context.Context, closers []Closer) error {
	var errs []error
	for _, c := range closers {
		if c.Close == nil {
			continue
		}
		if err := c.Close(ctx); err != nil {
			errs = append(errs, fmt.Errorf("shutdown %s: %w", c.Name, err))
		}
	}
	return errors.Join(errs...)
}
