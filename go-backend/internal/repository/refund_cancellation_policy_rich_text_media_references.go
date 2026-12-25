package repository

import (
	"strings"

	"commerce-platform/internal/domain/refundcancellation"
	"commerce-platform/internal/pkg/safehtml"
)

type refundCancellationPolicyMediaReferences struct {
	references []safehtml.RichTextMediaAttributeReference
	documents  map[*string]*safehtml.RichTextMediaReferenceDocument
}

func collectRefundCancellationPolicyMediaReferences(policy *refundcancellation.Policy) (refundCancellationPolicyMediaReferences, error) {
	media := refundCancellationPolicyMediaReferences{documents: make(map[*string]*safehtml.RichTextMediaReferenceDocument)}
	if policy.ContactURL != "" && !strings.HasPrefix(strings.ToLower(policy.ContactURL), "mailto:") {
		media.references = append(media.references, safehtml.RichTextMediaAttributeReference{URL: &policy.ContactURL, ElementAndAttribute: "policy.contact_url"})
	}
	fields := []*string{&policy.Intro}
	for index := range policy.Sections {
		section := &policy.Sections[index]
		fields = append(fields, &section.Body)
		if section.Image != nil && section.Image.URL != "" {
			// A legacy section image becomes an inline image in the editor.
			media.references = append(media.references, safehtml.RichTextMediaAttributeReference{URL: &section.Image.URL, ElementAndAttribute: "img.src", ExpectedMediaType: "image"})
		}
	}
	for _, field := range fields {
		if !strings.Contains(*field, "<") {
			continue
		}
		document, err := safehtml.ParseRichTextMediaSourceAndFileLinkAttributes(*field)
		if err != nil {
			return refundCancellationPolicyMediaReferences{}, err
		}
		if len(document.References) > 0 {
			media.documents[field] = document
			media.references = append(media.references, document.References...)
		}
	}
	return media, nil
}

func (media refundCancellationPolicyMediaReferences) renderRefundCancellationPolicyCanonicalMediaURLs() error {
	for field, document := range media.documents {
		html, err := document.RenderRichTextWithCanonicalMediaReferences()
		if err != nil {
			return err
		}
		*field = html
	}
	return nil
}
