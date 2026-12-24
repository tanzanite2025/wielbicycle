package service

import (
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/faq"
	"commerce-platform/internal/domain/ticket"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/repository"

	"gorm.io/gorm"
)

func (s *TicketService) GetWelcomeMessage(conversationID string, owner CustomerServiceOwner, agentID uint, locale string) (string, bool, *ticket.TicketMessage, error) {
	locale = resolveAutoReplyLocale(locale)
	if locale == "" {
		return "", false, nil, nil
	}
	rules, err := s.ticketRepo.GetActiveAutoReplyRules("welcome", locale, 0, nil)
	if err != nil {
		return "", false, nil, err
	}
	if len(rules) == 0 {
		return "", false, nil, nil
	}

	t, err := s.getOrCreateAccessibleCustomerServiceConversation(conversationID, owner, agentID)
	if err != nil {
		return "", false, nil, err
	}

	rule := selectAutoReplyRule(rules, locale, 0)
	if rule == nil {
		return "", false, nil, nil
	}

	if err := s.validateAutoReplyFAQReference(*rule); err != nil {
		return "", false, nil, err
	}

	return s.deliverAutoReply(t, *rule, locale, "welcome")
}

func (s *TicketService) MatchKeywordMessage(conversationID, message string, owner CustomerServiceOwner, agentID uint, locale string) (string, uint, *ticket.TicketMessage, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return "", 0, nil, nil
	}

	locale = resolveAutoReplyLocale(locale)
	if locale == "" {
		return "", 0, nil, nil
	}
	groupIDs, err := s.customerServiceAgentGroupIDs(agentID)
	if err != nil {
		return "", 0, nil, err
	}
	rules, err := s.ticketRepo.GetActiveAutoReplyRules("keyword", locale, agentID, groupIDs)
	if err != nil {
		return "", 0, nil, err
	}

	var matchedRule *ticket.AutoReplyRule
	for index := range rules {
		rule := &rules[index]
		keyword := strings.TrimSpace(rule.TriggerKeyword)
		if keyword == "" {
			continue
		}

		isMatch := false
		if strings.EqualFold(strings.TrimSpace(rule.MatchType), "contains") {
			isMatch = strings.Contains(strings.ToLower(message), strings.ToLower(keyword))
		} else {
			isMatch = strings.EqualFold(message, keyword)
		}

		if isMatch {
			if matchedRule == nil || autoReplyRulePriority(*rule, locale, agentID, groupIDs) > autoReplyRulePriority(*matchedRule, locale, agentID, groupIDs) {
				matchedRule = rule
			}
		}
	}

	if matchedRule == nil {
		return "", 0, nil, nil
	}

	if err := s.validateAutoReplyFAQReference(*matchedRule); err != nil {
		return "", 0, nil, err
	}

	t, err := s.getOrCreateAccessibleCustomerServiceConversation(conversationID, owner, agentID)
	if err != nil {
		return "", 0, nil, err
	}

	reply, _, msg, err := s.deliverAutoReply(t, *matchedRule, locale, "keyword")
	if err != nil {
		return "", 0, nil, err
	}
	return reply, matchedRule.ID, msg, nil
}

func (s *TicketService) deliverAutoReply(t *ticket.Ticket, rule ticket.AutoReplyRule, locale, trigger string) (string, bool, *ticket.TicketMessage, error) {
	if t == nil {
		return "", false, nil, errors.New("customer-service conversation is required")
	}
	if s.customerServiceRealtimeOutbox == nil {
		return "", false, nil, errors.New("customer-service realtime outbox is unavailable")
	}
	// FAQ metadata is expanded for the delivered message. The locked snapshot
	// must stay byte-for-byte comparable with the normalized database rule.
	authoritativeRule := rule
	var selectedFAQ *faq.FAQ
	if strings.EqualFold(strings.TrimSpace(rule.MessageType), "faq") {
		var err error
		selectedFAQ, err = s.loadSelectedPublishedWebsiteFAQForAutoReply(rule)
		if err != nil {
			return "", false, nil, err
		}
		faqMetadata, err := json.Marshal(selectedAutoReplyFAQMetadata(selectedFAQ))
		if err != nil {
			return "", false, nil, err
		}
		rule.Metadata = string(faqMetadata)
	}

	cooldown := rule.CooldownSeconds
	if cooldown <= 0 {
		if rule.Type == "welcome" {
			cooldown = 24 * 60 * 60
		} else {
			cooldown = 30
		}
	}

	replyMessage := strings.TrimSpace(rule.ReplyMessage)
	if replyMessage == "" && selectedFAQ != nil {
		replyMessage = strings.TrimSpace(selectedFAQ.Question)
	}
	dedupeKey := autoReplyDedupeKey(rule)
	metadata := buildAutoReplyMetadata(rule, locale, trigger, dedupeKey)
	since := time.Now().UTC().Add(-time.Duration(cooldown) * time.Second)

	userID, err := s.autoReplyStaffUserID(t)
	if err != nil {
		return "", false, nil, err
	}

	msg := &ticket.TicketMessage{
		TicketID:    t.ID,
		UserID:      &userID,
		IsStaff:     true,
		Content:     replyMessage,
		MessageType: normalizeAutoReplyMessageType(rule.MessageType),
		Metadata:    metadata,
		IsRead:      false,
		IsInternal:  false,
	}
	created, err := s.ticketRepo.CreateAutoReplyMessageIfNotRecentWithTx(
		msg,
		dedupeKey,
		replyMessage,
		since,
		func(ticketRepo *repository.TicketRepository, tx *gorm.DB) error {
			if err := ticketRepo.TouchTicket(t.ID, time.Now().UTC()); err != nil {
				return err
			}
			return enqueueCustomerServiceMessageCreatedOutboxEvent(
				s.customerServiceRealtimeOutbox.WithTx(tx),
				t,
				msg,
				CustomerServiceRealtimeActor{Kind: "system"},
			)
		},
		&authoritativeRule,
	)
	if errors.Is(err, repository.ErrAutoReplyRuleChangedBeforeDelivery) {
		return "", false, nil, nil
	}
	if err != nil {
		return "", false, nil, mapAutoReplyMediaRepositoryWriteError(err)
	}
	if !created {
		return replyMessage, true, nil, nil
	}

	return replyMessage, false, msg, nil
}

func (s *TicketService) autoReplyStaffUserID(t *ticket.Ticket) (uint, error) {
	if t == nil {
		return 0, errors.New("customer-service conversation is required")
	}
	if s.userRepo == nil {
		return 0, errors.New("customer-service user repository is unavailable")
	}
	if t.AssignedTo > 0 {
		assignedID := strconv.FormatUint(uint64(t.AssignedTo), 10)
		if err := s.validateAutoReplyAgentID(assignedID); err == nil {
			return t.AssignedTo, nil
		}
	}

	// Older customer-service rows may have stored the staff user in
	// tickets.user_id. Only reuse it after checking the role; authenticated
	// public visitors can also occupy that column.
	if t.UserID > 0 {
		if candidate, err := s.userRepo.FindByID(t.UserID); err == nil &&
			candidate != nil &&
			strings.TrimSpace(candidate.Status) == "active" &&
			auth.IsCustomerServiceAgentRole(candidate.Role) {
			return candidate.ID, nil
		}
	}

	userID, err := s.customerServicePersistedUserID(nil, 0)
	if err != nil {
		return 0, fmt.Errorf("automatic reply has no valid staff user: %w", err)
	}
	return userID, nil
}

func selectAutoReplyRule(rules []ticket.AutoReplyRule, locale string, agentID uint, scopedGroupIDs ...[]uint) *ticket.AutoReplyRule {
	groupIDs := []uint{}
	if len(scopedGroupIDs) > 0 {
		groupIDs = scopedGroupIDs[0]
	}
	var selected *ticket.AutoReplyRule
	for index := range rules {
		candidate := &rules[index]
		if selected == nil || autoReplyRulePriority(*candidate, locale, agentID, groupIDs) > autoReplyRulePriority(*selected, locale, agentID, groupIDs) {
			selected = candidate
		}
	}
	return selected
}

func autoReplyRulePriority(rule ticket.AutoReplyRule, locale string, agentID uint, groupIDs []uint) int {
	score := rule.Priority
	if resolveAutoReplyLocale(rule.Locale) == locale {
		score += 300000
	}
	if agentID > 0 && rule.AgentID == strconv.FormatUint(uint64(agentID), 10) {
		score += 10000
	} else if rule.GroupID != nil && containsUint(groupIDs, *rule.GroupID) {
		score += 5000
	} else if strings.TrimSpace(rule.AgentID) == "" {
		score += 1000
	}
	score++
	return score
}

func (s *TicketService) customerServiceAgentGroupIDs(agentID uint) ([]uint, error) {
	if agentID == 0 {
		return []uint{}, nil
	}
	if s.userRepo == nil {
		return nil, fmt.Errorf("%w: customer-service user repository is unavailable", ErrInvalidAutoReplyRule)
	}
	ids, err := s.userRepo.FindCustomerServiceAgentProfileGroupIDsByUserID(agentID)
	if err != nil {
		if IsRecordNotFound(err) {
			return []uint{}, nil
		}
		return nil, err
	}
	return ids, nil
}

func containsUint(values []uint, target uint) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
