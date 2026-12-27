package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// BrandingLogo is one uploaded logo variant with its detected content type.
type BrandingLogo struct {
	Data        []byte
	ContentType string
}

// InstanceBranding is the single uploaded logo set for the instance. Favicon is
// nil when the instance has never set one, which is what makes the bundled mark
// the default rather than an upload.
type InstanceBranding struct {
	Full      BrandingLogo
	Icon      BrandingLogo
	Favicon   *BrandingLogo
	UpdatedAt time.Time
}

// GetInstanceBranding returns the uploaded logo set, or ErrBrandingNotFound.
func (s *Store) GetInstanceBranding(ctx context.Context) (InstanceBranding, error) {
	row, err := db.New(s.pool).GetInstanceBranding(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return InstanceBranding{}, ErrBrandingNotFound
	}
	if err != nil {
		return InstanceBranding{}, fmt.Errorf("store: get instance branding: %w", err)
	}
	out := InstanceBranding{
		Full:      BrandingLogo{Data: row.FullLogo, ContentType: row.FullContentType},
		Icon:      BrandingLogo{Data: row.IconLogo, ContentType: row.IconContentType},
		UpdatedAt: row.UpdatedAt.Time,
	}
	if len(row.FaviconLogo) > 0 && row.FaviconContentType.Valid {
		out.Favicon = &BrandingLogo{Data: row.FaviconLogo, ContentType: row.FaviconContentType.String}
	}
	return out, nil
}

// SaveInstanceBranding replaces the uploaded logo set. A nil Favicon stores SQL
// NULL, so the instance falls back to the bundled mark.
func (s *Store) SaveInstanceBranding(ctx context.Context, b InstanceBranding) error {
	params := db.UpsertInstanceBrandingParams{
		FullLogo:        b.Full.Data,
		FullContentType: b.Full.ContentType,
		IconLogo:        b.Icon.Data,
		IconContentType: b.Icon.ContentType,
	}
	if b.Favicon != nil {
		params.FaviconLogo = b.Favicon.Data
		params.FaviconContentType = pgtype.Text{String: b.Favicon.ContentType, Valid: true}
	}
	if err := db.New(s.pool).UpsertInstanceBranding(ctx, params); err != nil {
		return fmt.Errorf("store: save instance branding: %w", err)
	}
	return nil
}

// ClearInstanceBranding removes the uploaded logo set so the bundled assets show.
func (s *Store) ClearInstanceBranding(ctx context.Context) error {
	if err := db.New(s.pool).DeleteInstanceBranding(ctx); err != nil {
		return fmt.Errorf("store: clear instance branding: %w", err)
	}
	return nil
}
