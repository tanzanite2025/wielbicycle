package service

import (
	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/shipping"
	"errors"
	"fmt"
	"strings"
)

func (s *ShippingService) ListTemplates() ([]shipping.ShippingTemplate, error) {
	templates, err := s.shippingRepo.FindAllTemplates()
	if err != nil {
		return nil, err
	}
	return templates, nil
}

func (s *ShippingService) GetTemplate(id uint) (*shipping.ShippingTemplate, error) {
	template, err := s.shippingRepo.FindTemplateByID(id)
	if err != nil {
		return nil, err
	}
	return template, nil
}

func (s *ShippingService) CreateTemplate(template *shipping.ShippingTemplate) error {
	if template == nil {
		return errors.New("shipping template is required")
	}
	template.NormalizeSystemFreeShippingTemplateIdentity()
	if template.IsSystemFreeShippingTemplate() && !template.FreeShipping {
		return errors.New("system free-shipping template must keep free shipping enabled")
	}
	template.ApplySystemFreeShippingTemplatePricingDefaults()
	prepareCustomerShippingBillingDefaults(template)
	template.FreeShippingCountries = shipping.NormalizeShippingCountryCodes(template.FreeShippingCountries)
	template.CountryCodes = shipping.NormalizeShippingCountryCodes(template.CountryCodes)
	if err := shipping.ValidateShippingCountryCodes(template.FreeShippingCountries); err != nil {
		return err
	}
	if err := shipping.ValidateShippingCountryCodes(template.CountryCodes); err != nil {
		return err
	}
	if !template.IsSystemFreeShippingTemplate() && len(template.ShippingCountryCodes()) == 0 {
		return errors.New("customer shipping billing template requires at least one country")
	}
	if template.IsSystemFreeShippingTemplate() {
		template.IsSystemManaged = true
		if !template.FreeShipping {
			return errors.New("system free-shipping template must keep free shipping enabled")
		}
		if len(template.ShippingCountryCodes()) == 0 {
			return errors.New("system free-shipping template requires at least one country")
		}
	}
	if err := s.prepareShippingTemplateCurrencies(template); err != nil {
		return err
	}
	if err := validateShippingTemplateAndIncludedWeightRules(template); err != nil {
		return err
	}
	return s.shippingRepo.CreateTemplateWithRules(template, template.Rules)
}

func (s *ShippingService) UpdateTemplate(template *shipping.ShippingTemplate) error {
	if template == nil {
		return errors.New("shipping template is required")
	}
	existing, err := s.GetTemplate(template.ID)
	if err != nil {
		return err
	}
	if currency.NormalizeCode(template.Currency) == "" {
		template.Currency = existing.Currency
	}
	if existing.IsSystemManaged {
		// IsSystemManaged is an ownership flag. Preserve it for future system
		// template kinds without making every such template behave like free
		// shipping.
		template.IsSystemManaged = true
		template.TemplateKind = existing.TemplateKind
	}
	if existing.IsSystemFreeShippingTemplate() {
		template.TemplateKind = existing.TemplateKind
		template.Type = shipping.ShippingTemplateTypeSystemFreeShipping
		template.IsSystemManaged = true
	}
	template.NormalizeSystemFreeShippingTemplateIdentity()
	if template.IsSystemFreeShippingTemplate() && !template.FreeShipping {
		return errors.New("system free-shipping template must keep free shipping enabled")
	}
	template.ApplySystemFreeShippingTemplatePricingDefaults()
	prepareCustomerShippingBillingDefaults(template)
	template.FreeShippingCountries = shipping.NormalizeShippingCountryCodes(template.FreeShippingCountries)
	template.CountryCodes = shipping.NormalizeShippingCountryCodes(template.CountryCodes)
	if err := shipping.ValidateShippingCountryCodes(template.FreeShippingCountries); err != nil {
		return err
	}
	if err := shipping.ValidateShippingCountryCodes(template.CountryCodes); err != nil {
		return err
	}
	if template.IsSystemFreeShippingTemplate() {
		template.IsSystemManaged = true
		if !template.FreeShipping {
			return errors.New("system free-shipping template must keep free shipping enabled")
		}
		if len(template.ShippingCountryCodes()) == 0 {
			return errors.New("system free-shipping template requires at least one country")
		}
	}
	if !template.IsSystemFreeShippingTemplate() && len(template.ShippingCountryCodes()) == 0 {
		return errors.New("customer shipping billing template requires at least one country")
	}
	if err := s.prepareShippingTemplateCurrencies(template); err != nil {
		return err
	}
	if err := validateShippingTemplateAndIncludedWeightRules(template); err != nil {
		return err
	}
	return s.shippingRepo.UpdateTemplateWithRules(template, template.Rules)
}

func validateShippingTemplateAndIncludedWeightRules(template *shipping.ShippingTemplate) error {
	if err := template.ValidateCustomerShippingBillingConfiguration(); err != nil {
		return err
	}
	if template.Type == "weight" {
		scale := shippingWeightBilling{firstWeightGrams: template.CustomerFirstWeightGrams, additionalWeightGrams: template.CustomerAdditionalWeightGrams}
		for _, rule := range template.Rules {
			if err := validateShippingWeightBilling(rule, scale); err != nil {
				return err
			}
		}
	}
	return nil
}

func prepareCustomerShippingBillingDefaults(template *shipping.ShippingTemplate) {
	if template == nil {
		return
	}
	if strings.TrimSpace(template.CustomerBillingMode) == "" {
		template.CustomerBillingMode = "actual_weight"
	}
	if template.CustomerVolumetricDivisor == 0 {
		template.CustomerVolumetricDivisor = 6000
	}
	if strings.TrimSpace(template.CustomerFuelSurchargePercentDecimal) == "" {
		template.CustomerFuelSurchargePercentDecimal = "0"
	}
	if strings.TrimSpace(template.CustomerRemotePostalCodes) == "" {
		template.CustomerRemotePostalCodes = "[]"
	}
}

func (s *ShippingService) DeleteTemplate(id uint) error {
	template, err := s.GetTemplate(id)
	if err != nil {
		return err
	}
	if template.IsSystemManaged || template.IsSystemFreeShippingTemplate() {
		return errors.New("system-managed shipping template cannot be deleted")
	}
	return s.shippingRepo.DeleteTemplate(id)
}

func (s *ShippingService) CreateTemplateRule(templateID uint, rule *shipping.ShippingRule) error {
	if err := s.prepareAndValidateCustomerShippingTemplateRuleForSave(templateID, rule); err != nil {
		return err
	}
	return s.shippingRepo.CreateRule(rule)
}

func (s *ShippingService) UpdateTemplateRule(templateID uint, rule *shipping.ShippingRule) error {
	if err := s.prepareAndValidateCustomerShippingTemplateRuleForSave(templateID, rule); err != nil {
		return err
	}
	return s.shippingRepo.UpdateRuleForTemplate(rule)
}

func (s *ShippingService) DeleteTemplateRule(templateID uint, ruleID uint) error {
	if err := s.ensureTemplateSupportsShippingRules(templateID); err != nil {
		return err
	}
	return s.shippingRepo.DeleteRuleForTemplate(templateID, ruleID)
}

func (s *ShippingService) ensureTemplateSupportsShippingRules(templateID uint) error {
	template, err := s.GetTemplate(templateID)
	if err != nil {
		return err
	}
	if template.IsSystemFreeShippingTemplate() {
		return errors.New("system free-shipping template does not support shipping rules")
	}
	return nil
}

func (s *ShippingService) prepareShippingTemplateCurrencies(template *shipping.ShippingTemplate) error {
	if template == nil {
		return errors.New("shipping template is required")
	}
	templateCurrency, err := s.normalizeShippingSourceCurrency(template.Currency)
	if err != nil {
		return err
	}
	template.Currency = templateCurrency
	for i := range template.Rules {
		ruleCurrency := currency.NormalizeCode(template.Rules[i].Currency)
		if ruleCurrency == "" {
			template.Rules[i].Currency = templateCurrency
			continue
		}
		ruleCurrency, err = s.normalizeShippingSourceCurrency(ruleCurrency)
		if err != nil {
			return err
		}
		if ruleCurrency != templateCurrency {
			return fmt.Errorf("shipping rule currency %s does not match template currency %s", ruleCurrency, templateCurrency)
		}
		template.Rules[i].Currency = ruleCurrency
	}
	return nil
}

func (s *ShippingService) prepareAndValidateCustomerShippingTemplateRuleForSave(templateID uint, rule *shipping.ShippingRule) error {
	if rule == nil {
		return errors.New("shipping rule is required")
	}
	template, err := s.GetTemplate(templateID)
	if err != nil {
		return err
	}
	if template.IsSystemFreeShippingTemplate() {
		return errors.New("system free-shipping template does not support shipping rules")
	}
	rule.TemplateID = templateID
	templateCurrency := currency.NormalizeCode(template.Currency)
	ruleCurrency := currency.NormalizeCode(rule.Currency)
	if ruleCurrency == "" {
		ruleCurrency = templateCurrency
	}
	normalized, err := s.normalizeShippingSourceCurrency(ruleCurrency)
	if err != nil {
		return err
	}
	if templateCurrency != "" && normalized != templateCurrency {
		return fmt.Errorf("shipping rule currency %s does not match template currency %s", normalized, templateCurrency)
	}
	rule.Currency = normalized
	if template.Type == "weight" {
		return validateShippingWeightBilling(*rule, shippingWeightBilling{
			firstWeightGrams: template.CustomerFirstWeightGrams, additionalWeightGrams: template.CustomerAdditionalWeightGrams,
		})
	}
	return nil
}

func (s *ShippingService) normalizeShippingSourceCurrency(value string) (string, error) {
	code := currency.NormalizeCode(value)
	if code == "" {
		code = currency.DefaultPrimaryCurrency
		if s != nil && s.currencyPolicy != nil {
			primaryCurrency, err := s.currencyPolicy.BackendEntryCurrency()
			if err != nil {
				return "", fmt.Errorf("resolve backend entry currency: %w", err)
			}
			code = currency.NormalizeCode(primaryCurrency)
		}
	}
	if !currency.IsCatalogCode(code) {
		return "", ErrShippingCurrencyInvalid
	}
	return code, nil
}
