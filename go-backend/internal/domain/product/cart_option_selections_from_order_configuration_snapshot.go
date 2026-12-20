package product

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

const OptionConfigurationSchemaVersion = 1

// CartOptionSelection contains only the keys the buyer chose. Checkout resolves
// their labels, prices and policies from the catalog.
type CartOptionSelection struct {
	GroupSlug string   `json:"group_slug"`
	ValueKeys []string `json:"value_keys"`
}

type CartOptionConfiguration struct {
	SchemaVersion int                   `json:"schema_version"`
	Selections    []CartOptionSelection `json:"selections"`
}

// Callers supply selections in catalog-independent canonical order (group slug,
// then value key). Order snapshots already preserve that order in their arrays.
func EncodeCartOptionSelections(selections []CartOptionSelection) ([]byte, string, error) {
	if selections == nil {
		selections = []CartOptionSelection{}
	}
	data, err := json.Marshal(CartOptionConfiguration{SchemaVersion: OptionConfigurationSchemaVersion, Selections: selections})
	if err != nil {
		return nil, "", err
	}
	digest := sha256.Sum256(data)
	return data, hex.EncodeToString(digest[:]), nil
}

func RestoreCartOptionSelectionsFromOrderConfiguration(snapshot []byte) ([]byte, string, error) {
	if len(snapshot) == 0 {
		return EncodeCartOptionSelections(nil)
	}
	var recorded struct {
		SchemaVersion int `json:"schema_version"`
		Selections    []struct {
			GroupSlug string `json:"group_slug"`
			Values    []struct {
				ValueKey string `json:"value_key"`
			} `json:"values"`
			// Historical orders may only contain the original cart selection.
			ValueKeys []string `json:"value_keys"`
		} `json:"selections"`
	}
	if err := json.Unmarshal(snapshot, &recorded); err != nil {
		return nil, "", fmt.Errorf("read order option selections: %w", err)
	}
	if recorded.SchemaVersion != 0 && recorded.SchemaVersion != OptionConfigurationSchemaVersion {
		return nil, "", fmt.Errorf("unsupported order configuration schema version %d", recorded.SchemaVersion)
	}
	if recorded.Selections == nil && !bytes.Equal(bytes.TrimSpace(snapshot), []byte("{}")) {
		// Some pre-versioned orders recorded the variant's option map verbatim.
		// Preserve its original cart identity when it has no structured selections.
		if recorded.SchemaVersion == 0 {
			digest := sha256.Sum256(snapshot)
			return append([]byte(nil), snapshot...), hex.EncodeToString(digest[:]), nil
		}
		return nil, "", errors.New("order configuration has no recorded selections")
	}
	selections := make([]CartOptionSelection, 0, len(recorded.Selections))
	for _, group := range recorded.Selections {
		keys := group.ValueKeys
		if group.Values != nil {
			keys = make([]string, 0, len(group.Values))
			for _, value := range group.Values {
				keys = append(keys, value.ValueKey)
			}
		}
		if group.GroupSlug == "" || len(keys) == 0 {
			return nil, "", errors.New("order configuration contains an incomplete option group")
		}
		for _, key := range keys {
			if key == "" {
				return nil, "", fmt.Errorf("order configuration group %q contains an empty option key", group.GroupSlug)
			}
		}
		selections = append(selections, CartOptionSelection{GroupSlug: group.GroupSlug, ValueKeys: keys})
	}
	return EncodeCartOptionSelections(selections)
}
