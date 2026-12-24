package translation

// TranslationMode controls whether a translation job may create results for
// target fields that already contain a translation.
type TranslationMode string

const (
	TranslationModeMissingOnly     TranslationMode = "missing_only"
	TranslationModeReplaceExisting TranslationMode = "replace_existing"
)

// IsSupportedTranslationMode reports whether the mode is part of the stable
// task contract.
func IsSupportedTranslationMode(mode TranslationMode) bool {
	switch mode {
	case TranslationModeMissingOnly, TranslationModeReplaceExisting:
		return true
	default:
		return false
	}
}
