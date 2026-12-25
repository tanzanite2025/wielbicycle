package repository

import "commerce-platform/internal/pkg/safehtml"

func buildPublicBusinessRichTextMediaAttributeBindingsWithPlacementScopedLegacyCompatibility(requested, previous string) ([]publicBusinessMediaReferenceBinding, *safehtml.RichTextMediaReferenceDocument, error) {
	document, err := safehtml.ParseRichTextMediaSourceAndFileLinkAttributes(requested)
	if err != nil {
		return nil, nil, err
	}
	oldDocument, err := safehtml.ParseRichTextMediaSourceAndFileLinkAttributes(previous)
	if err != nil {
		return nil, nil, err
	}
	return buildPublicBusinessMediaBindingsForRetainedRichTextReferences(document.References, oldDocument.References), document, nil
}

func buildPublicBusinessMediaBindingsForRetainedRichTextReferences(requested, previous []safehtml.RichTextMediaAttributeReference) []publicBusinessMediaReferenceBinding {
	previousOccurrences := make(map[string]int)
	for _, reference := range previous {
		previousOccurrences[reference.ElementAndAttribute+"\x00"+*reference.URL]++
	}
	bindings := make([]publicBusinessMediaReferenceBinding, 0, len(requested))
	for _, reference := range requested {
		key := reference.ElementAndAttribute + "\x00" + *reference.URL
		retained := previousOccurrences[key] > 0
		if retained {
			previousOccurrences[key]--
		}
		bindings = append(bindings, publicBusinessMediaReferenceBinding{URL: reference.URL, ExpectedMediaType: reference.ExpectedMediaType, PreviousURL: *reference.URL, RetainsExistingPlacement: retained})
	}
	return bindings
}
