package content

import (
	"strings"

	"commerce-platform/internal/api/v1/publicmedia"
	"commerce-platform/internal/pkg/safehtml"
)

func storefrontPolicyRichTextWithPublicMediaURLs(resolver publicmedia.Resolver, body string) string {
	if !strings.Contains(body, "<") {
		return body
	}
	document, err := safehtml.ParseRichTextMediaSourceAndFileLinkAttributes(body)
	if err != nil || len(document.References) == 0 {
		return body
	}
	changed := false
	for _, reference := range document.References {
		publicURL := publicmedia.URL(resolver, *reference.URL)
		if publicURL != *reference.URL {
			*reference.URL = publicURL
			changed = true
		}
	}
	if !changed {
		return body
	}
	projected, err := document.RenderRichTextWithCanonicalMediaReferences()
	if err != nil {
		return body
	}
	return projected
}
