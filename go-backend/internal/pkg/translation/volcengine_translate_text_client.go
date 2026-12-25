package translation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/volcengine/volc-sdk-golang/base"
	"golang.org/x/sync/errgroup"
)

const volcengineTranslateTextEndpoint = "https://translate.volcengineapi.com/?Action=TranslateText&Version=2020-06-01"

var volcengineTranslateErrorCodeFormat = regexp.MustCompile(`^(-?[0-9]{1,8}|[A-Za-z][A-Za-z0-9_.-]{0,63})$`)

var ErrMalformedVolcengineAccessKeyID = errors.New("请在第一栏填写火山引擎「访问密钥」中的完整 Access Key ID（长期密钥 ID 以 AKLT 开头）")
var ErrMalformedVolcengineSecretAccessKey = errors.New("提供的 Secret Access Key 含有空白或不可见字符，请重新粘贴对应的密钥值")

func ValidateVolcengineTranslationCredentialFormat(accessKeyID, secretAccessKey string) error {
	if strings.Contains(accessKeyID, "=") {
		if strings.HasPrefix(secretAccessKey, "AKLT") {
			return fmt.Errorf("%w。当前第一栏含有等号，第二栏以 AKLT 开头，请核对两栏顺序", ErrMalformedVolcengineAccessKeyID)
		}
		return fmt.Errorf("%w。当前第一栏含有等号，请重新复制 ID；第二栏 Secret Access Key 应保留完整原值", ErrMalformedVolcengineAccessKeyID)
	}
	if strings.ContainsAny(accessKeyID, "/,:\"'\\") || strings.IndexFunc(accessKeyID, func(r rune) bool {
		return r <= ' ' || r >= 127
	}) >= 0 {
		return ErrMalformedVolcengineAccessKeyID
	}
	if strings.IndexFunc(secretAccessKey, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		return ErrMalformedVolcengineSecretAccessKey
	}
	return nil
}

type VolcengineTextTranslationClient struct {
	credentials base.Credentials
	httpClient  *http.Client
}

func NewVolcengineTextTranslationClient(accessKeyID, secretAccessKey string) (*VolcengineTextTranslationClient, error) {
	accessKeyID, secretAccessKey = strings.TrimSpace(accessKeyID), strings.TrimSpace(secretAccessKey)
	if accessKeyID == "" || secretAccessKey == "" {
		return nil, errors.New("volcengine TranslateText requires both an access key ID and a secret access key")
	}
	return &VolcengineTextTranslationClient{
		credentials: base.Credentials{
			AccessKeyID:     accessKeyID,
			SecretAccessKey: secretAccessKey,
			Service:         "translate",
			Region:          base.RegionCnNorth1,
		},
		httpClient: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func (client *VolcengineTextTranslationClient) TranslateText(ctx context.Context, request TranslationProviderTextRequest) (TranslationProviderTextResponse, error) {
	translations, err := client.TranslateTextsToLocales(ctx, BatchTextTranslationRequest{
		SourceLocale:  request.SourceLocale,
		TargetLocales: []string{request.TargetLocale},
		Texts:         []string{request.Text},
		ContentType:   request.ContentType,
	})
	if err != nil {
		return TranslationProviderTextResponse{}, err
	}
	text := translations[request.TargetLocale][0]
	return TranslationProviderTextResponse{
		TranslatedText: text,
		ProviderCode:   "volcengine_translate",
		ProviderModel:  "TranslateText/2020-06-01",
		Usage: TranslationProviderUsage{
			InputCharacters:  utf8.RuneCountInString(request.Text),
			OutputCharacters: utf8.RuneCountInString(text),
		},
	}, nil
}

func (client *VolcengineTextTranslationClient) TranslateTextsToLocales(ctx context.Context, request BatchTextTranslationRequest) (map[string][]string, error) {
	if err := validateVolcengineTranslateTextRequest(request); err != nil {
		return nil, err
	}
	if err := ValidateVolcengineTranslationCredentialFormat(client.credentials.AccessKeyID, client.credentials.SecretAccessKey); err != nil {
		return nil, err
	}
	// One deadline for the entire preview, including waiting for an available worker.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	requests, requestContext := errgroup.WithContext(ctx)
	requests.SetLimit(3)
	results := make([][]string, len(request.TargetLocales))
	for index, locale := range request.TargetLocales {
		if requestContext.Err() != nil {
			break
		}
		requests.Go(func() error {
			if err := requestContext.Err(); err != nil {
				return err
			}
			texts, err := client.translateTextsToOneVolcengineLanguage(requestContext, request.SourceLocale, locale, request.Texts)
			results[index] = texts
			return err
		})
	}
	if err := requests.Wait(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	translations := make(map[string][]string, len(results))
	for index, locale := range request.TargetLocales {
		translations[locale] = results[index]
	}
	return translations, nil
}

func volcengineTranslateLanguageCode(locale string) string {
	code := strings.ToLower(strings.TrimSpace(locale))
	switch code {
	case "zh_cn", "zh-cn", "zh-hans":
		return "zh"
	default:
		return code
	}
}

const (
	VolcengineTranslateTextMaximumBatchEntries    = 16
	VolcengineTranslateTextMaximumBatchCharacters = 5000
)

func validateVolcengineTranslateTextRequest(request BatchTextTranslationRequest) error {
	invalidInput := func(message string) error {
		return TranslationProviderError{Kind: TranslationProviderErrorKindInvalidInput, Message: message}
	}
	if request.ContentType != "" && request.ContentType != TranslationProviderContentTypePlainText {
		return invalidInput("volcengine TranslateText requires plain text")
	}
	if volcengineTranslateLanguageCode(request.SourceLocale) == "" || len(request.TargetLocales) == 0 {
		return invalidInput("source and target languages are required")
	}
	if len(request.Texts) == 0 || len(request.Texts) > VolcengineTranslateTextMaximumBatchEntries {
		return invalidInput("Volcengine TranslateText accepts between 1 and 16 source texts")
	}
	characters := 0
	for _, text := range request.Texts {
		if strings.TrimSpace(text) == "" {
			return invalidInput("source text is empty")
		}
		characters += utf8.RuneCountInString(text)
	}
	if characters > VolcengineTranslateTextMaximumBatchCharacters {
		return invalidInput("Volcengine TranslateText source texts exceed 5000 characters")
	}
	targets := make(map[string]bool, len(request.TargetLocales))
	for _, locale := range request.TargetLocales {
		code := volcengineTranslateLanguageCode(locale)
		if code == "" || targets[code] {
			return invalidInput("target languages must be distinct and nonempty")
		}
		targets[code] = true
	}
	return nil
}

func (client *VolcengineTextTranslationClient) translateTextsToOneVolcengineLanguage(ctx context.Context, sourceLocale, targetLocale string, texts []string) ([]string, error) {
	body, err := json.Marshal(struct {
		SourceLanguage string
		TargetLanguage string
		TextList       []string
	}{volcengineTranslateLanguageCode(sourceLocale), volcengineTranslateLanguageCode(targetLocale), texts})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, volcengineTranslateTextEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	client.credentials.Sign(request)
	response, err := client.httpClient.Do(request)
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return nil, context.Canceled
		case errors.Is(err, context.DeadlineExceeded):
			return nil, TranslationProviderError{Kind: TranslationProviderErrorKindTimeout, Retryable: true, Message: "Volcengine translation timed out"}
		default:
			return nil, TranslationProviderError{Kind: TranslationProviderErrorKindNetwork, Retryable: true, Message: "Volcengine translation request failed"}
		}
	}
	defer func() { _ = response.Body.Close() }()
	var decoded struct {
		ResponseMetadata struct{ Error *struct{ Code string } }
		TranslationList  []struct{ Translation string }
	}
	payload, err := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
	validResponse := err == nil && len(payload) <= 1<<20 && json.Unmarshal(payload, &decoded) == nil
	if decoded.ResponseMetadata.Error != nil && validResponse {
		return nil, classifyVolcengineTranslateTextError(response.StatusCode, decoded.ResponseMetadata.Error.Code)
	}
	if response.StatusCode != http.StatusOK {
		return nil, classifyVolcengineTranslateTextError(response.StatusCode, "")
	}
	if !validResponse {
		return nil, TranslationProviderError{Kind: TranslationProviderErrorKindProvider, Retryable: true, Message: "invalid Volcengine TranslateText response"}
	}
	if len(decoded.TranslationList) != len(texts) {
		return nil, TranslationProviderError{Kind: TranslationProviderErrorKindProvider, Retryable: true, Message: "Volcengine returned an incomplete list of translations"}
	}
	translations := make([]string, 0, len(texts))
	for _, item := range decoded.TranslationList {
		if strings.TrimSpace(item.Translation) == "" {
			return nil, TranslationProviderError{Kind: TranslationProviderErrorKindProvider, Retryable: true, Message: "Volcengine returned empty translated text"}
		}
		translations = append(translations, item.Translation)
	}
	return translations, nil
}

func classifyVolcengineTranslateTextError(status int, code string) TranslationProviderError {
	result := TranslationProviderError{Kind: TranslationProviderErrorKindProvider, Message: "Volcengine TranslateText request failed"}
	if volcengineTranslateErrorCodeFormat.MatchString(code) {
		result.ProviderErrorCode = code
	}
	// TranslateText reports its own codes in ResponseMetadata.Error, including on HTTP 200.
	switch code {
	case "InvalidAuthorization", "InvalidCredential", "InvalidAccessKey", "SignatureDoesNotMatch", "SignatureDoseNotMatch", "InvalidSignature", "AccessDenied":
		status = http.StatusForbidden
	case "-400", "-415":
		status = http.StatusBadRequest
	case "-429":
		status = http.StatusTooManyRequests
	case "-500":
		status = http.StatusInternalServerError
	}
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		result.Kind = TranslationProviderErrorKindAuthentication
		result.Message = "Volcengine rejected the credentials or TranslateText permission"
	case http.StatusBadRequest:
		result.Kind = TranslationProviderErrorKindInvalidInput
		result.Message = "Volcengine rejected the translation parameters or language direction"
	case http.StatusTooManyRequests:
		result.Kind, result.Retryable = TranslationProviderErrorKindRateLimited, true
		result.Message = "Volcengine translation rate limit reached"
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		result.Kind, result.Retryable = TranslationProviderErrorKindTimeout, true
		result.Message = "Volcengine translation timed out"
	default:
		result.Retryable = status >= 500
	}
	return result
}
