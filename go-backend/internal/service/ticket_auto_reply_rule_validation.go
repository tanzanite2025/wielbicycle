package service

import (
	"commerce-platform/internal/domain/ticket"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func normalizeAutoReplyRuleInput(input AutoReplyRuleInput, existing *ticket.AutoReplyRule) (*ticket.AutoReplyRule, error) {
	rule := existing
	if rule == nil {
		rule = &ticket.AutoReplyRule{}
	}

	rule.Type = strings.ToLower(strings.TrimSpace(input.Type))
	rule.TriggerKeyword = strings.TrimSpace(input.TriggerKeyword)
	rule.ReplyMessage = strings.TrimSpace(input.ReplyMessage)
	rule.AgentID = strings.TrimSpace(input.AgentID)
	rule.GroupID = normalizeAutoReplyGroupID(input.GroupID)
	locale, err := requireAutoReplyLocale(input.Locale)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAutoReplyRule, err)
	}
	rule.Locale = locale
	messageType, err := parseAutoReplyMessageType(input.MessageType)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAutoReplyRule, err)
	}
	rule.MessageType = messageType
	rule.Metadata = strings.TrimSpace(input.Metadata)
	rule.SelectedFAQIDs = append([]uint(nil), input.SelectedFAQIDs...)
	if len(rule.SelectedFAQIDs) == 0 {
		legacyFAQIDs, legacyErr := selectedAutoReplyFAQIDsFromMetadata(*rule)
		if legacyErr != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidAutoReplyRule, legacyErr)
		}
		rule.SelectedFAQIDs = legacyFAQIDs
	}
	rule.IsActive = input.IsActive
	rule.Priority = input.Priority
	rule.MatchType = strings.ToLower(strings.TrimSpace(input.MatchType))
	rule.CooldownSeconds = input.CooldownSeconds

	if rule.Type != "welcome" && rule.Type != "keyword" {
		return nil, fmt.Errorf("%w: type must be welcome or keyword", ErrInvalidAutoReplyRule)
	}
	if rule.Type == "keyword" && rule.TriggerKeyword == "" {
		return nil, fmt.Errorf("%w: keyword rules require trigger_keyword", ErrInvalidAutoReplyRule)
	}
	if rule.Type == "welcome" {
		rule.TriggerKeyword = ""
		rule.AgentID = ""
		rule.GroupID = nil
	}
	if rule.ReplyMessage == "" && rule.MessageType != "faq" {
		return nil, fmt.Errorf("%w: reply_message is required", ErrInvalidAutoReplyRule)
	}
	if rule.MessageType == "faq" && rule.Type != "keyword" {
		return nil, fmt.Errorf("%w: FAQ-card replies are only supported by keyword rules", ErrInvalidAutoReplyRule)
	}
	if rule.MatchType == "" {
		rule.MatchType = "exact"
	}
	if rule.MatchType != "exact" && rule.MatchType != "contains" {
		return nil, fmt.Errorf("%w: match_type must be exact or contains", ErrInvalidAutoReplyRule)
	}
	if rule.Priority < 0 || rule.CooldownSeconds < 0 {
		return nil, fmt.Errorf("%w: priority and cooldown_seconds cannot be negative", ErrInvalidAutoReplyRule)
	}
	if err := validateAutoReplyMetadata(rule.Type, rule.MessageType, rule.Metadata); err != nil {
		return nil, err
	}
	if rule.Type == "welcome" {
		metadata, err := metadataWithoutSelectedWelcomeFAQs(rule.Metadata)
		if err != nil {
			return nil, fmt.Errorf("%w: metadata must be a JSON object", ErrInvalidAutoReplyRule)
		}
		rule.Metadata = metadata
	}
	if rule.MessageType == "faq" {
		rule.Metadata = ""
	}
	return rule, nil
}

func normalizeAutoReplyMessageType(value string) string {
	messageType, err := parseAutoReplyMessageType(value)
	if err != nil {
		return "text"
	}
	return messageType
}

func parseAutoReplyMessageType(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "", "text":
		return "text", nil
	case "link", "product", "order", "faq":
		return value, nil
	default:
		return "", errors.New("message_type is unsupported")
	}
}

func validateAutoReplyMetadata(ruleType, messageType, raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		if messageType == "link" || messageType == "product" || messageType == "order" {
			return fmt.Errorf("%w: %s replies require metadata", ErrInvalidAutoReplyRule, messageType)
		}
		return nil
	}

	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return fmt.Errorf("%w: metadata must be a JSON object", ErrInvalidAutoReplyRule)
	}
	if _, exists := payload["welcome_faqs"]; exists {
		if ruleType != "welcome" {
			return fmt.Errorf("%w: welcome_faqs are only supported on welcome rules", ErrInvalidAutoReplyRule)
		}
	}
	if ids, exists := payload["welcome_faq_ids"]; exists {
		if _, ok := ids.([]interface{}); !ok || ruleType != "welcome" || payload["faq_id"] != nil {
			return fmt.Errorf("%w: welcome_faq_ids must be a list on a welcome rule without a single FAQ card", ErrInvalidAutoReplyRule)
		}
	}
	if messageType == "faq" {
		if err := rejectLegacyFAQCategoryMetadata(payload); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidAutoReplyRule, err)
		}
	}
	switch messageType {
	case "link":
		if err := validateStructuredURL(payload, "url", true, true); err != nil {
			return fmt.Errorf("%w: link url is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
		if err := validateStructuredURL(payload, "thumbnail", true, false); err != nil {
			return fmt.Errorf("%w: link thumbnail is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
	case "product":
		if err := validateStructuredURL(payload, "url", true, false); err != nil {
			return fmt.Errorf("%w: product url is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
		if err := validateStructuredURL(payload, "thumbnail", true, false); err != nil {
			return fmt.Errorf("%w: product thumbnail is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
	case "order":
		if err := validateStructuredURL(payload, "url", true, false); err != nil {
			return fmt.Errorf("%w: order url is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
	case "faq":
		if err := validateStructuredID(payload, "faq_id"); err != nil {
			return fmt.Errorf("%w: faq_id is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
		if err := validateStructuredString(payload, "question", true); err != nil {
			return fmt.Errorf("%w: faq question is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
		if err := validateStructuredURL(payload, "url", true, true); err != nil {
			return fmt.Errorf("%w: faq url is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
		if err := validateStructuredURL(payload, "answer_image_url", true, false); err != nil {
			return fmt.Errorf("%w: faq answer_image_url is invalid: %v", ErrInvalidAutoReplyRule, err)
		}
	}
	return nil
}

func validateStructuredID(payload map[string]interface{}, key string) error {
	value, exists := payload[key]
	if !exists {
		return errors.New("id is required")
	}
	switch typed := value.(type) {
	case string:
		if strings.TrimSpace(typed) == "" {
			return errors.New("id is required")
		}
	case float64:
		if typed <= 0 {
			return errors.New("id must be positive")
		}
	default:
		return errors.New("id must be a string or number")
	}
	return nil
}

func validateStructuredString(payload map[string]interface{}, key string, required bool) error {
	value, exists := payload[key]
	if !exists {
		if required {
			return errors.New("value is required")
		}
		return nil
	}
	raw, ok := value.(string)
	if !ok {
		return errors.New("value must be a string")
	}
	if strings.TrimSpace(raw) == "" && required {
		return errors.New("value is required")
	}
	return nil
}

func validateStructuredURL(payload map[string]interface{}, key string, allowRelative, required bool) error {
	value, exists := payload[key]
	if !exists {
		if required {
			return errors.New("url is required")
		}
		return nil
	}
	raw, ok := value.(string)
	if !ok {
		return errors.New("url must be a string")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" && !required {
		return nil
	}
	return validateAutoReplyURL(raw, allowRelative)
}

func validateAutoReplyURL(value string, allowRelative bool) error {
	value = strings.TrimSpace(value)
	if value == "" || strings.IndexFunc(value, func(r rune) bool { return r < 0x20 }) >= 0 {
		return errors.New("url is empty or contains control characters")
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return err
	}
	if allowRelative && strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return nil
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("only http and https urls are allowed")
	}
	if parsed.Host == "" {
		return errors.New("url host is required")
	}
	return nil
}

func normalizeAutoReplyGroupID(groupID *uint) *uint {
	if groupID == nil || *groupID == 0 {
		return nil
	}
	value := *groupID
	return &value
}
