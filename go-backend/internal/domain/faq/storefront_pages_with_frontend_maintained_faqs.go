package faq

type FrontendMaintainedFAQPage struct {
	RoutePath     string            `json:"route_path"`
	Title         map[string]string `json:"title"`
	ContentSource string            `json:"content_source"`
}

var frontendMaintainedFAQPages = [...]FrontendMaintainedFAQPage{
	{
		RoutePath:     FrontendAccidentalDamageFAQRoutePath,
		Title:         map[string]string{"zh-CN": "意外损坏", "en-US": "Accidental damage"},
		ContentSource: "nuxt-i18n/app/i18n/page-messages/warrantyAccidentalDamage/",
	},
	{
		RoutePath:     "/policies/privacy",
		Title:         map[string]string{"zh-CN": "隐私政策", "en-US": "Privacy policy"},
		ContentSource: "nuxt-i18n/app/i18n/page-messages/privacy/",
	},
	{
		RoutePath:     "/tools/tire-rim-width-compatibility-engine",
		Title:         map[string]string{"zh-CN": "轮胎与轮圈宽度兼容性工具", "en-US": "Tire and rim width compatibility tool"},
		ContentSource: "nuxt-i18n/app/data/tireguides/tireRimWidthCompatibilityFaqContentByLocale.ts",
	},
}

func FrontendMaintainedFAQPages() []FrontendMaintainedFAQPage {
	pages := make([]FrontendMaintainedFAQPage, 0, len(frontendMaintainedFAQPages))
	for _, page := range frontendMaintainedFAQPages {
		title := make(map[string]string, len(page.Title))
		for locale, translatedTitle := range page.Title {
			title[locale] = translatedTitle
		}
		pages = append(pages, FrontendMaintainedFAQPage{
			RoutePath:     page.RoutePath,
			Title:         title,
			ContentSource: page.ContentSource,
		})
	}
	return pages
}

func FrontendMaintainedFAQRoutePaths() []string {
	pages := FrontendMaintainedFAQPages()
	paths := make([]string, 0, len(pages))
	for _, page := range pages {
		paths = append(paths, page.RoutePath)
	}
	return paths
}

func IsFrontendMaintainedFAQRoute(routePath string) bool {
	for _, page := range frontendMaintainedFAQPages {
		if page.RoutePath == routePath {
			return true
		}
	}
	return false
}
