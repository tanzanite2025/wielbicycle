package service

import (
	"strings"
	"testing"

	"commerce-platform/internal/domain/ops"
)

func TestBuildOpsDomainPreviewGeneratesIPv4DNSAndGatewayDrafts(t *testing.T) {
	preview := BuildOpsDomainPreview(ops.DomainBinding{
		ID:          7,
		Domain:      "wielbicycle.com",
		Role:        ops.DomainRoleCanonical,
		Environment: ops.DomainEnvironmentProduction,
		Provider:    ops.DomainProviderCloudflare,
		Zone:        "wielbicycle.com",
		Target:      "192.0.2.10",
		ProxyMode:   ops.DomainProxyProxied,
		TLSMode:     ops.DomainTLSFullStrict,
	})

	if preview.DomainID != 7 || preview.Domain != "wielbicycle.com" {
		t.Fatalf("preview domain identity = (%d, %q), want (7, wielbicycle.com)", preview.DomainID, preview.Domain)
	}
	if preview.GeneratedAt.IsZero() {
		t.Fatal("preview generated_at is zero")
	}
	if len(preview.Warnings) != 0 {
		t.Fatalf("preview warnings = %#v, want none", preview.Warnings)
	}
	if preview.DNS.RecordType != "A" || preview.DNS.Content != "192.0.2.10" {
		t.Fatalf("preview DNS = (%q, %q), want A 192.0.2.10", preview.DNS.RecordType, preview.DNS.Content)
	}
	if !strings.Contains(preview.Caddy.Content, "reverse_proxy 192.0.2.10") {
		t.Fatalf("Caddy preview missing reverse proxy target: %s", preview.Caddy.Content)
	}
	if !strings.Contains(preview.Nginx.Content, "proxy_pass http://192.0.2.10;") {
		t.Fatalf("Nginx preview missing proxy target: %s", preview.Nginx.Content)
	}
}

func TestBuildOpsDomainPreviewGeneratesRedirectDrafts(t *testing.T) {
	preview := BuildOpsDomainPreview(ops.DomainBinding{
		Domain:         "www.wielbicycle.com",
		Role:           ops.DomainRoleRedirect,
		Environment:    ops.DomainEnvironmentProduction,
		Provider:       ops.DomainProviderCloudflare,
		Zone:           "wielbicycle.com",
		Target:         "192.0.2.10",
		ProxyMode:      ops.DomainProxyProxied,
		TLSMode:        ops.DomainTLSFullStrict,
		RedirectTarget: "https://wielbicycle.com",
	})

	if !preview.DNS.Redirect || preview.DNS.RedirectTarget != "https://wielbicycle.com" {
		t.Fatalf("preview redirect DNS metadata = (%v, %q), want true target", preview.DNS.Redirect, preview.DNS.RedirectTarget)
	}
	if !strings.Contains(preview.Caddy.Content, "redir @pageNavigation https://wielbicycle.com{uri} 301") ||
		!strings.Contains(preview.Caddy.Content, "redir https://wielbicycle.com{uri} 308") {
		t.Fatalf("Caddy preview missing method-aware redirect: %s", preview.Caddy.Content)
	}
	if !strings.Contains(preview.Caddy.Content, "http://www.wielbicycle.com {") ||
		!strings.Contains(preview.Caddy.Content, "redir @pageNavigation https://www.wielbicycle.com{uri} 301") {
		t.Fatalf("Caddy preview missing HTTP to HTTPS redirect: %s", preview.Caddy.Content)
	}
	if !strings.Contains(preview.Nginx.Content, "if ($request_method ~ ^(GET|HEAD)$) {") ||
		!strings.Contains(preview.Nginx.Content, "return 301 https://wielbicycle.com$request_uri;") ||
		!strings.Contains(preview.Nginx.Content, "return 308 https://wielbicycle.com$request_uri;") {
		t.Fatalf("Nginx preview missing method-aware redirect: %s", preview.Nginx.Content)
	}
}

func TestBuildOpsDomainPreviewWarnsWhenDNSTargetIsFullURL(t *testing.T) {
	preview := BuildOpsDomainPreview(ops.DomainBinding{
		Domain:      "admin.wielbicycle.com",
		Role:        ops.DomainRoleAdmin,
		Environment: ops.DomainEnvironmentProduction,
		Provider:    ops.DomainProviderCloudflare,
		Zone:        "wielbicycle.com",
		Target:      "https://theme-admin.example.com",
		ProxyMode:   ops.DomainProxyDNSOnly,
		TLSMode:     ops.DomainTLSFullStrict,
	})

	if preview.DNS.RecordType != "CNAME" {
		t.Fatalf("preview DNS record_type = %q, want CNAME", preview.DNS.RecordType)
	}
	if !hasWarning(preview.Warnings, "DNS 记录不能直接使用完整 URL") {
		t.Fatalf("preview warnings = %#v, want URL target warning", preview.Warnings)
	}
}

func TestBuildOpsDomainPreviewUsesPlaceholderForMissingUpstream(t *testing.T) {
	preview := BuildOpsDomainPreview(ops.DomainBinding{
		Domain:      "api.wielbicycle.com",
		Role:        ops.DomainRoleAlias,
		Environment: ops.DomainEnvironmentProduction,
		Provider:    ops.DomainProviderCloudflare,
		Zone:        "wielbicycle.com",
		ProxyMode:   ops.DomainProxyProxied,
		TLSMode:     ops.DomainTLSFullStrict,
	})

	if !hasWarning(preview.Warnings, "DNS 目标为空") {
		t.Fatalf("preview warnings = %#v, want empty DNS target warning", preview.Warnings)
	}
	if !hasWarning(preview.Warnings, "非跳转域未登记目标") {
		t.Fatalf("preview warnings = %#v, want empty upstream warning", preview.Warnings)
	}
	if !strings.Contains(preview.Caddy.Content, "reverse_proxy REPLACE_WITH_UPSTREAM") {
		t.Fatalf("Caddy preview missing placeholder upstream: %s", preview.Caddy.Content)
	}
}

func hasWarning(warnings []string, fragment string) bool {
	for _, warning := range warnings {
		if strings.Contains(warning, fragment) {
			return true
		}
	}
	return false
}

func TestDomainMigrationRedirectPreservesRequestURIOnlyForOriginTargets(t *testing.T) {
	for _, test := range []struct {
		target string
		want   string
	}{
		{"https://replacement.example", "https://replacement.example{uri}"},
		{"https://replacement.example/", "https://replacement.example{uri}"},
		{"https://replacement.example:8443", "https://replacement.example:8443{uri}"},
		{"https://replacement.example/landing", "https://replacement.example/landing"},
		{"https://replacement.example/%2F", "https://replacement.example/%2F"},
		{"https://replacement.example/?campaign=old", "https://replacement.example/?campaign=old"},
		{"https://replacement.example/?", "https://replacement.example/?"},
		{"https://replacement.example/#section", "https://replacement.example/#section"},
		{"https://replacement.example/#", "https://replacement.example/#"},
	} {
		t.Run(test.target, func(t *testing.T) {
			preview := BuildOpsDomainPreview(ops.DomainBinding{Domain: "old.example", Role: ops.DomainRoleRedirect, RedirectTarget: test.target})
			if !strings.Contains(preview.Caddy.Content, "redir @pageNavigation "+test.want+" 301") ||
				!strings.Contains(preview.Caddy.Content, "redir "+test.want+" 308") {
				t.Fatalf("Caddy preview has unexpected method-aware migration destination: %s", preview.Caddy.Content)
			}
			target := strings.ReplaceAll(test.want, "{uri}", "$request_uri")
			if !strings.Contains(preview.Nginx.Content, "return 301 "+target+";") ||
				!strings.Contains(preview.Nginx.Content, "return 308 "+target+";") {
				t.Fatalf("Nginx preview disagrees with method-aware Caddy migration destination: %s", preview.Nginx.Content)
			}
		})
	}
}
