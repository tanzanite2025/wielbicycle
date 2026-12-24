package translation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const azureTranslatorTextProviderCode = "azure_translator"

const defaultAzureTranslatorTextAPIBaseURL = "https://api.cognitive.microsofttranslator.com"

// AzureTranslatorTextHTTPClientConfiguration contains the runtime settings
// needed to call Azure Translator. The API key is supplied by the backend
// secret boundary and is never serialized into a request URL.
type AzureTranslatorTextHTTPClientConfiguration struct {
	APIBaseURL         string
	APIKey             string
	SubscriptionRegion string
	HTTPClient         *http.Client
}

// AzureTranslatorTextHTTPClient adapts single-text and batch requests to Azure Translator v3.
type AzureTranslatorTextHTTPClient struct {
	apiBaseURL         string
	apiKey             string
	subscriptionRegion string
	httpClient         *http.Client
}

// NewAzureTranslatorTextHTTPClient creates an Azure Translator client with a
// configurable endpoint so local httptest servers can exercise the adapter.
func NewAzureTranslatorTextHTTPClient(configuration AzureTranslatorTextHTTPClientConfiguration) (*AzureTranslatorTextHTTPClient, error) {
	if strings.TrimSpace(configuration.APIKey) == "" {
		return nil, errors.New("azure translator API key is required")
	}

	apiBaseURL := strings.TrimRight(strings.TrimSpace(configuration.APIBaseURL), "/")
	if apiBaseURL == "" {
		apiBaseURL = defaultAzureTranslatorTextAPIBaseURL
	}
	parsedBaseURL, err := url.Parse(apiBaseURL)
	if err != nil || parsedBaseURL.Scheme == "" || parsedBaseURL.Host == "" {
		return nil, errors.New("azure translator API base URL must be an absolute URL")
	}

	httpClient := configuration.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	return &AzureTranslatorTextHTTPClient{
		apiBaseURL:         apiBaseURL,
		apiKey:             configuration.APIKey,
		subscriptionRegion: strings.TrimSpace(configuration.SubscriptionRegion),
		httpClient:         httpClient,
	}, nil
}

// TranslateText sends one text value to Azure Translator and normalizes the
// response and HTTP failure categories for the translation service layer.
func (client *AzureTranslatorTextHTTPClient) TranslateText(ctx context.Context, request TranslationProviderTextRequest) (TranslationProviderTextResponse, error) {
	translations, err := client.TranslateTextsToLocales(ctx, BatchTextTranslationRequest{
		SourceLocale:  request.SourceLocale,
		TargetLocales: []string{request.TargetLocale},
		Texts:         []string{request.Text},
		ContentType:   request.ContentType,
	})
	if err != nil {
		return TranslationProviderTextResponse{}, err
	}
	translatedText := translations[request.TargetLocale][0]
	return TranslationProviderTextResponse{
		TranslatedText: translatedText,
		ProviderCode:   azureTranslatorTextProviderCode,
		ProviderModel:  "azure-translator-v3",
		Usage: TranslationProviderUsage{
			InputCharacters:  utf8.RuneCountInString(request.Text),
			OutputCharacters: utf8.RuneCountInString(translatedText),
		},
	}, nil
}

func (client *AzureTranslatorTextHTTPClient) TranslateTextsToLocales(ctx context.Context, request BatchTextTranslationRequest) (map[string][]string, error) {
	if strings.TrimSpace(request.SourceLocale) == "" {
		return nil, newAzureTranslatorInvalidInputError("source locale is required")
	}
	if len(request.TargetLocales) == 0 || len(request.Texts) == 0 {
		return nil, newAzureTranslatorInvalidInputError("target locales and source texts are required")
	}
	items := make([]azureTranslatorTextRequestItem, 0, len(request.Texts))
	for _, sourceText := range request.Texts {
		if strings.TrimSpace(sourceText) == "" {
			return nil, newAzureTranslatorInvalidInputError("text is required")
		}
		items = append(items, azureTranslatorTextRequestItem{Text: sourceText})
	}
	requestBody, err := json.Marshal(items)
	if err != nil {
		return nil, newAzureTranslatorProviderError("failed to encode Azure Translator request", false)
	}

	requestURL, err := url.Parse(client.apiBaseURL + "/translate")
	if err != nil {
		return nil, newAzureTranslatorProviderError("failed to build Azure Translator request URL", false)
	}
	query := requestURL.Query()
	query.Set("api-version", "3.0")
	query.Set("from", azureTranslatorLanguageCode(request.SourceLocale))
	localesByAzureCode := make(map[string]string, len(request.TargetLocales))
	for _, locale := range request.TargetLocales {
		code := azureTranslatorLanguageCode(locale)
		key := strings.ToLower(code)
		if _, exists := localesByAzureCode[key]; exists || code == "" {
			return nil, newAzureTranslatorInvalidInputError("target locales must be distinct and nonempty")
		}
		localesByAzureCode[key] = locale
		query.Add("to", code)
	}
	if request.ContentType == TranslationProviderContentTypeHTML {
		query.Set("textType", "html")
	}
	requestURL.RawQuery = query.Encode()

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL.String(), bytes.NewReader(requestBody))
	if err != nil {
		return nil, newAzureTranslatorProviderError("failed to create Azure Translator request", false)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Ocp-Apim-Subscription-Key", client.apiKey)
	if client.subscriptionRegion != "" {
		httpRequest.Header.Set("Ocp-Apim-Subscription-Region", client.subscriptionRegion)
	}

	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, TranslationProviderError{
				Kind:      TranslationProviderErrorKindTimeout,
				Retryable: true,
				Message:   "Azure Translator request timed out",
			}
		}
		return nil, TranslationProviderError{
			Kind:      TranslationProviderErrorKindNetwork,
			Retryable: true,
			Message:   "Azure Translator request failed before receiving a response",
		}
	}
	defer func() { _ = httpResponse.Body.Close() }()

	if httpResponse.StatusCode < http.StatusOK || httpResponse.StatusCode >= http.StatusMultipleChoices {
		return nil, azureTranslatorHTTPError(httpResponse.StatusCode)
	}

	responseBody, err := io.ReadAll(io.LimitReader(httpResponse.Body, 1<<20))
	if err != nil {
		return nil, newAzureTranslatorProviderError("failed to read Azure Translator response", true)
	}

	var decodedResponse []azureTranslatorTextResponseItem
	if err := json.Unmarshal(responseBody, &decodedResponse); err != nil || len(decodedResponse) != len(items) {
		return nil, newAzureTranslatorProviderError("Azure Translator returned an invalid number of text results", true)
	}
	textsByLocale := make(map[string][]string, len(localesByAzureCode))
	for fieldIndex, result := range decodedResponse {
		if len(result.Translations) != len(localesByAzureCode) {
			return nil, newAzureTranslatorProviderError("Azure Translator returned an incomplete set of target locales", true)
		}
		for _, translated := range result.Translations {
			locale, exists := localesByAzureCode[strings.ToLower(translated.To)]
			if !exists || len(textsByLocale[locale]) != fieldIndex || strings.TrimSpace(translated.Text) == "" {
				return nil, newAzureTranslatorProviderError("Azure Translator returned invalid or duplicate target text", true)
			}
			textsByLocale[locale] = append(textsByLocale[locale], translated.Text)
		}
	}
	return textsByLocale, nil
}

type azureTranslatorTextRequestItem struct {
	Text string `json:"Text"`
}

type azureTranslatorTextResponseItem struct {
	Translations []azureTranslatorTextResponseTranslation `json:"translations"`
}

type azureTranslatorTextResponseTranslation struct {
	Text string `json:"text"`
	To   string `json:"to"`
}

func azureTranslatorLanguageCode(locale string) string {
	normalizedLocale := strings.ToLower(strings.TrimSpace(locale))
	switch normalizedLocale {
	case "zh_cn", "zh-cn", "zh-hans", "zh_simplified":
		return "zh-Hans"
	case "zh_tw", "zh-tw", "zh-hant", "zh_traditional":
		return "zh-Hant"
	default:
		return strings.TrimSpace(locale)
	}
}

func newAzureTranslatorInvalidInputError(message string) error {
	return TranslationProviderError{
		Kind:      TranslationProviderErrorKindInvalidInput,
		Retryable: false,
		Message:   message,
	}
}

func newAzureTranslatorProviderError(message string, retryable bool) error {
	return TranslationProviderError{
		Kind:      TranslationProviderErrorKindProvider,
		Retryable: retryable,
		Message:   message,
	}
}

func azureTranslatorHTTPError(statusCode int) error {
	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return TranslationProviderError{
			Kind:      TranslationProviderErrorKindAuthentication,
			Retryable: false,
			Message:   fmt.Sprintf("Azure Translator authentication failed with HTTP %d", statusCode),
		}
	case http.StatusBadRequest:
		return TranslationProviderError{
			Kind:      TranslationProviderErrorKindInvalidInput,
			Retryable: false,
			Message:   "Azure Translator rejected the request parameters",
		}
	case http.StatusTooManyRequests:
		return TranslationProviderError{
			Kind:      TranslationProviderErrorKindRateLimited,
			Retryable: true,
			Message:   "Azure Translator rate limit was reached",
		}
	case http.StatusRequestTimeout:
		return TranslationProviderError{
			Kind:      TranslationProviderErrorKindTimeout,
			Retryable: true,
			Message:   "Azure Translator returned a request timeout",
		}
	default:
		if statusCode >= http.StatusInternalServerError {
			return TranslationProviderError{
				Kind:      TranslationProviderErrorKindProvider,
				Retryable: true,
				Message:   fmt.Sprintf("Azure Translator returned HTTP %d", statusCode),
			}
		}
		return TranslationProviderError{
			Kind:      TranslationProviderErrorKindProvider,
			Retryable: false,
			Message:   fmt.Sprintf("Azure Translator returned HTTP %d", statusCode),
		}
	}
}
