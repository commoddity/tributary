//go:build integration

package store

import (
	"context"
	"errors"
	"testing"
)

func TestInstanceBrandingRoundTrip(t *testing.T) {
	st := testStore
	ctx := context.Background()
	t.Cleanup(func() { _ = st.ClearInstanceBranding(ctx) })
	if err := st.ClearInstanceBranding(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetInstanceBranding(ctx); !errors.Is(err, ErrBrandingNotFound) {
		t.Fatalf("empty branding err = %v, want ErrBrandingNotFound", err)
	}
	in := InstanceBranding{
		Full: BrandingLogo{Data: []byte("\x89PNG\r\n\x1a\nfull"), ContentType: "image/png"},
		Icon: BrandingLogo{Data: []byte("<svg></svg>"), ContentType: "image/svg+xml"},
	}
	if err := st.SaveInstanceBranding(ctx, in); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetInstanceBranding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Full.Data) != string(in.Full.Data) || got.Full.ContentType != in.Full.ContentType {
		t.Fatalf("full round-trip mismatch: %+v", got.Full)
	}
	if string(got.Icon.Data) != string(in.Icon.Data) || got.Icon.ContentType != in.Icon.ContentType {
		t.Fatalf("icon round-trip mismatch: %+v", got.Icon)
	}
	if got.UpdatedAt.IsZero() {
		t.Fatal("updated_at is zero")
	}
	if err := st.ClearInstanceBranding(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetInstanceBranding(ctx); !errors.Is(err, ErrBrandingNotFound) {
		t.Fatalf("cleared branding err = %v, want ErrBrandingNotFound", err)
	}
}

func TestInstanceBrandingFaviconRoundTrip(t *testing.T) {
	st := testStore
	ctx := context.Background()
	t.Cleanup(func() { _ = st.ClearInstanceBranding(ctx) })
	if err := st.ClearInstanceBranding(ctx); err != nil {
		t.Fatal(err)
	}

	pair := InstanceBranding{
		Full: BrandingLogo{Data: []byte("\x89PNG\r\n\x1a\nfull"), ContentType: "image/png"},
		Icon: BrandingLogo{Data: []byte("<svg></svg>"), ContentType: "image/svg+xml"},
	}
	if err := st.SaveInstanceBranding(ctx, pair); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetInstanceBranding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Favicon != nil {
		t.Fatalf("a pair saved without a favicon read back a favicon: %+v", got.Favicon)
	}

	withFavicon := pair
	withFavicon.Favicon = &BrandingLogo{Data: []byte("<svg id=\"fav\"></svg>"), ContentType: "image/svg+xml"}
	if err := st.SaveInstanceBranding(ctx, withFavicon); err != nil {
		t.Fatal(err)
	}
	got, err = st.GetInstanceBranding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Favicon == nil || string(got.Favicon.Data) != "<svg id=\"fav\"></svg>" || got.Favicon.ContentType != "image/svg+xml" {
		t.Fatalf("favicon round-trip mismatch: %+v", got.Favicon)
	}

	cleared := pair
	if err := st.SaveInstanceBranding(ctx, cleared); err != nil {
		t.Fatal(err)
	}
	got, err = st.GetInstanceBranding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Favicon != nil {
		t.Fatalf("clearing the favicon left a row: %+v", got.Favicon)
	}
}
