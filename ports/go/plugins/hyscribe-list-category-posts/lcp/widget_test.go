// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "testing"

func TestParseWidgetInstanceDefaults(t *testing.T) {
	w := ParseWidgetInstance("{}")
	if w.Limit != "5" {
		t.Errorf("default limit = %q, want %q", w.Limit, "5")
	}
	if w.Orderby != "date" {
		t.Errorf("default orderby = %q, want %q", w.Orderby, "date")
	}
	if w.ThumbnailSize != "thumbnail" {
		t.Errorf("default thumbnail_size = %q, want %q", w.ThumbnailSize, "thumbnail")
	}
}

func TestParseWidgetInstanceFull(t *testing.T) {
	w := ParseWidgetInstance(`{"title":"My Widget","categoryid":"3","limit":"10","orderby":"title","order":"asc","show_date":"on","show_author":"on","thumbnail":"on","pagination":"on"}`)
	if w.Title != "My Widget" {
		t.Errorf("title = %q, want %q", w.Title, "My Widget")
	}
	if w.CategoryID != "3" {
		t.Errorf("categoryid = %q, want %q", w.CategoryID, "3")
	}
	if w.Limit != "10" {
		t.Errorf("limit = %q, want %q", w.Limit, "10")
	}
	if !w.ShowDate {
		t.Error("show_date should be true")
	}
	if !w.ShowAuthor {
		t.Error("show_author should be true")
	}
	if !w.Thumbnail {
		t.Error("thumbnail should be true")
	}
	if !w.Pagination {
		t.Error("pagination should be true")
	}
}

func TestWidgetToParams(t *testing.T) {
	w := &WidgetInstance{
		CategoryID: "5",
		Limit:      "10",
		Orderby:    "title",
		Order:      "asc",
		ShowDate:   true,
		ShowAuthor: true,
	}
	p := WidgetToParams(w, "widget-1")
	if p.ID != "5" {
		t.Errorf("ID = %q, want %q", p.ID, "5")
	}
	if p.Numberposts != "10" {
		t.Errorf("Numberposts = %q, want %q", p.Numberposts, "10")
	}
	if p.Date != "yes" {
		t.Errorf("Date = %q, want %q", p.Date, "yes")
	}
	if p.Author != "yes" {
		t.Errorf("Author = %q, want %q", p.Author, "yes")
	}
}

func TestWidgetToParamsCurrentCategory(t *testing.T) {
	w := &WidgetInstance{CategoryID: "-1"}
	p := WidgetToParams(w, "")
	if p.ID != "" {
		t.Errorf("ID = %q, want empty", p.ID)
	}
	if p.Categorypage != "yes" {
		t.Errorf("Categorypage = %q, want %q", p.Categorypage, "yes")
	}
}

func TestParseWidgetArgs(t *testing.T) {
	a := ParseWidgetArgs(`{"before_widget":"<div>","after_widget":"</div>","before_title":"<h2>","after_title":"</h2>"}`)
	if a.BeforeWidget != "<div>" {
		t.Errorf("before_widget = %q", a.BeforeWidget)
	}
	if a.AfterWidget != "</div>" {
		t.Errorf("after_widget = %q", a.AfterWidget)
	}
	if a.BeforeTitle != "<h2>" {
		t.Errorf("before_title = %q", a.BeforeTitle)
	}
}
