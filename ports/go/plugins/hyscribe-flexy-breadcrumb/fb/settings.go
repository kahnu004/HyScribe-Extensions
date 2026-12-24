// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

import "strings"

// Settings holds the parsed plugin settings from fbc_settings_options.
type Settings struct {
	FrontText   string
	FrontURL    string
	HomeIcon    string
	Separator   string
	LimitStyle  string // "word" or "character"
	TextLimit   int
	EndText     string
	Hierarchy   string // "post-category", "post-date", "post-tags"
	ShowOnFront bool

	TextColor       string
	LinkColor       string
	SeparateColor   string
	BackgroundColor string
	FontSize        int
}

// ActivationDefaults returns the defaults the plugin sets on activation.
func ActivationDefaults() map[string]string {
	return map[string]string{
		"breadcrumb_front_text":       "Home",
		"breadcrumb_front_url":        "",
		"breadcrumb_home_icon":        "fa-home",
		"breadcrumb_separator":        "/",
		"breadcrumb_limit_style":      "word",
		"breadcrumb_text_limit":       "4",
		"breadcrumb_end_text":         "...",
		"post_hierarchy":              "post-category",
		"show_on_front":               "0",
		"breadcrumb_text_color":       "#27272a",
		"breadcrumb_link_color":       "#337ab7",
		"breadcrumb_separate_color":   "#cccccc",
		"breadcrumb_background_color": "#edeff0",
		"breadcrumb_font_size":        "16",
	}
}

// ParseSettings reads settings from the option map, filling in defaults.
func ParseSettings(opts map[string]string, homeURL string) Settings {
	s := Settings{
		FrontText:       def(opts, "breadcrumb_front_text", "Home"),
		FrontURL:        def(opts, "breadcrumb_front_url", ""),
		HomeIcon:        def(opts, "breadcrumb_home_icon", "fa-home"),
		Separator:       def(opts, "breadcrumb_separator", "\u00bb"),
		LimitStyle:      def(opts, "breadcrumb_limit_style", "character"),
		TextLimit:       atoi(def(opts, "breadcrumb_text_limit", "25")),
		EndText:         def(opts, "breadcrumb_end_text", "..."),
		Hierarchy:       def(opts, "post_hierarchy", "post-category"),
		TextColor:       def(opts, "breadcrumb_text_color", "#27272a"),
		LinkColor:       def(opts, "breadcrumb_link_color", "#337ab7"),
		SeparateColor:   def(opts, "breadcrumb_separate_color", "#cccccc"),
		BackgroundColor: def(opts, "breadcrumb_background_color", "#edeff0"),
		FontSize:        atoi(def(opts, "breadcrumb_font_size", "14")),
	}
	if s.FrontURL == "" {
		s.FrontURL = homeURL
	}
	if s.TextLimit <= 0 {
		if s.LimitStyle == "word" {
			s.TextLimit = 4
		} else {
			s.TextLimit = 25
		}
	}
	if s.FontSize <= 0 {
		s.FontSize = 14
	}
	s.ShowOnFront = def(opts, "show_on_front", "0") == "1"
	return s
}

func def(m map[string]string, key, fallback string) string {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok && v != "" {
		return v
	}
	return fallback
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		} else {
			break
		}
	}
	return n
}

// IconClass normalizes the home icon value to a full Font Awesome class string.
func IconClass(raw string) string {
	icon := strings.TrimSpace(raw)
	if icon == "" {
		return ""
	}
	// Strip leading "fa " prefix if present
	icon = strings.TrimPrefix(icon, "fa ")
	icon = strings.TrimSpace(icon)
	// If it already has a prefix like "fas ", "far ", "fab ", leave it
	if hasFAPrefix(icon) {
		return icon
	}
	// Add "fa " prefix, ensure "fa-" prefix on the icon name
	if !strings.HasPrefix(icon, "fa-") {
		icon = "fa-" + icon
	}
	return "fa " + icon
}

func hasFAPrefix(s string) bool {
	prefixes := []string{"fa ", "fas ", "far ", "fab ", "fal ", "fad "}
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
