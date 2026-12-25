package repository

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"gorm.io/gorm"

	"commerce-platform/internal/domain/order"
	"commerce-platform/internal/domain/refundcancellation"
	"commerce-platform/internal/pkg/storage"
)

// Snapshot bytes and their hash remain immutable. Only the new draft namespace
// joins the asset lock protocol; legacy snapshot formats remain unchanged.
func lockBusinessDraftMediaBeforeCapturingImmutableOrderPolicyDisclosure(tx *gorm.DB, disclosure *order.PolicyDisclosure) error {
	if disclosure == nil {
		return gorm.ErrInvalidData
	}
	var policy refundcancellation.Policy
	if err := json.Unmarshal([]byte(disclosure.PolicyJSON), &policy); err != nil {
		if strings.Contains(disclosure.PolicyJSON, storage.BusinessDraftMediaObjectPrefix) {
			return fmt.Errorf("decode order policy snapshot media: %w", err)
		}
		return nil
	}
	policyMedia, err := collectRefundCancellationPolicyMediaReferences(&policy)
	if err != nil {
		return err
	}
	var references []string
	var bindings []publicBusinessMediaReferenceBinding
	for _, placement := range policyMedia.references {
		reference := *placement.URL
		parsed, err := url.Parse(reference)
		if err != nil {
			if strings.Contains(reference, storage.BusinessDraftMediaObjectPrefix) {
				return err
			}
			continue
		}
		// Detection also covers configured base-URL subpaths. It grants no object
		// authority: the exact registration below must still resolve and be active.
		if strings.Contains("/"+strings.TrimPrefix(parsed.Path, "/"), "/"+storage.BusinessDraftMediaObjectPrefix+"/") {
			references = append(references, reference)
			bindings = append(bindings, publicBusinessMediaReferenceBinding{URL: &reference, ExpectedMediaType: placement.ExpectedMediaType})
		}
	}
	if len(references) == 0 {
		return nil
	}
	resolved, err := lockAndResolvePublicBusinessMediaReferenceIdentities(tx, nil, references, nil)
	if err != nil {
		return err
	}
	for _, binding := range bindings {
		if resolved.identities[*binding.URL].AssetID == 0 {
			return fmt.Errorf("%w: draft policy snapshot media is unavailable", ErrProductMediaReferenceInvalid)
		}
		if err := resolved.validateAndCanonicalizePublicBusinessMediaReferenceBinding(binding); err != nil {
			return err
		}
	}
	return nil
}
