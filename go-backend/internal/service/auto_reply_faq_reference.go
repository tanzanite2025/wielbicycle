package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"commerce-platform/internal/domain/faq"
	"commerce-platform/internal/domain/ticket"
)

func (s *TicketService) validateSelectedWebsiteFAQsBeforeSavingAutoReply(rule ticket.AutoReplyRule) error {
	faqIDs := rule.SelectedFAQIDs
	if len(faqIDs) == 0 {
		legacyIDs, err := selectedAutoReplyFAQIDsFromMetadata(rule)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidAutoReplyRule, err)
		}
		faqIDs = legacyIDs
	}

	if rule.MessageType == "faq" && (rule.Type != "keyword" || len(faqIDs) != 1) {
		return fmt.Errorf("%w: keyword FAQ replies require exactly one selected FAQ", ErrInvalidAutoReplyRule)
	}
	if rule.Type == "keyword" && rule.MessageType != "faq" && len(faqIDs) > 0 {
		return fmt.Errorf("%w: select an FAQ reply type before choosing an FAQ", ErrInvalidAutoReplyRule)
	}
	if len(faqIDs) == 0 {
		return nil
	}
	if s.faqRepo == nil {
		return fmt.Errorf("%w: FAQ repository is unavailable", ErrInvalidAutoReplyRule)
	}

	seen := make(map[uint]struct{}, len(faqIDs))
	for _, faqID := range faqIDs {
		if faqID == 0 {
			return fmt.Errorf("%w: FAQ IDs must be positive integers", ErrInvalidAutoReplyRule)
		}
		if _, exists := seen[faqID]; exists {
			return fmt.Errorf("%w: selected FAQ IDs must be distinct", ErrInvalidAutoReplyRule)
		}
		seen[faqID] = struct{}{}
	}

	count, err := s.faqRepo.CountPublishedWebsiteFAQsByIDsAndLocale(faqIDs, rule.Locale)
	if err != nil {
		return err
	}
	if count != int64(len(faqIDs)) {
		return fmt.Errorf("%w: select distinct published website FAQs in the automatic-reply language", ErrInvalidAutoReplyRule)
	}
	return nil
}

func (s *TicketService) validateAutoReplyFAQReference(rule ticket.AutoReplyRule) error {
	if strings.ToLower(strings.TrimSpace(rule.MessageType)) != "faq" {
		return nil
	}
	_, err := s.loadSelectedPublishedWebsiteFAQForAutoReply(rule)
	return err
}

func (s *TicketService) loadSelectedPublishedWebsiteFAQForAutoReply(rule ticket.AutoReplyRule) (*faq.FAQ, error) {
	faqIDs := rule.SelectedFAQIDs
	if len(faqIDs) == 0 {
		legacyIDs, err := selectedAutoReplyFAQIDsFromMetadata(rule)
		if err != nil {
			return nil, fmt.Errorf("%w: FAQ reference is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
		faqIDs = legacyIDs
	}
	if len(faqIDs) != 1 || faqIDs[0] == 0 {
		return nil, fmt.Errorf("%w: keyword FAQ replies require exactly one selected FAQ", ErrInvalidAutoReplyRule)
	}
	if s.faqRepo == nil {
		return nil, fmt.Errorf("%w: FAQ repository is unavailable", ErrInvalidAutoReplyRule)
	}

	count, err := s.faqRepo.CountPublishedWebsiteFAQsByIDsAndLocale(faqIDs, rule.Locale)
	if err != nil {
		return nil, err
	}
	if count != 1 {
		return nil, fmt.Errorf("%w: selected FAQ is not a published website FAQ in the automatic-reply language", ErrInvalidAutoReplyRule)
	}

	item, err := s.faqRepo.FindByID(faqIDs[0])
	if err != nil {
		if IsRecordNotFound(err) {
			return nil, fmt.Errorf("%w: FAQ %d does not exist", ErrInvalidAutoReplyRule, faqIDs[0])
		}
		return nil, err
	}
	if item == nil || strings.ToLower(strings.TrimSpace(item.Status)) != "published" ||
		resolveAutoReplyLocale(item.Locale) != resolveAutoReplyLocale(rule.Locale) {
		return nil, fmt.Errorf("%w: selected FAQ is not published in the automatic-reply language", ErrInvalidAutoReplyRule)
	}
	return item, nil
}

func selectedAutoReplyFAQIDsFromMetadata(rule ticket.AutoReplyRule) ([]uint, error) {
	metadata := strings.TrimSpace(rule.Metadata)
	if metadata == "" {
		return nil, nil
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(metadata), &payload); err != nil {
		return nil, errors.New("FAQ metadata is invalid")
	}
	if rawIDs, exists := payload["welcome_faq_ids"]; exists {
		var values []json.RawMessage
		if err := json.Unmarshal(rawIDs, &values); err != nil {
			return nil, errors.New("welcome FAQ IDs must be a list")
		}
		faqIDs := make([]uint, 0, len(values))
		for _, value := range values {
			var stringValue string
			if err := json.Unmarshal(value, &stringValue); err == nil {
				faqID, parseErr := strconv.ParseUint(strings.TrimSpace(stringValue), 10, 32)
				if parseErr != nil || faqID == 0 {
					return nil, errors.New("welcome FAQ ID is invalid")
				}
				faqIDs = append(faqIDs, uint(faqID))
				continue
			}
			var numericValue uint
			if err := json.Unmarshal(value, &numericValue); err != nil || numericValue == 0 {
				return nil, errors.New("welcome FAQ ID is invalid")
			}
			faqIDs = append(faqIDs, numericValue)
		}
		return faqIDs, nil
	}

	if rawFAQID, exists := payload["faq_id"]; exists {
		var stringValue string
		if err := json.Unmarshal(rawFAQID, &stringValue); err == nil {
			faqID, parseErr := strconv.ParseUint(strings.TrimSpace(stringValue), 10, 32)
			if parseErr != nil || faqID == 0 {
				return nil, errors.New("FAQ ID is invalid")
			}
			return []uint{uint(faqID)}, nil
		}
		var numericValue uint
		if err := json.Unmarshal(rawFAQID, &numericValue); err != nil || numericValue == 0 {
			return nil, errors.New("FAQ ID is invalid")
		}
		return []uint{numericValue}, nil
	}

	return nil, nil
}

func metadataWithoutSelectedWelcomeFAQs(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return "", err
	}
	for _, key := range []string{"welcome_faq_ids", "welcome_faqs", "_preset"} {
		delete(payload, key)
	}
	if len(payload) == 0 {
		return "", nil
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func rejectLegacyFAQCategoryMetadata(payload map[string]interface{}) error {
	for _, key := range []string{"category", "category_label"} {
		if _, exists := payload[key]; exists {
			return errors.New("FAQ category metadata is no longer supported")
		}
	}
	return nil
}

func selectedAutoReplyFAQMetadata(item *faq.FAQ) map[string]any {
	faqID := strconv.FormatUint(uint64(item.ID), 10)
	pageID := strings.TrimSpace(item.PageID)
	faqURL := "/support/faqs?page=" + url.QueryEscape(pageID) + "&faq=" + url.QueryEscape(faqID)
	return map[string]any{
		"faq_id":              faqID,
		"page_id":             pageID,
		"page_title":          pageID,
		"locale":              item.Locale,
		"question":            item.Question,
		"answer_excerpt":      item.Answer,
		"url":                 faqURL,
		"answer_image_url":    item.AnswerImageURL,
		"answer_image_alt":    item.AnswerImageAlt,
		"answer_image_width":  item.AnswerImageWidth,
		"answer_image_height": item.AnswerImageHeight,
	}
}
