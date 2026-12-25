package service

import (
	"context"
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"commerce-platform/internal/pkg/translation"
	"golang.org/x/net/html"
)

type policyTranslationSegment struct {
	text  string
	apply func(string)
}

type policyRichTextTranslationBatch struct {
	segments       []policyTranslationSegment
	renderRichText []func()
}

func (batch *policyRichTextTranslationBatch) addTextSegment(text string, apply func(string)) {
	start := strings.TrimLeftFunc(text, unicode.IsSpace)
	trimmed := strings.TrimRightFunc(start, unicode.IsSpace)
	if strings.IndexFunc(trimmed, unicode.IsLetter) < 0 {
		return
	}
	prefix, suffix := text[:len(text)-len(start)], start[len(trimmed):]
	batch.segments = append(batch.segments, policyTranslationSegment{trimmed, func(translated string) {
		apply(prefix + translated + suffix)
	}})
}

func (batch *policyRichTextTranslationBatch) addPlainField(field *string) {
	batch.addTextSegment(*field, func(value string) { *field = value })
}

func (batch *policyRichTextTranslationBatch) addRichTextField(field *string) error {
	if *field == "" {
		return nil
	}
	tokens := html.NewTokenizer(strings.NewReader(*field))
	firstSegment := len(batch.segments)
	hasMarkup := false
	var parts []string
	for {
		tokenType := tokens.Next()
		if tokenType == html.ErrorToken {
			if !errors.Is(tokens.Err(), io.EOF) {
				return tokens.Err()
			}
			break
		}
		index := len(parts)
		parts = append(parts, string(tokens.Raw()))
		if tokenType == html.TextToken {
			batch.addTextSegment(string(tokens.Text()), func(value string) { parts[index] = stdhtml.EscapeString(value) })
			continue
		}
		hasMarkup = true
		if tokenType != html.StartTagToken && tokenType != html.SelfClosingTagToken {
			continue
		}
		tag := tokens.Token()
		if tag.Data != "img" {
			continue
		}
		for attrIndex, attribute := range tag.Attr {
			if attribute.Key == "alt" {
				batch.addTextSegment(attribute.Val, func(value string) {
					tag.Attr[attrIndex].Val = value
					parts[index] = tag.String()
				})
				break
			}
		}
	}
	if !hasMarkup {
		batch.segments = batch.segments[:firstSegment]
		batch.addPlainField(field)
		return nil
	}
	batch.renderRichText = append(batch.renderRichText, func() { *field = strings.Join(parts, "") })
	return nil
}

func (batch *policyRichTextTranslationBatch) validateProviderLimits() error {
	for _, segment := range batch.segments {
		if utf8.RuneCountInString(segment.text) > translation.VolcengineTranslateTextMaximumBatchCharacters {
			return fmt.Errorf("one text segment exceeds %d characters", translation.VolcengineTranslateTextMaximumBatchCharacters)
		}
	}
	return nil
}

func (batch *policyRichTextTranslationBatch) translateToLocale(ctx context.Context, provider translation.BatchTextTranslationProvider, sourceLocale, targetLocale string) error {
	for start := 0; start < len(batch.segments); {
		texts := make([]string, 0, translation.VolcengineTranslateTextMaximumBatchEntries)
		end, characters := start, 0
		for end < len(batch.segments) && len(texts) < translation.VolcengineTranslateTextMaximumBatchEntries {
			characters += utf8.RuneCountInString(batch.segments[end].text)
			if characters > translation.VolcengineTranslateTextMaximumBatchCharacters {
				break
			}
			texts = append(texts, batch.segments[end].text)
			end++
		}
		translations, err := provider.TranslateTextsToLocales(ctx, translation.BatchTextTranslationRequest{
			SourceLocale: sourceLocale, TargetLocales: []string{targetLocale}, Texts: texts,
			ContentType: translation.TranslationProviderContentTypePlainText,
		})
		if err != nil {
			return err
		}
		translated := translations[targetLocale]
		if len(translated) != len(texts) {
			return errors.New("incomplete policy translation")
		}
		for index, value := range translated {
			value = strings.TrimSpace(value)
			if value == "" {
				return errors.New("empty policy translation")
			}
			batch.segments[start+index].apply(value)
		}
		start = end
	}
	for _, render := range batch.renderRichText {
		render()
	}
	return nil
}
