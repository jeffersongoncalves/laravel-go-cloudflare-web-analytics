// Package cloudflarewebanalytics renders the Cloudflare Web Analytics beacon for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same cloudflare_web_analytics group as the PHP package.
// [Render] returns the HTML for your layout, [Script] renders given settings.
package cloudflarewebanalytics

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the cloudflare_web_analytics settings group.
type Settings struct {
	// Token is the Cloudflare Web Analytics token (32 hex chars). Anything else = no script.
	Token *string `json:"token"`
}

// Group is the settings group, the same as the PHP package's.
func (Settings) Group() string { return "cloudflare_web_analytics" }

// IsConfigured reports whether the token is 32 hex characters.
func (s Settings) IsConfigured() bool {
	token := deref(s.Token)
	return len(token) == 32 && strings.Trim(token, "0123456789abcdefABCDEF") == ""
}

// Script returns the beacon <script>, or "" without a valid token.
// nonce is the CSP nonce, "" for none.
func Script(s Settings, nonce string) template.HTML {
	if !s.IsConfigured() {
		return ""
	}
	return template.HTML(fmt.Sprintf(`<script%s defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='{"token":"%s"}'></script>`, nonceAttribute(nonce), *s.Token))
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce], set by
// e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes, like Blade's {{ }}.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
