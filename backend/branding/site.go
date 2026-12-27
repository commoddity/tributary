// The site's own identity: the name, the description and the image a link
// unfurler reads. A branded instance shows none of the product's own name.
package branding

import (
	"strings"

	"github.com/commoddity/tributary/backend/database/store"
)

// DefaultSiteName is the product's name, served when an instance sets none.
const DefaultSiteName = "Tributary"

// DefaultSiteDescription describes an instance that sets no description.
const DefaultSiteDescription = "Search a corpus and ask questions with cited answers."

const (
	// MaxSiteNameChars bounds a name a browser tab must still fit.
	MaxSiteNameChars = 80
	// MaxSiteDescriptionChars bounds a description a search result truncates.
	MaxSiteDescriptionChars = 300
)

// SiteMeta is what the web server writes into the served HTML. ImagePath is
// relative because the API does not know the public origin; the web server makes
// it absolute from the request.
type SiteMeta struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ImagePath   string `json:"image_path"`
}

// MetaFor resolves the served identity from a stored branding row, or from the
// product's own defaults when the instance set nothing.
func MetaFor(b store.InstanceBranding) SiteMeta {
	meta := SiteMeta{
		Name:        strings.TrimSpace(b.SiteName),
		Description: strings.TrimSpace(b.SiteDescription),
		ImagePath:   "/v1/branding/favicon",
	}
	if meta.Name == "" {
		meta.Name = DefaultSiteName
	}
	if meta.Description == "" {
		meta.Description = DefaultSiteDescription
	}
	switch {
	case b.OGImage != nil:
		meta.ImagePath = "/v1/branding/og-image"
	case len(b.Full.Data) > 0:
		meta.ImagePath = "/v1/branding/logo?variant=full"
	}
	return meta
}

// ValidateSiteText refuses text that would break the served HTML or a tab.
func ValidateSiteText(name, description string) error {
	if len([]rune(strings.TrimSpace(name))) > MaxSiteNameChars {
		return errTooLong("site name", MaxSiteNameChars)
	}
	if len([]rune(strings.TrimSpace(description))) > MaxSiteDescriptionChars {
		return errTooLong("site description", MaxSiteDescriptionChars)
	}
	return nil
}
