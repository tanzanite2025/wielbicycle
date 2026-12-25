package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	refundcancellation "commerce-platform/internal/domain/refundcancellation"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/translation"
)

var (
	ErrInvalidRefundPolicyTranslation     = errors.New("invalid refund and cancellation policy translation")
	ErrRefundPolicyTranslationUnavailable = errors.New("refund and cancellation policy translation provider is not configured")
)

type RefundCancellationPolicyTranslationRequest struct {
	SourceLocale string                    `json:"source_locale"`
	TargetLocale string                    `json:"target_locale"`
	Policy       refundcancellation.Policy `json:"policy"`
}

type RefundCancellationPolicyTranslationPreview struct {
	Policy refundcancellation.Policy      `json:"policy"`
	Target RefundCancellationPolicyResult `json:"target"`
}

// PreviewStorefrontPolicyTranslation generates one editable draft and reads
// the existing target version for review. Only the normal policy save writes settings.
func (s *EditableStorefrontPolicyService) PreviewStorefrontPolicyTranslation(ctx context.Context, provider translation.BatchTextTranslationProvider, request RefundCancellationPolicyTranslationRequest) (RefundCancellationPolicyTranslationPreview, error) {
	result := RefundCancellationPolicyTranslationPreview{}
	if request.SourceLocale != "zh_cn" || request.TargetLocale == "zh_cn" || !locales.IsSupportedCode(request.TargetLocale) {
		return result, ErrInvalidRefundPolicyTranslation
	}
	policy, err := refundcancellation.Normalize(request.Policy)
	if err != nil {
		return result, fmt.Errorf("%w: %v", ErrInvalidRefundPolicyTranslation, err)
	}
	if len(policy.Sections) == 0 {
		return result, fmt.Errorf("%w: the policy must contain at least one section", ErrInvalidRefundPolicyTranslation)
	}
	if provider == nil || s == nil || s.settings == nil {
		return result, ErrRefundPolicyTranslationUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	target, err := s.GetAdmin(request.TargetLocale)
	if err != nil {
		return result, err
	}

	var batch policyRichTextTranslationBatch
	batch.addPlainField(&policy.ContactLabel)
	for index := range policy.Sections {
		section := &policy.Sections[index]
		batch.addPlainField(&section.Title)
		if err := batch.addRichTextField(&section.Body); err != nil {
			return result, fmt.Errorf("%w: %v", ErrInvalidRefundPolicyTranslation, err)
		}
		for bulletIndex := range section.Bullets {
			batch.addPlainField(&section.Bullets[bulletIndex])
		}
		if section.Image != nil {
			batch.addPlainField(&section.Image.Caption)
			batch.addPlainField(&section.Image.Alt)
		}
	}

	if err := batch.validateProviderLimits(); err != nil {
		return result, fmt.Errorf("%w: %v", ErrInvalidRefundPolicyTranslation, err)
	}
	if err := batch.translateToLocale(ctx, provider, request.SourceLocale, request.TargetLocale); err != nil {
		return result, err
	}
	policy.Title = ""
	policy.UpdatedAt = ""
	return RefundCancellationPolicyTranslationPreview{Policy: policy, Target: target}, nil
}

func (s *RefundCancellationPolicyService) PreviewRefundCancellationPolicyTranslation(ctx context.Context, provider translation.BatchTextTranslationProvider, request RefundCancellationPolicyTranslationRequest) (RefundCancellationPolicyTranslationPreview, error) {
	return s.PreviewStorefrontPolicyTranslation(ctx, provider, request)
}
