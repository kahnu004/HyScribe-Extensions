// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe List Category Posts: List Category Posts 0.96.0's [catlist]
// shortcode, its options page and plugin row meta links. The plugin's own
// logic is in package lcp; this file wires it to the host.
//
// SDK 0.9 wires: activation (default numberposts option), the settings
// page under Settings > List Category Posts, the [catlist] shortcode,
// the plugin_row_meta filter, the settings load- action, and the
// List Category Posts widget.
package main

import (
	"strings"

	"hyscribe-list-category-posts/hs"
	"hyscribe-list-category-posts/lcp"
)

const pageHook = "settings_page_" + lcp.PageSlug

// The callback numbers, the same in every instance.
const (
	cbShortcode uint32 = iota
	cbMeta
	cbPage
	cbLoad
	cbWidget
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbShortcode: shortcode,
			cbMeta:      metaLinks,
			cbPage:      page,
			cbLoad:      load,
			cbWidget:    widget,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddShortcode("catlist", cbShortcode) },
		func() error {
			return hs.AddFilter("plugin_row_meta", cbMeta, 10, 2)
		},
		func() error {
			return hs.AddOptionsPage(
				"List Category Posts Options", "List Category Posts",
				"manage_options", lcp.PageSlug, cbPage,
			)
		},
		func() error { return hs.AddAction("load-"+pageHook, cbLoad, 10, 0) },
		func() error {
			return hs.RegisterWidget(lcp.WidgetID, "List Category Posts", "widget_listcategorypostswidget", "List posts from a specified category", cbWidget)
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func activate() error {
	if _, ok, _ := hs.GetOption("numberposts"); ok {
		return nil
	}
	return hs.AddOption("numberposts", hs.Int(10))
}

// fromHost extracts a string from a host Value.
func fromHost(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return lcp.Itoa64(v.F1)
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return lcp.Itoa64(int64(v.F2))
	}
	return ""
}

func hostText(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v)
}

func hostInt(name string, args ...hs.Value) int64 {
	v, err := hs.Get(name, args...)
	if err != nil {
		return 0
	}
	if v.F0 == hs.KindInt {
		return v.F1
	}
	return 0
}

func getOption(name string) string {
	v, ok, _ := hs.GetOption(name)
	if !ok {
		return ""
	}
	return fromHost(v)
}

func getSettings() lcp.Settings {
	return lcp.Settings{
		Numberposts: getOption("numberposts"),
		Pagination:  getOption("lcp_pagination"),
		Orderby:     getOption("lcp_orderby"),
		Order:       getOption("lcp_order"),
	}
}

// shortcode handles [catlist ...].
func shortcode(args []hs.Value) (hs.Value, error) {
	attsJSON := ""
	if len(args) > 0 {
		attsJSON = fromHost(args[0])
	}

	// Get site's date format for defaults
	dateformat := hostText("get_option", hs.Text("date_format"))
	p := lcp.ParseAtts(attsJSON, dateformat)

	// Fill in numberposts from option if not set by shortcode
	if p.Numberposts == "" {
		p.Numberposts = getOption("numberposts")
		if p.Numberposts == "" {
			p.Numberposts = "10"
		}
	}

	settings := getSettings()

	// Build query args
	queryJSON := lcp.BuildQueryArgs(&p, settings.Orderby, settings.Order)

	// Handle pagination offset
	pagePage := 1
	if lcp.ShowPagination(p.Pagination, settings.Pagination) {
		queryStr, _ := hs.Server("QUERY_STRING")
		paramName := "lcp_page" + p.Instance
		if idx := strings.Index(queryStr, paramName+"="); idx >= 0 {
			numStart := idx + len(paramName) + 1
			numEnd := numStart
			for numEnd < len(queryStr) && queryStr[numEnd] >= '0' && queryStr[numEnd] <= '9' {
				numEnd++
			}
			if numEnd > numStart {
				pagePage = lcp.Atoi(queryStr[numStart:numEnd])
			}
		}
		if pagePage > 1 {
			numberposts := lcp.Atoi(p.Numberposts)
			if numberposts <= 0 {
				numberposts = 10
			}
			offset := (pagePage - 1) * numberposts
			// Inject offset into query JSON
			queryJSON = strings.TrimSuffix(queryJSON, "}")
			queryJSON += `,"offset":` + lcp.Itoa(offset) + "}"
		}
	}

	// Execute query via host
	found, err := hs.Posts(queryJSON)
	if err != nil {
		return hs.Text(lcp.EscHTML(p.NoPostsText)), nil
	}

	hostPosts := found.Posts.Slice()
	totalPosts := int(found.Total)

	// Get the current post ID for "current" class marking
	currentPostID := hostInt("get_the_ID")

	// Build PostData for each result
	posts := make([]lcp.PostData, 0, len(hostPosts))
	for _, hp := range hostPosts {
		pd := buildPostData(hp, &p)
		pd.IsCurrent = int64(hp.ID) == currentPostID
		posts = append(posts, pd)
	}

	// Get category data for the header
	var cats []lcp.CategoryData
	if (p.Catlink == "yes" || p.Catname == "yes" || lcp.NotEmpty(p.Morelink)) && p.ID != "" && p.ID != "0" {
		for _, idStr := range strings.Split(p.ID, ",") {
			catID := int64(lcp.Atoi(strings.TrimSpace(idStr)))
			if catID > 0 {
				cats = append(cats, lcp.CategoryData{
					ID:   catID,
					Name: hostText("get_cat_name", hs.Int(catID)),
					Link: hostText("get_category_link", hs.Int(catID)),
				})
			}
		}
	}

	// Request URI for pagination
	requestURI, _ := hs.Server("REQUEST_URI")

	result := lcp.RenderList(posts, &p, cats, totalPosts, pagePage, requestURI)
	return hs.Text(result.HTML), nil
}

// buildPostData populates a PostData from a host Post and the params.
func buildPostData(hp hs.Post, p *lcp.Params) lcp.PostData {
	pd := lcp.PostData{
		ID:          int64(hp.ID),
		Title:       hp.Title,
		Content:     hp.Content,
		Excerpt:     hp.Excerpt,
		DateGMT:     hp.DateGmt,
		ModifiedGMT: hp.ModifiedGmt,
		AuthorID:    int64(hp.Author),
		Status:      hp.Status,
		PostType:    hp.PostType,
	}

	pd.Permalink = hostText("get_permalink", hs.Int(int64(hp.ID)))

	if p.Date == "yes" {
		pd.FormattedDate = hostText("get_the_time", hs.Text(p.Dateformat), hs.Int(int64(hp.ID)))
	}
	if p.DateModified == "yes" {
		pd.FormattedModDate = hostText("get_the_modified_time", hs.Text(p.Dateformat), hs.Int(int64(hp.ID)))
	}
	if p.Author == "yes" {
		pd.AuthorName = hostText("get_the_author_meta", hs.Text("display_name"), hs.Int(int64(hp.Author)))
		if p.AuthorPostsLink == "yes" {
			pd.AuthorLink = hostText("get_author_posts_url", hs.Int(int64(hp.Author)))
		}
	}

	pd.CommentCount = hostInt("get_comments_number", hs.Int(int64(hp.ID)))

	if p.Thumbnail == "yes" {
		thumbID := hs.ThumbnailID(hp.ID)
		if thumbID > 0 {
			thumbClass := p.ThumbnailClass
			if thumbClass == "" {
				thumbClass = "lcp_thumbnail"
			}
			attrJSON := `{"alt":` + lcp.EscAttr(hp.Title) + `,"class":` + lcp.EscAttr(thumbClass) + `}`
			imgHTML := hs.AttachmentImage(thumbID, hs.Text(p.ThumbnailSize), attrJSON)
			if imgHTML != "" {
				pd.ThumbnailHTML = `<a href="` + lcp.EscAttr(pd.Permalink) + `" title="` + lcp.EscAttr(hp.Title) + `">` + imgHTML + `</a>`
			}
		}
	}

	if p.PostsTags == "yes" {
		pd.Tags = getPostTerms(hp.ID, "post_tag")
	}
	if p.PostsCats == "yes" {
		pd.Categories = getPostTerms(hp.ID, "category")
	}
	if lcp.NotEmpty(p.CustomfieldDisplay) {
		pd.CustomFields = getCustomFields(hp.ID, p.CustomfieldDisplay)
	}

	return pd
}

func getPostTerms(postID uint64, taxonomy string) []lcp.TermData {
	// Use get_the_terms to get terms for a post
	v, err := hs.Get("get_the_terms", hs.Int(int64(postID)), hs.Text(taxonomy))
	if err != nil {
		return nil
	}
	// The host returns terms as JSON
	termsJSON := fromHost(v)
	if termsJSON == "" || termsJSON == "false" {
		return nil
	}
	return parseTermsJSON(termsJSON)
}

func parseTermsJSON(raw string) []lcp.TermData {
	raw = strings.TrimSpace(raw)
	if len(raw) < 2 || raw[0] != '[' {
		return nil
	}
	// Simple array-of-objects parser
	var terms []lcp.TermData
	i := 1
	for i < len(raw) {
		i = skipWS(raw, i)
		if i >= len(raw) || raw[i] == ']' {
			break
		}
		if raw[i] == '{' {
			obj, next := readNested(raw, i, '{', '}')
			m := parseJSONObj(obj)
			td := lcp.TermData{
				ID:   int64(atoiStr(m["term_id"])),
				Name: m["name"],
				Slug: m["slug"],
			}
			// Get term link via host
			if td.ID > 0 {
				td.Link = hostText("get_term_link", hs.Int(td.ID))
			}
			terms = append(terms, td)
			i = next
		} else {
			i++
		}
		i = skipWS(raw, i)
		if i < len(raw) && raw[i] == ',' {
			i++
		}
	}
	return terms
}

func getCustomFields(postID uint64, displayKeys string) map[string][]string {
	keys := strings.Split(strings.TrimSpace(displayKeys), ",")
	result := make(map[string][]string)
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		vals := hs.PostMeta(postID, key)
		if len(vals) > 0 {
			var strVals []string
			for _, v := range vals {
				s := fromHost(v)
				// Sanitize custom field values through wp_kses_post.
				// Drop on host failure (never use unsanitized value).
				if v, err := hs.Get("wp_kses_post", hs.Text(s)); err == nil {
					s = fromHost(v)
				} else {
					s = ""
				}
				strVals = append(strVals, s)
			}
			result[key] = strVals
		}
	}
	return result
}

// widget renders the ListCategoryPostsWidget.
// args[0] is the sidebar args JSON, args[1] is the saved instance JSON.
func widget(args []hs.Value) (hs.Value, error) {
	argsJSON := ""
	if len(args) > 0 {
		argsJSON = fromHost(args[0])
	}
	instanceJSON := ""
	if len(args) > 1 {
		instanceJSON = fromHost(args[1])
	}

	wArgs := lcp.ParseWidgetArgs(argsJSON)
	inst := lcp.ParseWidgetInstance(instanceJSON)

	// Convert widget instance to shortcode params
	p := lcp.WidgetToParams(&inst, "")

	// Fill numberposts from option if empty
	if p.Numberposts == "" {
		p.Numberposts = getOption("numberposts")
		if p.Numberposts == "" {
			p.Numberposts = "10"
		}
	}

	settings := getSettings()
	queryJSON := lcp.BuildQueryArgs(&p, settings.Orderby, settings.Order)

	found, err := hs.Posts(queryJSON)
	if err != nil {
		return hs.Text(""), nil
	}

	hostPosts := found.Posts.Slice()
	totalPosts := int(found.Total)

	posts := make([]lcp.PostData, 0, len(hostPosts))
	for _, hp := range hostPosts {
		pd := buildPostData(hp, &p)
		posts = append(posts, pd)
	}

	var cats []lcp.CategoryData
	if p.Catlink == "yes" && p.ID != "" && p.ID != "0" {
		catID := int64(lcp.Atoi(p.ID))
		if catID > 0 {
			cats = append(cats, lcp.CategoryData{
				ID:   catID,
				Name: hostText("get_cat_name", hs.Int(catID)),
				Link: hostText("get_category_link", hs.Int(catID)),
			})
		}
	}

	requestURI, _ := hs.Server("REQUEST_URI")
	result := lcp.RenderList(posts, &p, cats, totalPosts, 1, requestURI)

	// Build widget output with sidebar wrappers
	var out strings.Builder
	out.WriteString(wArgs.BeforeWidget)

	title := inst.Title
	if title != "" {
		out.WriteString(wArgs.BeforeTitle)
		out.WriteString(title)
		out.WriteString(wArgs.AfterTitle)
	}

	out.WriteString(result.HTML)
	out.WriteString(wArgs.AfterWidget)

	return hs.Text(out.String()), nil
}

// metaLinks handles plugin_row_meta filter.
func metaLinks(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = fromHost(args[0])
	}
	file := ""
	if len(args) > 1 {
		file = fromHost(args[1])
	}

	// Only add links for our plugin
	pluginBase := hostText("plugin_basename", hs.Text(lcp.PluginFile))
	if file != pluginBase && file != lcp.PluginFile {
		return hs.JSON(raw), nil
	}

	link := jsonEscStr(lcp.MetaLinks())
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" {
		return hs.JSON(`{"howto":"` + link + `"}`), nil
	}
	// Prepend: the original uses array_unshift, so links come first.
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(`{"howto":"` + link + `",` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`["` + link + `",` + raw[1:]), nil
	}
	return hs.JSON(`{"howto":"` + link + `"}`), nil
}

// saved is what a save printed in this request's load- action.
var saved string

func load([]hs.Value) (hs.Value, error) {
	if !hs.Can("manage_options") {
		return hs.Null(), nil
	}
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}
	post := lcp.ParsePostData(raw)
	if post["lcp_save"] != "1" {
		return hs.Null(), nil
	}
	if ok, _ := hs.Get("check_admin_referer", hs.Text(lcp.NonceName), hs.Text("_wpnonce")); fromHost(ok) == "" {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}
	s := lcp.SaveSettings(post)

	// Save each option individually (matching the original's register_setting approach)
	_ = hs.UpdateOption("numberposts", hs.Text(s.Numberposts))
	_ = hs.UpdateOption("lcp_pagination", hs.Text(s.Pagination))
	_ = hs.UpdateOption("lcp_orderby", hs.Text(s.Orderby))
	_ = hs.UpdateOption("lcp_order", hs.Text(s.Order))

	saved = "saved"
	return hs.Null(), nil
}

func page([]hs.Value) (hs.Value, error) {
	s := getSettings()
	nonceField := hs.NonceField(lcp.NonceName)
	html := lcp.RenderPage(&s, saved, nonceField)
	saved = ""
	return hs.Text(html), nil
}

// Helper functions shared between main and lcp packages.

func skipWS(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	return i
}

func readNested(s string, i int, open, close byte) (string, int) {
	depth := 0
	start := i
	inStr := false
	for i < len(s) {
		if inStr {
			if s[i] == '\\' && i+1 < len(s) {
				i += 2
				continue
			}
			if s[i] == '"' {
				inStr = false
			}
		} else {
			if s[i] == '"' {
				inStr = true
			} else if s[i] == open {
				depth++
			} else if s[i] == close {
				depth--
				if depth == 0 {
					i++
					return s[start:i], i
				}
			}
		}
		i++
	}
	return s[start:i], i
}

func parseJSONObj(s string) map[string]string {
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '{' {
		return nil
	}
	m := make(map[string]string)
	i := 1
	for i < len(s) {
		i = skipWS(s, i)
		if i >= len(s) || s[i] == '}' {
			break
		}
		if s[i] != '"' {
			i++
			continue
		}
		key, next := readJSONStr(s, i)
		i = next
		i = skipWS(s, i)
		if i >= len(s) || s[i] != ':' {
			break
		}
		i++
		i = skipWS(s, i)
		val, next2 := readJSONVal(s, i)
		i = next2
		m[key] = val
		i = skipWS(s, i)
		if i < len(s) && s[i] == ',' {
			i++
		}
	}
	return m
}

func readJSONStr(s string, i int) (string, int) {
	if i >= len(s) || s[i] != '"' {
		return "", i
	}
	i++
	var b strings.Builder
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			b.WriteByte(s[i+1])
			i += 2
		} else if s[i] == '"' {
			i++
			break
		} else {
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), i
}

func readJSONVal(s string, i int) (string, int) {
	if i >= len(s) {
		return "", i
	}
	if s[i] == '"' {
		return readJSONStr(s, i)
	}
	if s[i] == '{' || s[i] == '[' {
		open := s[i]
		close := byte('}')
		if open == '[' {
			close = ']'
		}
		return readNested(s, i, open, close)
	}
	start := i
	for i < len(s) && s[i] != ',' && s[i] != '}' && s[i] != ']' {
		i++
	}
	return strings.TrimSpace(s[start:i]), i
}

func atoiStr(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			n = n*10 + int(s[i]-'0')
		}
	}
	return n
}

func jsonEscStr(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			out = append(out, '\\', '"')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		case '\r':
			out = append(out, '\\', 'r')
		case '\t':
			out = append(out, '\\', 't')
		default:
			if s[i] < 0x20 {
				out = append(out, '\\', 'u', '0', '0',
					"0123456789abcdef"[s[i]>>4],
					"0123456789abcdef"[s[i]&0xf])
			} else {
				out = append(out, s[i])
			}
		}
	}
	return string(out)
}
