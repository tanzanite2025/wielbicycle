package repository

import (
	"commerce-platform/internal/domain/ticket"

	"gorm.io/gorm"
)

func (r *TicketRepository) loadSelectedAutoReplyFAQIDs(db *gorm.DB, rules []ticket.AutoReplyRule) error {
	if len(rules) == 0 {
		return nil
	}

	ruleIDs := make([]uint, 0, len(rules))
	for _, rule := range rules {
		ruleIDs = append(ruleIDs, rule.ID)
	}

	var references []ticket.AutoReplyFAQReference
	if err := db.Where("auto_reply_rule_id IN ?", ruleIDs).
		Order("position ASC, faq_id ASC").
		Find(&references).Error; err != nil {
		return err
	}

	faqIDsByRuleID := make(map[uint][]uint, len(rules))
	for _, reference := range references {
		faqIDsByRuleID[reference.AutoReplyRuleID] = append(faqIDsByRuleID[reference.AutoReplyRuleID], reference.FAQID)
	}
	for index := range rules {
		rules[index].SelectedFAQIDs = faqIDsByRuleID[rules[index].ID]
		if rules[index].SelectedFAQIDs == nil {
			rules[index].SelectedFAQIDs = []uint{}
		}
	}
	return nil
}

func (r *TicketRepository) replaceSelectedAutoReplyFAQs(tx *gorm.DB, rule *ticket.AutoReplyRule) error {
	if err := tx.Where("auto_reply_rule_id = ?", rule.ID).
		Delete(&ticket.AutoReplyFAQReference{}).Error; err != nil {
		return err
	}

	references := make([]ticket.AutoReplyFAQReference, 0, len(rule.SelectedFAQIDs))
	for position, faqID := range rule.SelectedFAQIDs {
		references = append(references, ticket.AutoReplyFAQReference{
			AutoReplyRuleID: rule.ID,
			FAQID:           faqID,
			Position:        position,
		})
	}
	if len(references) == 0 {
		rule.FAQReferences = nil
		rule.SelectedFAQIDs = []uint{}
		return nil
	}
	if err := tx.Create(&references).Error; err != nil {
		return err
	}
	rule.FAQReferences = references
	return nil
}
