package service

import (
	"errors"
	"fmt"
	"strings"

	"commerce-platform/internal/domain/ticket"
)

var (
	ErrInvalidAutoReplyRule       = errors.New("invalid automatic-reply rule")
	ErrAutoReplyRuleNotFound      = errors.New("automatic-reply rule not found")
	ErrAutoReplyRuleManaged       = errors.New("localized welcome rules are managed by the storefront configuration")
	ErrAutoReplyRuleIdentityFixed = errors.New("automatic-reply rule type and language cannot be changed after creation")
)

type AutoReplyRuleInput struct {
	Type            string `json:"type"`
	TriggerKeyword  string `json:"trigger_keyword"`
	ReplyMessage    string `json:"reply_message"`
	AgentID         string `json:"agent_id"`
	GroupID         *uint  `json:"group_id"`
	Locale          string `json:"locale"`
	MessageType     string `json:"message_type"`
	Metadata        string `json:"metadata"`
	IsActive        bool   `json:"is_active"`
	Priority        int    `json:"priority"`
	MatchType       string `json:"match_type"`
	CooldownSeconds int    `json:"cooldown_seconds"`
	SelectedFAQIDs  []uint `json:"selected_faq_ids"`
}

func (s *TicketService) ListAutoReplyRules() ([]ticket.AutoReplyRule, error) {
	return s.ticketRepo.ListAutoReplyRules()
}

func (s *TicketService) GetAutoReplyRule(id uint) (*ticket.AutoReplyRule, error) {
	rule, err := s.ticketRepo.FindAutoReplyRuleByID(id)
	if err != nil {
		if IsRecordNotFound(err) {
			return nil, ErrAutoReplyRuleNotFound
		}
		return nil, err
	}
	return rule, nil
}

func (s *TicketService) CreateAutoReplyRule(input AutoReplyRuleInput) (*ticket.AutoReplyRule, error) {
	if strings.EqualFold(strings.TrimSpace(input.Type), "welcome") {
		return nil, ErrAutoReplyRuleManaged
	}
	if err := s.validateAutoReplyAgentID(input.AgentID); err != nil {
		return nil, err
	}
	if err := s.validateAutoReplyGroupID(input.GroupID); err != nil {
		return nil, err
	}
	rule, err := normalizeAutoReplyRuleInput(input, nil)
	if err != nil {
		return nil, err
	}
	if err := s.validateSelectedWebsiteFAQsBeforeSavingAutoReply(*rule); err != nil {
		return nil, err
	}
	if err := s.ticketRepo.CreateAutoReplyRule(rule); err != nil {
		return nil, mapAutoReplyMediaRepositoryWriteError(err)
	}
	return rule, nil
}

func (s *TicketService) UpdateAutoReplyRule(id uint, input AutoReplyRuleInput) (*ticket.AutoReplyRule, error) {
	rule, err := s.GetAutoReplyRule(id)
	if err != nil {
		return nil, err
	}
	if rule.Type != "welcome" && rule.Type != "keyword" {
		return nil, ErrAutoReplyRuleManaged
	}
	if strings.ToLower(strings.TrimSpace(input.Type)) != rule.Type {
		return nil, ErrAutoReplyRuleIdentityFixed
	}
	locale, err := requireAutoReplyLocale(input.Locale)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAutoReplyRule, err)
	}
	if locale != rule.Locale {
		return nil, ErrAutoReplyRuleIdentityFixed
	}
	if err := s.validateAutoReplyAgentID(input.AgentID); err != nil {
		return nil, err
	}
	if err := s.validateAutoReplyGroupID(input.GroupID); err != nil {
		return nil, err
	}
	if _, err := normalizeAutoReplyRuleInput(input, rule); err != nil {
		return nil, err
	}
	if err := s.validateSelectedWebsiteFAQsBeforeSavingAutoReply(*rule); err != nil {
		return nil, err
	}
	if err := s.ticketRepo.UpdateAutoReplyRule(rule); err != nil {
		return nil, mapAutoReplyMediaRepositoryWriteError(err)
	}
	return rule, nil
}

func (s *TicketService) DeleteAutoReplyRule(id uint) error {
	rule, err := s.GetAutoReplyRule(id)
	if err != nil {
		return err
	}
	if rule.Type != "keyword" {
		return ErrAutoReplyRuleManaged
	}
	return s.ticketRepo.DeleteAutoReplyRule(id)
}

func (s *TicketService) validateAutoReplyGroupID(groupID *uint) error {
	if groupID == nil || *groupID == 0 {
		return nil
	}
	if s.userRepo == nil {
		return fmt.Errorf("%w: customer-service user repository is unavailable", ErrInvalidAutoReplyRule)
	}
	group, err := s.userRepo.FindCustomerServiceAgentGroupByID(*groupID)
	if err != nil || group == nil || strings.TrimSpace(group.Status) != "active" {
		return fmt.Errorf("%w: group_id is invalid", ErrInvalidAutoReplyRule)
	}
	return nil
}
