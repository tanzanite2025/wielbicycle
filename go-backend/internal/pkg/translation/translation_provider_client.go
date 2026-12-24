package translation

import "context"

// TranslationProviderClient translates a single text item for the job executor.
type TranslationProviderClient interface {
	TranslateText(ctx context.Context, request TranslationProviderTextRequest) (TranslationProviderTextResponse, error)
}

// BatchTextTranslationProvider returns a slice in input-text order for each requested locale.
type BatchTextTranslationProvider interface {
	TranslateTextsToLocales(ctx context.Context, request BatchTextTranslationRequest) (map[string][]string, error)
}

type BatchTextTranslationRequest struct {
	SourceLocale  string
	TargetLocales []string
	Texts         []string
	ContentType   TranslationProviderContentType
}

// TranslationProviderTextRequest contains one provider-neutral translation
// request. The service layer is responsible for converting resource fields to
// this request shape and for protecting tokens before the call.
type TranslationProviderTextRequest struct {
	SourceLocale    string
	TargetLocale    string
	Text            string
	ContentType     TranslationProviderContentType
	ProtectedTokens []string
	GlossaryEntries []TranslationProviderGlossaryEntry
	IdempotencyKey  string
}

// TranslationProviderContentType tells a provider adapter how to preserve the
// input structure while translating its human-readable text.
type TranslationProviderContentType string

const (
	TranslationProviderContentTypePlainText TranslationProviderContentType = "plain_text"
	TranslationProviderContentTypeHTML      TranslationProviderContentType = "html"
	TranslationProviderContentTypeMarkdown  TranslationProviderContentType = "markdown"
	TranslationProviderContentTypeJSONValue TranslationProviderContentType = "json_value"
)

// TranslationProviderGlossaryEntry carries one preferred term or protected
// term to a provider adapter without exposing storage-specific glossary rows.
type TranslationProviderGlossaryEntry struct {
	SourceTerm string
	TargetTerm string
	Protected  bool
}

// TranslationProviderTextResponse contains the provider-neutral result and
// usage metadata needed for auditing and later cost controls.
type TranslationProviderTextResponse struct {
	TranslatedText string
	ProviderCode   string
	ProviderModel  string
	Usage          TranslationProviderUsage
}

// TranslationProviderUsage holds provider-reported or locally calculated
// usage. A provider may leave fields at zero when it does not expose them.
type TranslationProviderUsage struct {
	InputCharacters  int
	OutputCharacters int
	InputTokens      int
	OutputTokens     int
}

// TranslationProviderErrorKind classifies failures so the router can later
// distinguish retryable failures from invalid requests and authentication
// failures.
type TranslationProviderErrorKind string

const (
	TranslationProviderErrorKindNetwork        TranslationProviderErrorKind = "network"
	TranslationProviderErrorKindTimeout        TranslationProviderErrorKind = "timeout"
	TranslationProviderErrorKindRateLimited    TranslationProviderErrorKind = "rate_limited"
	TranslationProviderErrorKindAuthentication TranslationProviderErrorKind = "authentication"
	TranslationProviderErrorKindInvalidInput   TranslationProviderErrorKind = "invalid_input"
	TranslationProviderErrorKindProvider       TranslationProviderErrorKind = "provider"
)

// TranslationProviderError is the normalized error shape that provider
// adapters should return. The original provider response must not be stored in
// this value when it contains credentials or customer content.
type TranslationProviderError struct {
	Kind              TranslationProviderErrorKind
	Retryable         bool
	Message           string
	ProviderErrorCode string
}

// Error implements the error interface while keeping the normalized message
// available to the task service and audit layer.
func (providerError TranslationProviderError) Error() string {
	return providerError.Message
}
