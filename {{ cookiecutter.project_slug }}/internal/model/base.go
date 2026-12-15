package model

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// BaseModel provides common fields for all models.
// Embed this struct in all domain models.
type BaseModel struct {
	bun.BaseModel `bun:"table:base,alias:b"`

	ID        uuid.UUID  `bun:"type:uuid,pk" json:"id"`
	CreatedAt time.Time  `bun:"type:timestamptz,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time  `bun:"type:timestamptz,notnull,default:current_timestamp" json:"updated_at"`
	DeletedAt *time.Time `bun:"type:timestamptz,soft_delete" json:"-"`
}

// BeforeAppendModel populates IDs and timestamps before inserts and updates.
// It implements bun's per-row BeforeAppendModelHook used by bun v1.3.
func (b *BaseModel) BeforeAppendModel(ctx context.Context, query bun.Query) error {
	switch query.(type) {
	case *bun.InsertQuery:
		if b.ID == uuid.Nil {
			b.ID = uuid.New()
		}
		now := time.Now()
		if b.CreatedAt.IsZero() {
			b.CreatedAt = now
		}
		if b.UpdatedAt.IsZero() {
			b.UpdatedAt = now
		}
	case *bun.UpdateQuery:
		b.UpdatedAt = time.Now()
	}
	return nil
}
