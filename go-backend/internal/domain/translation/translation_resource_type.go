package translation

// ResourceType identifies the content domain that owns a translation task.
// Content-specific readers and writers belong to the service layer. The
// translation domain only keeps the stable resource names used by tasks,
// auditing, and idempotency keys.
type ResourceType string

const (
	TranslationResourceTypeProduct                ResourceType = "product"
	TranslationResourceTypePost                   ResourceType = "post"
	TranslationResourceTypeFAQ                    ResourceType = "faq"
	TranslationResourceTypeProductCategory        ResourceType = "product_category"
	TranslationResourceTypePolicy                 ResourceType = "policy"
	TranslationResourceTypeCustomerServiceMessage ResourceType = "customer_service_message"
	TranslationResourceTypeNotificationTemplate   ResourceType = "notification_template"
	TranslationResourceTypeStorefrontMessageFile  ResourceType = "storefront_message_file"
)

// IsSupportedTranslationResourceType reports whether a resource type has a
// reserved translation contract. A true result does not mean that the
// resource adapter has already been implemented.
func IsSupportedTranslationResourceType(resourceType ResourceType) bool {
	switch resourceType {
	case TranslationResourceTypeProduct,
		TranslationResourceTypePost,
		TranslationResourceTypeFAQ,
		TranslationResourceTypeProductCategory,
		TranslationResourceTypePolicy,
		TranslationResourceTypeCustomerServiceMessage,
		TranslationResourceTypeNotificationTemplate,
		TranslationResourceTypeStorefrontMessageFile:
		return true
	default:
		return false
	}
}
