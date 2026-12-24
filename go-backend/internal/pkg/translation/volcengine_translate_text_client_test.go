package translation

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"commerce-platform/internal/pkg/locales"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type volcengineTranslateTestRoundTrip func(*http.Request) (*http.Response, error)

func (roundTrip volcengineTranslateTestRoundTrip) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

func newVolcengineTranslateTestClient(t *testing.T, roundTrip volcengineTranslateTestRoundTrip) *VolcengineTextTranslationClient {
	t.Helper()
	client, err := NewVolcengineTextTranslationClient("test-access", "local-secret")
	require.NoError(t, err)
	client.httpClient.Transport = roundTrip
	return client
}

func newVolcengineTranslateTestHTTPResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestVolcengineTranslateTextSignsOneRequestPerHomeSEOTargetWithBothFieldsInOrder(t *testing.T) {
	targets := slices.DeleteFunc(locales.EnabledLocaleCodes(), func(code string) bool { return code == "zh_cn" })
	require.Len(t, targets, 19)
	calls := map[string]int{}
	var mutex sync.Mutex
	client := newVolcengineTranslateTestClient(t, func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "https://translate.volcengineapi.com/?Action=TranslateText&Version=2020-06-01", r.URL.String())
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.NotEmpty(t, r.Header.Get("X-Date"))
		assert.NotEmpty(t, r.Header.Get("X-Content-Sha256"))
		assert.Contains(t, r.Header.Get("Authorization"), "Credential=test-access/")
		assert.Contains(t, r.Header.Get("Authorization"), "/cn-north-1/translate/request")
		assert.NotContains(t, r.Header.Get("Authorization"), "local-secret")
		var input struct {
			SourceLanguage, TargetLanguage string
			TextList                       []string
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			return nil, err
		}
		assert.Equal(t, "zh", input.SourceLanguage)
		assert.Equal(t, []string{"中文标题", "中文描述"}, input.TextList)
		mutex.Lock()
		calls[input.TargetLanguage]++
		mutex.Unlock()
		body, err := json.Marshal(map[string]any{"TranslationList": []map[string]string{
			{"Translation": input.TargetLanguage + " title"}, {"Translation": input.TargetLanguage + " description"},
		}})
		if err != nil {
			return nil, err
		}
		return newVolcengineTranslateTestHTTPResponse(200, string(body)), nil
	})
	translated, err := client.TranslateTextsToLocales(t.Context(), BatchTextTranslationRequest{
		SourceLocale: "zh_cn", TargetLocales: targets, Texts: []string{"中文标题", "中文描述"}, ContentType: TranslationProviderContentTypePlainText,
	})
	require.NoError(t, err)
	require.Len(t, calls, 19)
	require.Len(t, translated, 19)
	for _, locale := range targets {
		require.Equal(t, 1, calls[locale])
		require.Equal(t, []string{locale + " title", locale + " description"}, translated[locale])
	}
}

func TestVolcengineTranslateTextRejectsInvalidInputBeforeAnyProviderRequest(t *testing.T) {
	client := newVolcengineTranslateTestClient(t, func(*http.Request) (*http.Response, error) {
		t.Error("invalid request reached the provider")
		return nil, errors.New("unexpected request")
	})
	for _, request := range []BatchTextTranslationRequest{
		{SourceLocale: "zh_cn", TargetLocales: []string{"de"}, Texts: []string{" "}},
		{SourceLocale: "zh_cn", TargetLocales: []string{"de", "de"}, Texts: []string{"你好"}},
		{SourceLocale: "zh_cn", TargetLocales: []string{"de"}, Texts: []string{strings.Repeat("界", 5001)}},
		{SourceLocale: "zh_cn", TargetLocales: []string{"de"}, Texts: make([]string, 17)},
		{SourceLocale: "zh_cn", TargetLocales: []string{"de"}, Texts: []string{"<p>Hello</p>"}, ContentType: TranslationProviderContentTypeHTML},
	} {
		_, err := client.TranslateTextsToLocales(t.Context(), request)
		var providerError TranslationProviderError
		require.ErrorAs(t, err, &providerError)
		require.Equal(t, TranslationProviderErrorKindInvalidInput, providerError.Kind)
	}
}

func TestVolcengineTranslationCredentialFormatRejectsPastedLabelsWithoutEchoingSecrets(t *testing.T) {
	require.NoError(t, ValidateVolcengineTranslationCredentialFormat("AKLTEXAMPLE123", "example+/secret=="))
	for _, accessKeyID := range []string{"example-id==", "Access Key ID: example", "example/key", "example\nkey", "“example”"} {
		err := ValidateVolcengineTranslationCredentialFormat(accessKeyID, "test-secret")
		require.ErrorIs(t, err, ErrMalformedVolcengineAccessKeyID)
		require.NotContains(t, err.Error(), accessKeyID)
	}
	require.ErrorIs(t, ValidateVolcengineTranslationCredentialFormat("example-id", "example\nsecret"), ErrMalformedVolcengineSecretAccessKey)
}

func TestVolcengineTranslateTextReturnsNoPartialBatchAndClassifiesProviderErrors(t *testing.T) {
	for _, test := range []struct {
		name      string
		status    int
		body      string
		kind      TranslationProviderErrorKind
		retryable bool
	}{
		{"auth", 403, "private upstream error", TranslationProviderErrorKindAuthentication, false},
		{"invalid authorization with bad request status", 400, `{"ResponseMetadata":{"Error":{"Code":"InvalidAuthorization"}}}`, TranslationProviderErrorKindAuthentication, false},
		{"invalid access key with success status", 200, `{"ResponseMetadata":{"Error":{"Code":"InvalidAccessKey"}}}`, TranslationProviderErrorKindAuthentication, false},
		{"rate limit", 200, `{"ResponseMetadata":{"Error":{"Code":"-429","Message":"private upstream error"}}}`, TranslationProviderErrorKindRateLimited, true},
		{"unsupported direction", 400, `{"ResponseMetadata":{"Error":{"Code":"-415"}}}`, TranslationProviderErrorKindInvalidInput, false},
		{"service error", 200, `{"ResponseMetadata":{"Error":{"Code":"-500"}}}`, TranslationProviderErrorKindProvider, true},
		{"missing row", 200, `{"TranslationList":[]}`, TranslationProviderErrorKindProvider, true},
		{"empty text", 200, `{"TranslationList":[{"Translation":" "}]}`, TranslationProviderErrorKindProvider, true},
		{"malformed", 200, "private upstream error", TranslationProviderErrorKindProvider, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newVolcengineTranslateTestClient(t, func(r *http.Request) (*http.Response, error) {
				var input struct{ TargetLanguage string }
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					return nil, err
				}
				if input.TargetLanguage == "en" {
					return newVolcengineTranslateTestHTTPResponse(200, `{"TranslationList":[{"Translation":"hello"}]}`), nil
				}
				return newVolcengineTranslateTestHTTPResponse(test.status, test.body), nil
			})
			got, err := client.TranslateTextsToLocales(t.Context(), BatchTextTranslationRequest{SourceLocale: "zh_cn", TargetLocales: []string{"en", "de"}, Texts: []string{"你好"}})
			require.Nil(t, got)
			var providerError TranslationProviderError
			require.ErrorAs(t, err, &providerError)
			require.Equal(t, test.kind, providerError.Kind)
			require.Equal(t, test.retryable, providerError.Retryable)
			require.NotContains(t, err.Error(), "private upstream error")
		})
	}
}

func TestVolcenginePreviewRejectsStoredAccessKeyIDContainingEqualsBeforeSendingAnyRequest(t *testing.T) {
	client := newVolcengineTranslateTestClient(t, func(*http.Request) (*http.Response, error) {
		t.Error("invalid access key ID reached the provider")
		return nil, errors.New("unexpected request")
	})
	client.credentials.AccessKeyID = "example-id=="
	for _, secret := range []string{"example-secret==", "AKLTEXAMPLE123"} {
		client.credentials.SecretAccessKey = secret
		_, err := client.TranslateText(t.Context(), TranslationProviderTextRequest{SourceLocale: "zh_cn", TargetLocale: "en", Text: "你好"})
		require.ErrorIs(t, err, ErrMalformedVolcengineAccessKeyID)
		require.Equal(t, strings.HasPrefix(secret, "AKLT"), strings.Contains(err.Error(), "核对两栏顺序"))
		require.NotContains(t, err.Error(), client.credentials.AccessKeyID)
		require.NotContains(t, err.Error(), secret)
	}
}

func TestVolcengineTranslateTextHonorsCancellationAndSingleTextUsage(t *testing.T) {
	var calls atomic.Int32
	client := newVolcengineTranslateTestClient(t, func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return newVolcengineTranslateTestHTTPResponse(200, `{"TranslationList":[{"Translation":"hello"}]}`), nil
	})
	input := TranslationProviderTextRequest{SourceLocale: "zh_cn", TargetLocale: "en", Text: "你好"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := client.TranslateText(ctx, input)
	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, calls.Load())
	result, err := client.TranslateText(t.Context(), input)
	require.NoError(t, err)
	require.Equal(t, "hello", result.TranslatedText)
	require.Equal(t, TranslationProviderUsage{InputCharacters: 2, OutputCharacters: 5}, result.Usage)
	require.EqualValues(t, 1, calls.Load())
}

func TestLiveVolcengineTranslateTextChineseToEnglish(t *testing.T) {
	if os.Getenv("RUN_LIVE_VOLCENGINE_TRANSLATE_TEST") != "1" {
		t.Skip("set RUN_LIVE_VOLCENGINE_TRANSLATE_TEST=1 to send one Chinese phrase to Volcengine")
	}
	client, err := NewVolcengineTextTranslationClient(os.Getenv("VOLCENGINE_TRANSLATE_ACCESS_KEY_ID"), os.Getenv("VOLCENGINE_TRANSLATE_SECRET_ACCESS_KEY"))
	require.NoError(t, err)
	result, err := client.TranslateText(t.Context(), TranslationProviderTextRequest{SourceLocale: "zh_cn", TargetLocale: "en", Text: "自行车轮组"})
	var providerError TranslationProviderError
	if errors.As(err, &providerError) {
		t.Logf("TranslateText error category %s, provider code %s", providerError.Kind, providerError.ProviderErrorCode)
	}
	require.NoError(t, err)
	require.NotEmpty(t, strings.TrimSpace(result.TranslatedText))
	require.Regexp(t, "[A-Za-z]", result.TranslatedText, "expected English text for 自行车轮组")
	t.Logf("自行车轮组 → %s", result.TranslatedText)
}
