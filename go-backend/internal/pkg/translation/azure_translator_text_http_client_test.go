package translation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAzureTranslatorTextHTTPClientTranslateTextBuildsAPIKeyRequestAndParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, http.MethodPost, request.Method)
		require.Equal(t, "/translate", request.URL.Path)
		require.Equal(t, "3.0", request.URL.Query().Get("api-version"))
		require.Equal(t, "zh-Hans", request.URL.Query().Get("from"))
		require.Equal(t, "de", request.URL.Query().Get("to"))
		require.Equal(t, "html", request.URL.Query().Get("textType"))
		require.Equal(t, "test-api-key", request.Header.Get("Ocp-Apim-Subscription-Key"))
		require.Equal(t, "westeurope", request.Header.Get("Ocp-Apim-Subscription-Region"))

		var requestItems []azureTranslatorTextRequestItem
		require.NoError(t, json.NewDecoder(request.Body).Decode(&requestItems))
		require.Equal(t, []azureTranslatorTextRequestItem{{Text: "<p>Hello __PROTECTED_TOKEN_0__</p>"}}, requestItems)

		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`[{"translations":[{"text":"<p>Hallo __PROTECTED_TOKEN_0__</p>","to":"de"}]}]`))
	}))
	defer server.Close()

	client, err := NewAzureTranslatorTextHTTPClient(AzureTranslatorTextHTTPClientConfiguration{
		APIBaseURL:         server.URL,
		APIKey:             "test-api-key",
		SubscriptionRegion: "westeurope",
	})
	require.NoError(t, err)

	response, err := client.TranslateText(context.Background(), TranslationProviderTextRequest{
		SourceLocale: "zh_cn",
		TargetLocale: "de",
		Text:         "<p>Hello __PROTECTED_TOKEN_0__</p>",
		ContentType:  TranslationProviderContentTypeHTML,
	})
	require.NoError(t, err)
	require.Equal(t, "<p>Hallo __PROTECTED_TOKEN_0__</p>", response.TranslatedText)
	require.Equal(t, azureTranslatorTextProviderCode, response.ProviderCode)
	require.Equal(t, "azure-translator-v3", response.ProviderModel)
	require.Equal(t, 34, response.Usage.InputCharacters)
	require.Equal(t, 34, response.Usage.OutputCharacters)
}

func TestNewAzureTranslatorTextHTTPClientRequiresAPIKeyAndValidBaseURL(t *testing.T) {
	_, err := NewAzureTranslatorTextHTTPClient(AzureTranslatorTextHTTPClientConfiguration{})
	require.ErrorContains(t, err, "API key is required")

	_, err = NewAzureTranslatorTextHTTPClient(AzureTranslatorTextHTTPClientConfiguration{
		APIKey:     "test-api-key",
		APIBaseURL: "not a URL",
	})
	require.ErrorContains(t, err, "absolute URL")
}

func TestAzureTranslatorTextHTTPClientClassifiesHTTPFailures(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		kind      TranslationProviderErrorKind
		retryable bool
	}{
		{name: "bad request", status: http.StatusBadRequest, kind: TranslationProviderErrorKindInvalidInput, retryable: false},
		{name: "unauthorized", status: http.StatusUnauthorized, kind: TranslationProviderErrorKindAuthentication, retryable: false},
		{name: "forbidden", status: http.StatusForbidden, kind: TranslationProviderErrorKindAuthentication, retryable: false},
		{name: "rate limited", status: http.StatusTooManyRequests, kind: TranslationProviderErrorKindRateLimited, retryable: true},
		{name: "request timeout", status: http.StatusRequestTimeout, kind: TranslationProviderErrorKindTimeout, retryable: true},
		{name: "server failure", status: http.StatusBadGateway, kind: TranslationProviderErrorKindProvider, retryable: true},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(testCase.status)
			}))
			defer server.Close()

			client, err := NewAzureTranslatorTextHTTPClient(AzureTranslatorTextHTTPClientConfiguration{
				APIBaseURL: server.URL,
				APIKey:     "test-api-key",
			})
			require.NoError(t, err)

			_, err = client.TranslateText(context.Background(), TranslationProviderTextRequest{
				SourceLocale: "en",
				TargetLocale: "de",
				Text:         "Hello",
			})
			var providerError TranslationProviderError
			require.True(t, errors.As(err, &providerError))
			require.Equal(t, testCase.kind, providerError.Kind)
			require.Equal(t, testCase.retryable, providerError.Retryable)
		})
	}
}

func TestAzureTranslatorTextHTTPClientClassifiesTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewAzureTranslatorTextHTTPClient(AzureTranslatorTextHTTPClientConfiguration{
		APIBaseURL: server.URL,
		APIKey:     "test-api-key",
		HTTPClient: &http.Client{Timeout: 10 * time.Millisecond},
	})
	require.NoError(t, err)

	_, err = client.TranslateText(context.Background(), TranslationProviderTextRequest{
		SourceLocale: "en",
		TargetLocale: "de",
		Text:         "Hello",
	})
	var providerError TranslationProviderError
	require.True(t, errors.As(err, &providerError))
	require.Equal(t, TranslationProviderErrorKindTimeout, providerError.Kind)
	require.True(t, providerError.Retryable)
}

func TestAzureTranslatorTextHTTPClientRejectsMissingTranslationFieldsBeforeHTTPCall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		t.Fatal("HTTP call should not be made for invalid input")
	}))
	defer server.Close()

	client, err := NewAzureTranslatorTextHTTPClient(AzureTranslatorTextHTTPClientConfiguration{
		APIBaseURL: server.URL,
		APIKey:     "test-api-key",
	})
	require.NoError(t, err)

	_, err = client.TranslateText(context.Background(), TranslationProviderTextRequest{
		SourceLocale: "en",
		TargetLocale: "de",
		Text:         strings.TrimSpace(""),
	})
	var providerError TranslationProviderError
	require.True(t, errors.As(err, &providerError))
	require.Equal(t, TranslationProviderErrorKindInvalidInput, providerError.Kind)
	require.False(t, providerError.Retryable)
}
