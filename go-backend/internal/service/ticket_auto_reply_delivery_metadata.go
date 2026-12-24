package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"

	"commerce-platform/internal/domain/ticket"
)

func buildAutoReplyMetadata(rule ticket.AutoReplyRule, locale, trigger, dedupeKey string) string {
	payload := map[string]json.RawMessage{}
	if strings.TrimSpace(rule.Metadata) != "" {
		_ = json.Unmarshal([]byte(rule.Metadata), &payload)
	}
	if payload == nil {
		payload = map[string]json.RawMessage{}
	}
	if trigger == "welcome" {
		faqIDs := rule.SelectedFAQIDs
		if len(faqIDs) == 0 {
			faqIDs, _ = selectedAutoReplyFAQIDsFromMetadata(rule)
		}
		if len(faqIDs) > 0 {
			delete(payload, "welcome_faqs")
			delete(payload, "_preset")
			stringIDs := make([]string, 0, len(faqIDs))
			for _, faqID := range faqIDs {
				stringIDs = append(stringIDs, strconv.FormatUint(uint64(faqID), 10))
			}
			payload["welcome_faq_ids"], _ = json.Marshal(stringIDs)
		}
	}
	for key, value := range map[string]any{"_source": "auto_reply", "_rule_id": rule.ID, "_dedupe_key": dedupeKey, "_trigger": trigger, "_locale": locale} {
		payload[key], _ = json.Marshal(value)
	}
	result, _ := json.Marshal(payload)
	return string(result)
}

func autoReplyDedupeKey(rule ticket.AutoReplyRule) string {
	if rule.ID > 0 {
		return "autoreply:rule:" + strconv.FormatUint(uint64(rule.ID), 10)
	}
	parts := []string{
		strings.ToLower(strings.TrimSpace(rule.Type)),
		resolveAutoReplyLocale(rule.Locale),
		strings.TrimSpace(rule.AgentID),
		strings.ToLower(strings.TrimSpace(rule.TriggerKeyword)),
		strings.TrimSpace(rule.ReplyMessage),
	}
	digest := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return "autoreply:rule:fallback:" + hex.EncodeToString(digest[:])
}
