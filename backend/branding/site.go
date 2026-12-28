// The site's own identity: the name, the description and the image a link
// unfurler reads. A branded instance shows none of the product's own name.
package branding

import (
	"strconv"
	"strings"

	"github.com/commoddity/tributary/backend/database/store"
)

// DefaultSiteName is served when an instance sets no name of its own. It is a
// neutral label rather than the product's name, so an unbranded instance carries
// no hint of what it runs.
const DefaultSiteName = "Research"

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
	Name           string `json:"name"`
	Description    string `json:"description"`
	ImagePath      string `json:"image_path"`
	Indexable      bool   `json:"indexable"`
	FaviconVersion string `json:"favicon_version,omitempty"`
}

// MetaFor resolves the served identity from a stored branding row, or from the
// product's own defaults when the instance set nothing.
func MetaFor(b store.InstanceBranding) SiteMeta {
	meta := SiteMeta{
		Name:        strings.TrimSpace(b.SiteName),
		Description: strings.TrimSpace(b.SiteDescription),
		ImagePath:   "/v1/branding/favicon",
		Indexable:   b.Indexable,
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
	if !b.UpdatedAt.IsZero() {
		meta.FaviconVersion = strconv.FormatInt(b.UpdatedAt.UnixNano(), 36)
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

// RobotsFor is the body of robots.txt. A non-indexable instance refuses every
// path rather than listing a few: a partial list still lets a crawler walk the
// rest, and a beta instance is meant to be unfindable.
func RobotsFor(indexable bool) string {
	if indexable {
		return "User-agent: *\nAllow: /\n"
	}
	return "User-agent: *\nDisallow: /\n"
}
