package refundcancellation

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRejectsProtocolRelativeURLs(t *testing.T) {
	policy := DefaultPolicy()
	policy.ContactURL = "//example.com/contact"
	_, err := Normalize(policy)
	require.Error(t, err)
	require.Contains(t, err.Error(), "contact URL")

	policy = DefaultPolicy()
	policy.Sections[0].Image = &Image{URL: "//example.com/return.jpg"}
	_, err = Normalize(policy)
	require.Error(t, err)
	require.Contains(t, err.Error(), "image URL")
}

func TestNormalizeAllowsFirstPartyAndAbsoluteURLs(t *testing.T) {
	policy := DefaultPolicy()
	policy.ContactURL = "mailto:support@example.com"
	policy.Sections[0].Image = &Image{URL: "/uploads/policy/return.jpg"}
	_, err := Normalize(policy)
	require.NoError(t, err)

	policy.ContactURL = "https://example.com/contact"
	policy.Sections[0].Image.URL = "https://example.com/return.jpg"
	normalized, err := Normalize(policy)
	require.NoError(t, err)
	require.False(t, strings.HasPrefix(normalized.Sections[1].Image.URL, "//"))
}

func TestNormalizeRemovesEmptyImageBeforeSectionContentValidation(t *testing.T) {
	policy := Policy{
		Title: "Returns",
		Sections: []Section{{
			ID:    "empty-image",
			Title: "Empty image",
			Image: &Image{
				Alt:     "No actual image",
				Caption: "This object has no URL.",
			},
		}},
	}

	_, err := Normalize(policy)
	require.Error(t, err)
	require.Contains(t, err.Error(), "must contain text, bullets, or an image")
}

func TestNormalizeRejectsFrontendAnchorCollisions(t *testing.T) {
	policy := Policy{
		Title: "Returns",
		Sections: []Section{
			{ID: "Returns!", Title: "First", Body: "First body"},
			{ID: "returns", Title: "Second", Body: "Second body"},
		},
	}

	_, err := Normalize(policy)
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicated page anchor")
}

func TestNormalizeRejectsFrontendFallbackAnchorCollisions(t *testing.T) {
	policy := Policy{
		Title: "Returns",
		Sections: []Section{
			{ID: "!!!", Title: "First", Body: "First body"},
			{ID: "section-1", Title: "Second", Body: "Second body"},
		},
	}

	_, err := Normalize(policy)
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicated page anchor")
}

func TestNormalizeMovesLegacyOpeningIntoAnEditableParagraphAndPreservesAnchors(t *testing.T) {
	intro := `<p>Before you <a href="/company/contact">start</a>.</p><img src="/images/policy.webp" alt="Example">`
	legacy := Policy{
		Intro: intro,
		Sections: []Section{
			{ID: "Policy Opening Paragraph", Title: "Existing heading", Body: "Existing text"},
			{ID: "!!!", Title: "Second heading", Body: "Second body"},
		},
	}

	normalized, err := Normalize(legacy)
	require.NoError(t, err)
	require.Empty(t, normalized.Title)
	require.Empty(t, normalized.Intro)
	require.Len(t, normalized.Sections, 3)
	require.Equal(t, Section{ID: "policy-opening-paragraph-2", Body: intro}, normalized.Sections[0])
	require.Equal(t, legacy.Sections[0].Title, normalized.Sections[1].Title)
	require.Equal(t, sectionAnchorID(legacy.Sections[1].ID, 1), sectionAnchorID(normalized.Sections[2].ID, 2))

	reloaded, err := Normalize(normalized)
	require.NoError(t, err)
	require.Equal(t, normalized, reloaded)

	openingOnly, err := Normalize(Policy{Intro: "Standalone opening"})
	require.NoError(t, err)
	require.Equal(t, []Section{{ID: "policy-opening-paragraph", Body: "Standalone opening"}}, openingOnly.Sections)
}
