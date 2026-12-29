// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// WidgetID is the widget's id_base, matching the original's class name
// lowercased as WordPress does.
const WidgetID = "listcategorypostswidget"

// WidgetInstance holds the saved fields for one widget instance.
type WidgetInstance struct {
	Title            string
	CategoryID       string
	Limit            string
	Orderby          string
	Order            string
	Exclude          string
	Excludeposts     string
	Includeposts     string
	Offset           string
	ShowDate         bool
	ShowModifiedDate bool
	ShowAuthor       bool
	ShowExcerpt      bool
	ExcerptSize      string
	ShowCatlink      bool
	Thumbnail        bool
	ThumbnailSize    string
	Morelink         string
	TagsAsClass      string
	Template         string
	Pagination       bool
}

// ParseWidgetInstance parses the saved instance JSON into a WidgetInstance.
func ParseWidgetInstance(instanceJSON string) WidgetInstance {
	w := WidgetInstance{
		Limit:         "5",
		Orderby:       "date",
		Order:         "desc",
		ExcerptSize:   "55",
		ThumbnailSize: "thumbnail",
		TagsAsClass:   "no",
		Template:      "default",
	}
	m := parseJSONObject(instanceJSON)
	if m == nil {
		return w
	}
	if v, ok := m["title"]; ok {
		w.Title = v
	}
	if v, ok := m["categoryid"]; ok {
		w.CategoryID = v
	}
	if v, ok := m["limit"]; ok && v != "" {
		w.Limit = v
	}
	if v, ok := m["orderby"]; ok && v != "" {
		w.Orderby = v
	}
	if v, ok := m["order"]; ok && v != "" {
		w.Order = v
	}
	if v, ok := m["exclude"]; ok {
		w.Exclude = v
	}
	if v, ok := m["excludeposts"]; ok {
		w.Excludeposts = v
	}
	if v, ok := m["includeposts"]; ok {
		w.Includeposts = v
	}
	if v, ok := m["offset"]; ok {
		w.Offset = v
	}
	if v, ok := m["show_date"]; ok {
		w.ShowDate = v == "on"
	}
	if v, ok := m["show_modified_date"]; ok {
		w.ShowModifiedDate = v == "on"
	}
	if v, ok := m["show_author"]; ok {
		w.ShowAuthor = v == "on"
	}
	if v, ok := m["show_excerpt"]; ok {
		w.ShowExcerpt = v == "on"
	}
	if v, ok := m["excerpt_size"]; ok && v != "" {
		w.ExcerptSize = v
	}
	if v, ok := m["show_catlink"]; ok {
		w.ShowCatlink = v == "on"
	}
	if v, ok := m["thumbnail"]; ok {
		w.Thumbnail = v == "on"
	}
	if v, ok := m["thumbnail_size"]; ok && v != "" {
		w.ThumbnailSize = v
	}
	if v, ok := m["morelink"]; ok {
		w.Morelink = v
	}
	if v, ok := m["tags_as_class"]; ok {
		w.TagsAsClass = v
	}
	if v, ok := m["template"]; ok && v != "" {
		w.Template = v
	}
	if v, ok := m["pagination"]; ok {
		w.Pagination = v == "on"
	}
	return w
}

// WidgetArgs holds the sidebar wrapper arguments.
type WidgetArgs struct {
	BeforeWidget string
	AfterWidget  string
	BeforeTitle  string
	AfterTitle   string
}

// ParseWidgetArgs parses the sidebar args JSON.
func ParseWidgetArgs(argsJSON string) WidgetArgs {
	m := parseJSONObject(argsJSON)
	if m == nil {
		return WidgetArgs{}
	}
	return WidgetArgs{
		BeforeWidget: m["before_widget"],
		AfterWidget:  m["after_widget"],
		BeforeTitle:  m["before_title"],
		AfterTitle:   m["after_title"],
	}
}

// WidgetToParams converts a WidgetInstance to shortcode Params for reuse
// of the rendering logic.
func WidgetToParams(w *WidgetInstance, widgetID string) Params {
	p := DefaultParams("")
	p.ID = w.CategoryID
	p.Orderby = w.Orderby
	p.Order = w.Order
	p.Numberposts = w.Limit
	p.Offset = w.Offset
	p.Exclude = w.Exclude
	p.Excludeposts = w.Excludeposts
	p.Includeposts = w.Includeposts
	p.ThumbnailSize = w.ThumbnailSize
	p.Morelink = w.Morelink
	p.TagsAsClass = w.TagsAsClass
	p.PaginationNext = ">>"
	p.PaginationPrev = "<<"
	p.Instance = widgetID

	if w.ShowDate {
		p.Date = "yes"
	}
	if w.ShowModifiedDate {
		p.DateModified = "yes"
	}
	if w.ShowAuthor {
		p.Author = "yes"
	}
	if w.ShowExcerpt {
		p.Excerpt = "yes"
		p.ExcerptSize = w.ExcerptSize
	}
	if w.ShowCatlink {
		p.Catlink = "yes"
	}
	if w.Thumbnail {
		p.Thumbnail = "yes"
	}
	if w.Pagination {
		p.Pagination = "yes"
	}

	tpl := strings.ToLower(w.Template)
	if tpl == "ul" || tpl == "ol" || tpl == "div" {
		p.Template = tpl
	}

	// Handle categorypage=-1 (current category)
	if w.CategoryID == "-1" {
		p.ID = ""
		p.Categorypage = "yes"
	}

	return p
}
