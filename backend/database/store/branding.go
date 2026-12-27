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

// BrandingLogo is one uploaded image with its detected content type.
type BrandingLogo struct {
	Data        []byte
	ContentType string
}

// InstanceBranding is the single uploaded image set and the site's own name. An
// empty SiteName means the instance has not been branded, and the product's name
// applies; a nil Favicon or OGImage falls back the same way.
type InstanceBranding struct {
	Full            BrandingLogo
	Icon            BrandingLogo
	Favicon         *BrandingLogo
	OGImage         *BrandingLogo
	SiteName        string
	SiteDescription string
	Indexable       bool
	UpdatedAt       time.Time
}

// GetInstanceBranding returns the uploaded image set, or ErrBrandingNotFound.
func (s *Store) GetInstanceBranding(ctx context.Context) (InstanceBranding, error) {
	row, err := db.New(s.pool).GetInstanceBranding(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return InstanceBranding{}, ErrBrandingNotFound
	}
	if err != nil {
		return InstanceBranding{}, fmt.Errorf("store: get instance branding: %w", err)
	}
	out := InstanceBranding{
		Full:            BrandingLogo{Data: row.FullLogo, ContentType: row.FullContentType},
		Icon:            BrandingLogo{Data: row.IconLogo, ContentType: row.IconContentType},
		SiteName:        row.SiteName,
		SiteDescription: row.SiteDescription,
		Indexable:       row.Indexable,
		UpdatedAt:       row.UpdatedAt.Time,
	}
	if len(row.FaviconLogo) > 0 && row.FaviconContentType.Valid {
		out.Favicon = &BrandingLogo{Data: row.FaviconLogo, ContentType: row.FaviconContentType.String}
	}
	if len(row.OgImage) > 0 && row.OgContentType.Valid {
		out.OGImage = &BrandingLogo{Data: row.OgImage, ContentType: row.OgContentType.String}
	}
	return out, nil
}

// SaveInstanceBranding replaces the uploaded image set and the site name. A nil
// Favicon or OGImage stores SQL NULL, so the instance falls back to the bundled
// images.
func (s *Store) SaveInstanceBranding(ctx context.Context, b InstanceBranding) error {
	params := db.UpsertInstanceBrandingParams{
		FullLogo:        b.Full.Data,
		FullContentType: b.Full.ContentType,
		IconLogo:        b.Icon.Data,
		IconContentType: b.Icon.ContentType,
		SiteName:        b.SiteName,
		SiteDescription: b.SiteDescription,
		Indexable:       b.Indexable,
	}
	if b.Favicon != nil {
		params.FaviconLogo = b.Favicon.Data
		params.FaviconContentType = pgtype.Text{String: b.Favicon.ContentType, Valid: true}
	}
	if b.OGImage != nil {
		params.OgImage = b.OGImage.Data
		params.OgContentType = pgtype.Text{String: b.OGImage.ContentType, Valid: true}
	}
	if err := db.New(s.pool).UpsertInstanceBranding(ctx, params); err != nil {
		return fmt.Errorf("store: save instance branding: %w", err)
	}
	return nil
}

// ClearInstanceBranding removes the uploaded set so the bundled images and the
// product's name show.
func (s *Store) ClearInstanceBranding(ctx context.Context) error {
	if err := db.New(s.pool).DeleteInstanceBranding(ctx); err != nil {
		return fmt.Errorf("store: clear instance branding: %w", err)
	}
	return nil
}
