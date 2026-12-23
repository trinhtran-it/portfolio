package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"time"
)

// Search-engine files and structured data, all built from content.go.

// PersonJSONLD is schema.org Person data, so search engines connect the page with the
// name, job title and profiles. json.Marshal escapes <, > and &, so it is safe in a script tag.
func (s Site) PersonJSONLD() (template.JS, error) {
	var sameAs []string
	for _, p := range s.Profiles {
		if p.URL != "" {
			sameAs = append(sameAs, p.URL)
		}
	}
	person := map[string]any{
		"@context":      "https://schema.org",
		"@type":         "Person",
		"name":          s.Name,
		"alternateName": s.FullName,
		"jobTitle":      "Senior Software Engineer",
		"description":   s.Description,
		"url":           s.SiteURL,
		"sameAs":        sameAs,
		"knowsAbout":    s.KnowsAbout,
		"address": map[string]string{
			"@type":           "PostalAddress",
			"addressLocality": "Ho Chi Minh City",
			"addressCountry":  "VN",
		},
	}
	if s.Avatar != "" {
		person["image"] = s.SiteURL + s.Avatar
	}
	b, err := json.Marshal(person)
	return template.JS(b), err
}

func sitemapXML(s Site, lastmod time.Time) []byte {
	return []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>%s</loc>
    <lastmod>%s</lastmod>
  </url>
</urlset>
`, template.HTMLEscapeString(s.SiteURL), lastmod.UTC().Format("2006-01-02")))
}

// robotsTXT only takes effect at a domain's root: on GitHub Pages under /portfolio/ it is
// ignored, but it starts working if the site moves to its own domain.
func robotsTXT(s Site) []byte {
	return []byte("User-agent: *\nAllow: /\n\nSitemap: " + s.SiteURL + "sitemap.xml\n")
}
