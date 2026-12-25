package content

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type testStorefrontPolicyPublicMediaURLResolver struct{}

func (testStorefrontPolicyPublicMediaURLResolver) CanonicalPublicMediaURL(value string) string {
	return strings.Replace(value, "http://media-internal.test/uploads/", "https://storefront.test/uploads/", 1)
}

func TestPublishedPolicyProjectsInlineUploadsAndPreservesFormattingAndExternalLinks(t *testing.T) {
	const body = `<div id="crash-replacement-claim-process"><h2>Claims</h2><p style="text-align: center"><strong>Submit photos</strong></p><img src="http://media-internal.test/uploads/warranty/claim.webp?width=800" alt="Claim example"><a href="https://example.com/proof">Evidence</a></div>`
	mapped := storefrontPolicyRichTextWithPublicMediaURLs(testStorefrontPolicyPublicMediaURLResolver{}, body)
	require.Contains(t, mapped, `id="crash-replacement-claim-process"`)
	require.Contains(t, mapped, `<p style="text-align: center"><strong>Submit photos</strong></p>`)
	require.Contains(t, mapped, `src="https://storefront.test/uploads/warranty/claim.webp?width=800"`)
	require.Contains(t, mapped, `<a href="https://example.com/proof">Evidence</a>`)
	require.NotContains(t, mapped, "media-internal.test")
	require.Equal(t, mapped, storefrontPolicyRichTextWithPublicMediaURLs(testStorefrontPolicyPublicMediaURLResolver{}, mapped))
}
