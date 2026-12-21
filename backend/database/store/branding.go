package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// BrandingLogo is one uploaded logo variant with its detected content type.
type BrandingLogo struct {
	Data        []byte
	ContentType string
}

// InstanceBranding is the single uploaded logo pair for the instance.
type InstanceBranding struct {
	Full      BrandingLogo
	Icon      BrandingLogo
	UpdatedAt time.Time
}

// GetInstanceBranding returns the uploaded logo pair, or ErrBrandingNotFound.
func (s *Store) GetInstanceBranding(ctx context.Context) (InstanceBranding, error) {
	row, err := db.New(s.pool).GetInstanceBranding(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return InstanceBranding{}, ErrBrandingNotFound
	}
	if err != nil {
		return InstanceBranding{}, fmt.Errorf("store: get instance branding: %w", err)
	}
	return InstanceBranding{
		Full:      BrandingLogo{Data: row.FullLogo, ContentType: row.FullContentType},
		Icon:      BrandingLogo{Data: row.IconLogo, ContentType: row.IconContentType},
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

// SaveInstanceBranding replaces the uploaded logo pair.
func (s *Store) SaveInstanceBranding(ctx context.Context, b InstanceBranding) error {
	if err := db.New(s.pool).UpsertInstanceBranding(ctx, db.UpsertInstanceBrandingParams{
		FullLogo:        b.Full.Data,
		FullContentType: b.Full.ContentType,
		IconLogo:        b.Icon.Data,
		IconContentType: b.Icon.ContentType,
	}); err != nil {
		return fmt.Errorf("store: save instance branding: %w", err)
	}
	return nil
}

// ClearInstanceBranding removes the uploaded logo pair so the bundled assets show.
func (s *Store) ClearInstanceBranding(ctx context.Context) error {
	if err := db.New(s.pool).DeleteInstanceBranding(ctx); err != nil {
		return fmt.Errorf("store: clear instance branding: %w", err)
	}
	return nil
}
