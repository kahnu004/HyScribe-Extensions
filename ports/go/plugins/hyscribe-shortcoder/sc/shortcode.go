// SPDX-License-Identifier: AGPL-3.0-or-later

package sc

import "strings"

// PostType is the custom post type for shortcoder entries.
const PostType = "shortcoder"

// Shortcode holds the data for one shortcoder entry.
type Shortcode struct {
	ID       int64
	Name     string
	Content  string
	Settings SCSettings
}

// SCSettings holds per-shortcode settings from post meta.
type SCSettings struct {
	Description    string
	DisableSC      string // "yes" or "no"
	DisableAdmin   string // "yes" or "no"
	Editor         string // "code", "text", "visual"
	AllowedDevices string // "all", "mobile_only", "desktop_only"
	ExecuteBlocks  string // "yes" or "no"
	Title          string
}

// DefaultSCSettings returns defaults for per-shortcode settings.
func DefaultSCSettings() SCSettings {
	return SCSettings{
		DisableSC:      "no",
		DisableAdmin:   "no",
		AllowedDevices: "all",
		ExecuteBlocks:  "no",
	}
}

// Settings holds the global plugin settings.
type Settings struct {
	DefaultEditor        string
	DefaultContent       string
	ListContent          string
	SanitizeCustomParams string
	SanitizeCustomFields string
	AllowEditorInsert    string
}

// DefaultSettings returns the default global settings.
func DefaultSettings() Settings {
	return Settings{
		DefaultEditor:        "code",
		ListContent:          "no",
		SanitizeCustomParams: "yes",
		SanitizeCustomFields: "yes",
		AllowEditorInsert:    "no",
	}
}

// ParseSettings reads settings from JSON.
func ParseSettings(raw string) Settings {
	s := DefaultSettings()
	m := parseJSONObject(raw)
	if m == nil {
		return s
	}
	if v, ok := m["default_editor"]; ok {
		s.DefaultEditor = v
	}
	if v, ok := m["default_content"]; ok {
		s.DefaultContent = v
	}
	if v, ok := m["list_content"]; ok {
		s.ListContent = v
	}
	if v, ok := m["sanitize_custom_parameters"]; ok {
		s.SanitizeCustomParams = v
	}
	if v, ok := m["sanitize_custom_fields"]; ok {
		s.SanitizeCustomFields = v
	}
	if v, ok := m["allow_editor_insert"]; ok {
		s.AllowEditorInsert = v
	}
	return s
}

// SettingsJSON serializes settings to JSON.
func SettingsJSON(s *Settings) string {
	var b strings.Builder
	b.WriteString(`{`)
	b.WriteString(`"default_editor":` + jsonString(s.DefaultEditor))
	b.WriteString(`,"default_content":` + jsonString(s.DefaultContent))
	b.WriteString(`,"list_content":` + jsonString(s.ListContent))
	b.WriteString(`,"sanitize_custom_parameters":` + jsonString(s.SanitizeCustomParams))
	b.WriteString(`,"sanitize_custom_fields":` + jsonString(s.SanitizeCustomFields))
	b.WriteString(`,"allow_editor_insert":` + jsonString(s.AllowEditorInsert))
	b.WriteString(`}`)
	return b.String()
}

// FindShortcode finds a shortcode by name or sc_id from the attributes.
func FindShortcode(atts map[string]string, shortcodes map[string]*Shortcode) (*Shortcode, string) {
	scName := ""

	// Find by shortcode ID
	if scID, ok := atts["sc_id"]; ok && scID != "" {
		for _, props := range shortcodes {
			if Itoa64(props.ID) == scID {
				scName = props.Name
				break
			}
		}
	}

	// If not found by ID, use the name attribute
	if scName == "" {
		name, ok := atts["name"]
		if !ok || name == "" {
			return nil, `<!-- Shortcode is missing "name" attribute -->`
		}
		scName = name
	}

	sc, ok := shortcodes[scName]
	if !ok {
		// Try sanitized name (dashes for spaces, lowercase)
		sanitized := sanitizeTitleWithDashes(scName)
		sc, ok = shortcodes[sanitized]
		if !ok {
			return nil, "<!-- Shortcode [" + EscHTML(scName) + "] does not exist -->"
		}
	}

	return sc, ""
}

// CanDisplay checks if a shortcode should be displayed based on its settings.
// isMobile and isAdmin are determined by the caller.
func CanDisplay(settings *SCSettings, isMobile, isAdmin bool) bool {
	if settings.DisableSC == "yes" {
		return false
	}
	if settings.AllowedDevices == "mobile_only" && !isMobile {
		return false
	}
	if settings.AllowedDevices == "desktop_only" && isMobile {
		return false
	}
	if isAdmin && settings.DisableAdmin == "yes" {
		return false
	}
	return true
}

// ReplaceCustomParams replaces %%param:default%% patterns in the content
// with values from the shortcode attributes.
func ReplaceCustomParams(content string, params map[string]string, sanitize bool, kses func(string) string) string {
	// Lowercase all param keys
	lcParams := make(map[string]string, len(params))
	for k, v := range params {
		lcParams[strings.ToLower(k)] = v
	}

	var result strings.Builder
	i := 0
	for i < len(content) {
		// Look for %%
		idx := strings.Index(content[i:], "%%")
		if idx < 0 {
			result.WriteString(content[i:])
			break
		}
		result.WriteString(content[i : i+idx])
		start := i + idx + 2

		// Find closing %%
		end := strings.Index(content[start:], "%%")
		if end < 0 {
			result.WriteString("%%")
			i = start
			continue
		}

		tag := content[start : start+end]
		i = start + end + 2

		// Parse name:default
		name := tag
		defaultVal := ""
		if colonIdx := strings.Index(tag, ":"); colonIdx >= 0 {
			name = tag[:colonIdx]
			defaultVal = tag[colonIdx+1:]
		}
		name = strings.ToLower(name)

		value := ""
		if v, ok := lcParams[name]; ok {
			value = v
			// Handle autop paragraph wrapping
			if len(value) >= 4 && value[:4] == "</p>" {
				value = value[4:]
				if len(value) >= 3 && value[len(value)-3:] == "<p>" {
					value = value[:len(value)-3]
				}
			}
			if sanitize && kses != nil {
				value = kses(value)
			}
		}

		if value == "" {
			result.WriteString(defaultVal)
		} else {
			result.WriteString(value)
		}
	}
	return result.String()
}

// ReplaceWPParams replaces $$param$$ patterns with WordPress metadata values.
func ReplaceWPParams(content string, metadata map[string]string, enclosedContent string) string {
	metadata["enclosed_content"] = enclosedContent
	for key, val := range metadata {
		placeholder := "$$" + key + "$$"
		content = strings.ReplaceAll(content, placeholder, val)
	}
	return content
}

// ReplaceCustomFields replaces $$custom_field:name:default$$ patterns.
func ReplaceCustomFields(content string, getMeta func(string) string, sanitize bool, kses func(string) string) string {
	prefix := "$$custom_field:"
	suffix := "$$"

	var result strings.Builder
	i := 0
	for i < len(content) {
		idx := strings.Index(content[i:], prefix)
		if idx < 0 {
			result.WriteString(content[i:])
			break
		}
		result.WriteString(content[i : i+idx])
		start := i + idx + len(prefix)

		end := strings.Index(content[start:], suffix)
		if end < 0 {
			result.WriteString(prefix)
			i = start
			continue
		}

		cfTag := content[start : start+end]
		i = start + end + len(suffix)

		// Parse field_name:default
		parts := strings.SplitN(cfTag, ":", 2)
		cfName := strings.TrimSpace(parts[0])
		cfDefault := ""
		if len(parts) == 2 {
			cfDefault = strings.TrimSpace(parts[1])
		}

		if cfName == "" {
			continue
		}

		value := ""
		if getMeta != nil {
			value = getMeta(cfName)
		}
		if value == "" {
			value = cfDefault
		}

		if sanitize && kses != nil {
			value = kses(value)
		}

		result.WriteString(value)
	}
	return result.String()
}

// GetSCTag returns the shortcode tag for a post, e.g. [sc name="my-code"][/sc]
func GetSCTag(postName string) string {
	return `[sc name="` + postName + `"][/sc]`
}

func sanitizeTitleWithDashes(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteRune(c)
		} else if c == ' ' {
			b.WriteByte('-')
		}
	}
	return b.String()
}

// Itoa64 converts int64 to string.
func Itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

// ParsePostData parses JSON POST data into a string map.
func ParsePostData(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '{' {
		return parseJSONObject(raw)
	}
	return nil
}
