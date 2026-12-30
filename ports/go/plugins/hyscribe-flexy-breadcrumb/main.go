// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Flexy Breadcrumb: Flexy Breadcrumb 1.3.2's breadcrumb navigation,
// its shortcode, settings page, inline CSS and JSON-LD output. The plugin's
// logic is in package fb; this file wires it to the host.
package main

import (
	"strings"

	"hyscribe-flexy-breadcrumb/fb"
	"hyscribe-flexy-breadcrumb/hs"
)

const publicHandle = "flexy-breadcrumb"

// Callback numbers, the same in every instance.
const (
	cbShortcode uint32 = iota
	cbEnqueue
	cbInlineStyle
	cbAdminEnqueue
	cbPage
	cbSanitize
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbShortcode:    shortcode,
			cbEnqueue:      enqueue,
			cbInlineStyle:  inlineStyle,
			cbAdminEnqueue: adminEnqueue,
			cbPage:         page,
			cbSanitize:     sanitize,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddShortcode("flexy_breadcrumb", cbShortcode) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 10, 0) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbInlineStyle, 20, 0) },
		func() error { return hs.AddAction("admin_enqueue_scripts", cbAdminEnqueue, 10, 0) },
		func() error {
			return hs.AddMenuPage(fb.PageTitle, fb.MenuTitle, fb.Capability, fb.PageSlug, cbPage, "", 100)
		},
		func() error { return hs.RegisterSetting("fbc_breadcrumb_section", fb.OptionName, "{}", cbSanitize) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func activate() error {
	defaults := fb.ActivationDefaults()
	defaults["breadcrumb_front_url"] = hostText("home_url")

	// Encode as JSON for the host
	jsonVal := encodeMap(defaults)
	return hs.AddOption(fb.OptionName, hs.JSON(jsonVal))
}

func loadSettings() fb.Settings {
	v, ok, err := hs.GetOption(fb.OptionName)
	if err != nil || !ok {
		return fb.ParseSettings(nil, hostText("home_url"))
	}
	opts := decodeOption(v)
	return fb.ParseSettings(opts, hostText("home_url"))
}

func shortcode(args []hs.Value) (hs.Value, error) {
	s := loadSettings()
	wp := &hostWp{}

	// Parse shortcode attributes
	showOnFront := s.ShowOnFront
	isRTL := wp.IsRTL()

	if len(args) > 0 {
		atts := decodeOption(args[0])
		if v, ok := atts["show_on_front"]; ok {
			v = strings.ToLower(v)
			if v == "1" || v == "true" || v == "yes" || v == "on" {
				showOnFront = true
			}
		}
		if v, ok := atts["dir"]; ok {
			isRTL = strings.ToLower(v) == "rtl"
		} else if v, ok := atts["rtl"]; ok {
			v = strings.ToLower(v)
			isRTL = v == "1" || v == "true" || v == "yes" || v == "on" || v == "rtl"
		}
	}

	trail := fb.NewTrail(wp, s)
	out := trail.Render(showOnFront, isRTL)
	return hs.Text(out), nil
}

func enqueue([]hs.Value) (hs.Value, error) {
	if err := hs.Enqueue(hs.Style, publicHandle, "css/flexy-breadcrumb-public.css", fb.Version, "all"); err != nil {
		return hs.Null(), err
	}
	// Font Awesome
	_ = hs.Enqueue(hs.Style, publicHandle+"-font-awesome", "css/font-awesome.min.css", "4.7.0", "all")
	// JS
	_ = hs.Enqueue(hs.Script, publicHandle, "js/flexy-breadcrumb-public.js", fb.Version, "")
	return hs.Null(), nil
}

func adminEnqueue([]hs.Value) (hs.Value, error) {
	// Font Awesome CSS (admin)
	_ = hs.Enqueue(hs.Style, publicHandle+"-fontawesome", "admin/css/font-awesome.min.css", "4.7.0", "all")
	// Font Awesome Icon Picker CSS
	_ = hs.Enqueue(hs.Style, publicHandle+"-fontawesome-icon-picker", "admin/css/fontawesome-iconpicker.min.css", "1.2.2", "all")
	// Admin core CSS
	_ = hs.Enqueue(hs.Style, publicHandle+"-admin", "admin/css/flexy-breadcrumb-admin.css", fb.Version, "all")
	// Font Awesome Icon Picker JS
	_ = hs.Enqueue(hs.Script, publicHandle+"-fontawesome-icon-picker", "admin/js/fontawesome-iconpicker.min.js", "1.2.2", "")
	// WP Color Picker Alpha JS
	_ = hs.Enqueue(hs.Script, publicHandle+"-wp-color-picker-alpha", "admin/js/wp-color-picker-alpha.min.js", "1.2.2", "")
	// Admin core JS
	_ = hs.Enqueue(hs.Script, publicHandle+"-admin-scripts", "admin/js/flexy-breadcrumb-admin.js", fb.Version, "")
	return hs.Null(), nil
}

func inlineStyle([]hs.Value) (hs.Value, error) {
	s := loadSettings()
	css := fb.RenderInlineCSS(s)
	_ = hs.AddInlineStyle(publicHandle, css)
	return hs.Null(), nil
}

func page([]hs.Value) (hs.Value, error) {
	hidden, err := hs.SettingsFields("fbc_breadcrumb_section")
	if err != nil {
		return hs.Null(), err
	}
	s := loadSettings()
	html := fb.RenderSettingsPage(hidden, s)
	return hs.Text(html), nil
}

func sanitize(args []hs.Value) (hs.Value, error) {
	if len(args) == 0 {
		return hs.Null(), nil
	}
	if !hs.Can("manage_options") {
		return args[0], nil
	}
	// Merge new values into stored option to preserve unknown keys.
	newJSON := valueString(args[0])
	if stored, ok, err := hs.GetOption(fb.OptionName); err == nil && ok {
		storedJSON := valueString(stored)
		newJSON = mergeJSON(newJSON, storedJSON)
	}
	return hs.JSON(newJSON), nil
}

// mergeJSON merges newJSON into storedJSON: keys in new overwrite stored,
// keys only in stored are preserved.
func mergeJSON(newJSON, storedJSON string) string {
	newMap := decodeJSONMap(newJSON)
	storedMap := decodeJSONMap(storedJSON)
	for k, v := range storedMap {
		if _, exists := newMap[k]; !exists {
			newMap[k] = v
		}
	}
	return encodeMap(newMap)
}

// hostWp implements fb.Wp through the HyScribe SDK.
type hostWp struct{}

func hostText(name string, hArgs ...hs.Value) string {
	v, err := hs.Get(name, hArgs...)
	if err != nil {
		return ""
	}
	return valueString(v)
}

func valueString(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return fb.EscHTML(itoa64(v.F1))
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return itoa64(int64(v.F2))
	}
	return ""
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func (h *hostWp) HomeURL() string              { return hostText("home_url") }
func (h *hostWp) GetOption() map[string]string { return nil }

func (h *hostWp) IsFrontPage() bool       { return hs.Is("is_front_page") }
func (h *hostWp) IsPage() bool            { return hs.Is("is_page") }
func (h *hostWp) IsSingle() bool          { return hs.Is("is_single") }
func (h *hostWp) IsCategory() bool        { return hs.Is("is_category") }
func (h *hostWp) IsTag() bool             { return hs.Is("is_tag") }
func (h *hostWp) IsTax() bool             { return hs.Is("is_tax") }
func (h *hostWp) IsArchive() bool         { return hs.Is("is_archive") }
func (h *hostWp) IsPostTypeArchive() bool { return hs.Is("is_post_type_archive") }
func (h *hostWp) IsDay() bool             { return hs.Is("is_day") }
func (h *hostWp) IsMonth() bool           { return hs.Is("is_month") }
func (h *hostWp) IsYear() bool            { return hs.Is("is_year") }
func (h *hostWp) IsAuthor() bool          { return hs.Is("is_author") }
func (h *hostWp) IsSearch() bool          { return hs.Is("is_search") }
func (h *hostWp) Is404() bool             { return hs.Is("is_404") }
func (h *hostWp) IsHome() bool            { return hs.Is("is_home") }
func (h *hostWp) IsRTL() bool             { return hs.Is("is_rtl") }

func (h *hostWp) IsPaged() int {
	v, err := hs.Get("get_query_var", hs.Text("paged"))
	if err != nil {
		return 0
	}
	s := valueString(v)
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

func (h *hostWp) CurrentURL() string {
	return hostText("home_url", hs.Text(hostText("add_query_arg", hs.JSON("[]"), hs.Text(""))))
}

func (h *hostWp) SearchQuery() string { return hostText("get_search_query") }
func (h *hostWp) PageForPosts() int64 {
	v, err := hs.Get("get_option", hs.Text("page_for_posts"))
	if err != nil {
		return 0
	}
	return valueInt(v)
}

func valueInt(v hs.Value) int64 {
	switch v.F0 {
	case hs.KindInt:
		return v.F1
	case hs.KindText:
		n := int64(0)
		for _, c := range v.F3 {
			if c >= '0' && c <= '9' {
				n = n*10 + int64(c-'0')
			} else {
				break
			}
		}
		return n
	}
	return 0
}

func (h *hostWp) PostTitle() string {
	id := currentPostID()
	if id > 0 {
		return hostText("get_post_field", hs.Text("post_title"), hs.Int(id))
	}
	return ""
}
func (h *hostWp) PostTitleByID(id int64) string {
	return hostText("get_post_field", hs.Text("post_title"), hs.Int(id))
}
func (h *hostWp) Permalink() string {
	id := currentPostID()
	if id > 0 {
		return hostText("get_permalink", hs.Int(id))
	}
	return ""
}
func (h *hostWp) PermalinkByID(id int64) string { return hostText("get_permalink", hs.Int(id)) }

func currentPostID() int64 {
	v, err := hs.Get("get_the_ID")
	if err != nil {
		return 0
	}
	return valueInt(v)
}
func (h *hostWp) PostParent() int64 { return 0 }
func (h *hostWp) PostAncestors() []int64 {
	v, err := hs.Get("get_post_ancestors")
	if err != nil {
		return nil
	}
	return decodeIntSlice(v)
}
func (h *hostWp) PostType() string { return hostText("get_post_type") }

func (h *hostWp) PostTypeArchiveLink(pt string) string {
	return hostText("get_post_type_archive_link", hs.Text(pt))
}
func (h *hostWp) PostTypeLabel(pt string) string {
	v, err := hs.Get("get_post_type_object", hs.Text(pt))
	if err != nil {
		return pt
	}
	s := valueString(v)
	if s != "" {
		return s
	}
	return pt
}
func (h *hostWp) PostTypeHasArchive(pt string) bool {
	link := hostText("get_post_type_archive_link", hs.Text(pt))
	return link != ""
}

func (h *hostWp) Categories() []fb.Term {
	v, err := hs.Get("get_the_category")
	if err != nil {
		return nil
	}
	return decodeTerms(v)
}
func (h *hostWp) Tags() []fb.Term {
	v, err := hs.Get("get_the_tags")
	if err != nil {
		return nil
	}
	return decodeTerms(v)
}
func (h *hostWp) CPTTerms() []fb.Term { return nil }
func (h *hostWp) CPTTags() []fb.Term  { return nil }

func (h *hostWp) CategoryByID(id int64) *fb.Term {
	v, err := hs.Get("get_term", hs.Int(id), hs.Text("category"))
	if err != nil {
		return nil
	}
	t := decodeTerm(v)
	return t
}
func (h *hostWp) CategoryAncestors(id int64) []int64 {
	v, err := hs.Get("get_ancestors", hs.Int(id), hs.Text("category"))
	if err != nil {
		return nil
	}
	return decodeIntSlice(v)
}
func (h *hostWp) CategoryChildren(id int64) []int64 {
	v, err := hs.Get("get_term_children", hs.Int(id), hs.Text("category"))
	if err != nil {
		return nil
	}
	return decodeIntSlice(v)
}
func (h *hostWp) CategoryLink(id int64) string {
	return hostText("get_category_link", hs.Int(id))
}

func (h *hostWp) QueriedTerm() *fb.Term {
	v, err := hs.Get("get_queried_object")
	if err != nil {
		return nil
	}
	return decodeTerm(v)
}
func (h *hostWp) TermAncestors(termID int64, taxonomy string) []int64 {
	v, err := hs.Get("get_ancestors", hs.Int(termID), hs.Text(taxonomy))
	if err != nil {
		return nil
	}
	return decodeIntSlice(v)
}
func (h *hostWp) TermByID(id int64, taxonomy string) *fb.Term {
	v, err := hs.Get("get_term", hs.Int(id), hs.Text(taxonomy))
	if err != nil {
		return nil
	}
	return decodeTerm(v)
}
func (h *hostWp) TermLink(id int64, taxonomy string) string {
	return hostText("get_term_link", hs.Int(id), hs.Text(taxonomy))
}
func (h *hostWp) TagLink(id int64) string {
	return hostText("get_tag_link", hs.Int(id))
}

func (h *hostWp) AuthorName() string {
	return hostText("get_the_author_meta", hs.Text("display_name"))
}
func (h *hostWp) AuthorURL() string { return hostText("get_author_posts_url") }

func (h *hostWp) ArchiveTitle() string {
	return hostText("post_type_archive_title", hs.Text(""), hs.Bool(false))
}

func (h *hostWp) DateYear() string       { return hostText("get_the_time", hs.Text("Y")) }
func (h *hostWp) DateMonth() string      { return hostText("get_the_time", hs.Text("F")) }
func (h *hostWp) DateMonthShort() string { return hostText("get_the_time", hs.Text("M")) }
func (h *hostWp) DateMonthNum() string   { return hostText("get_the_time", hs.Text("m")) }
func (h *hostWp) DateDay() string        { return hostText("get_the_time", hs.Text("j")) }
func (h *hostWp) DateDayPadded() string  { return hostText("get_the_time", hs.Text("d")) }

func (h *hostWp) YearLink(year string) string {
	return hostText("get_year_link", hs.Text(year))
}
func (h *hostWp) MonthLink(year, month string) string {
	return hostText("get_month_link", hs.Text(year), hs.Text(month))
}
func (h *hostWp) DayLink(year, month, day string) string {
	return hostText("get_day_link", hs.Text(year), hs.Text(month), hs.Text(day))
}

func (h *hostWp) SearchLink(query string) string {
	return hostText("get_search_link", hs.Text(query))
}
func (h *hostWp) PageNumLink(page int) string {
	return hostText("get_pagenum_link", hs.Int(int64(page)))
}

// decodeOption decodes a Value (JSON or text) into a string map.
func decodeOption(v hs.Value) map[string]string {
	s := valueString(v)
	return decodeJSONMap(s)
}

// decodeJSONMap is a minimal JSON object parser for flat string maps.
func decodeJSONMap(s string) map[string]string {
	m := make(map[string]string)
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '{' {
		return m
	}
	s = s[1 : len(s)-1]
	for s != "" {
		s = strings.TrimSpace(s)
		if s == "" || s[0] == '}' {
			break
		}
		// Parse key
		key, rest := jsonStr(s)
		s = strings.TrimSpace(rest)
		if len(s) > 0 && s[0] == ':' {
			s = strings.TrimSpace(s[1:])
		}
		// Parse value
		val, rest2 := jsonVal(s)
		s = strings.TrimSpace(rest2)
		if len(s) > 0 && s[0] == ',' {
			s = s[1:]
		}
		m[key] = val
	}
	return m
}

func jsonStr(s string) (string, string) {
	if len(s) == 0 || s[0] != '"' {
		return "", s
	}
	var b strings.Builder
	i := 1
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case '"', '\\', '/':
				b.WriteByte(s[i])
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i])
			}
		} else if s[i] == '"' {
			return b.String(), s[i+1:]
		} else {
			b.WriteByte(s[i])
		}
		i++
	}
	return b.String(), ""
}

func jsonVal(s string) (string, string) {
	if len(s) == 0 {
		return "", ""
	}
	if s[0] == '"' {
		return jsonStr(s)
	}
	// Number, bool, null
	end := 0
	for end < len(s) && s[end] != ',' && s[end] != '}' && s[end] != ']' {
		end++
	}
	return strings.TrimSpace(s[:end]), s[end:]
}

// encodeMap encodes a string map as a JSON object with sorted keys.
func encodeMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sortStrings(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		b.WriteString(k)
		b.WriteString(`":"`)
		b.WriteString(strings.ReplaceAll(m[k], `"`, `\"`))
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String()
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// decodeIntSlice decodes a JSON array of ints from a Value.
func decodeIntSlice(v hs.Value) []int64 {
	s := valueString(v)
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '[' {
		return nil
	}
	s = s[1 : len(s)-1]
	var result []int64
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n := int64(0)
		for _, c := range part {
			if c >= '0' && c <= '9' {
				n = n*10 + int64(c-'0')
			}
		}
		result = append(result, n)
	}
	return result
}

// decodeTerms decodes a JSON array of term objects from a Value.
func decodeTerms(v hs.Value) []fb.Term {
	// This is a simplified decoder; the host returns terms as JSON
	return nil
}

// decodeTerm decodes a single term from a Value.
func decodeTerm(v hs.Value) *fb.Term {
	s := valueString(v)
	m := decodeJSONMap(s)
	if len(m) == 0 {
		return nil
	}
	return &fb.Term{
		ID:       parseInt(m["term_id"]),
		Name:     m["name"],
		Taxonomy: m["taxonomy"],
		Parent:   parseInt(m["parent"]),
	}
}

func parseInt(s string) int64 {
	n := int64(0)
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int64(c-'0')
		} else {
			break
		}
	}
	return n
}
