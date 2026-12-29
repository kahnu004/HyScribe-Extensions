// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import (
	"strings"
	"testing"
)

func TestRenderListEmpty(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.NoPostsText = "No posts found"
	r := RenderList(nil, &p, nil, 0, 1, "/")
	if !strings.Contains(r.HTML, "No posts found") {
		t.Errorf("expected no posts text: %q", r.HTML)
	}
	if !strings.Contains(r.HTML, "<ul") {
		t.Errorf("expected ul tag: %q", r.HTML)
	}
}

func TestRenderListWithPosts(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	posts := []PostData{
		{ID: 1, Title: "Hello World", Permalink: "/hello/", Status: "publish"},
		{ID: 2, Title: "Second Post", Permalink: "/second/", Status: "publish"},
	}
	r := RenderList(posts, &p, nil, 2, 1, "/")
	if !strings.Contains(r.HTML, "Hello World") {
		t.Errorf("missing post title: %q", r.HTML)
	}
	if !strings.Contains(r.HTML, `href="/hello/"`) {
		t.Errorf("missing permalink: %q", r.HTML)
	}
	if !strings.Contains(r.HTML, "<li>") {
		t.Errorf("missing li tag: %q", r.HTML)
	}
}

func TestRenderListDiv(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.Template = "div"
	posts := []PostData{
		{ID: 1, Title: "Test", Permalink: "/test/", Status: "publish"},
	}
	r := RenderList(posts, &p, nil, 1, 1, "/")
	if !strings.Contains(r.HTML, "<div") {
		t.Errorf("expected div: %q", r.HTML)
	}
	if !strings.Contains(r.HTML, "<p>") {
		t.Errorf("expected p inner tag: %q", r.HTML)
	}
}

func TestRenderListNoTitles(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.NoPostTitles = "yes"
	posts := []PostData{
		{ID: 1, Title: "Should Not Show", Permalink: "/test/", Status: "publish"},
	}
	r := RenderList(posts, &p, nil, 1, 1, "/")
	if strings.Contains(r.HTML, "Should Not Show") {
		t.Errorf("title should not be shown: %q", r.HTML)
	}
}

func TestRenderListWithDate(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.Date = "yes"
	posts := []PostData{
		{ID: 1, Title: "Test", Permalink: "/test/", Status: "publish", FormattedDate: "December 29, 2026"},
	}
	r := RenderList(posts, &p, nil, 1, 1, "/")
	if !strings.Contains(r.HTML, "December 29, 2026") {
		t.Errorf("missing date: %q", r.HTML)
	}
}

func TestRenderListWithAuthor(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.Author = "yes"
	posts := []PostData{
		{ID: 1, Title: "Test", Permalink: "/test/", Status: "publish", AuthorName: "John"},
	}
	r := RenderList(posts, &p, nil, 1, 1, "/")
	if !strings.Contains(r.HTML, "John") {
		t.Errorf("missing author: %q", r.HTML)
	}
}

func TestRenderListWithCatlink(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.Catlink = "yes"
	p.ID = "5"
	cats := []CategoryData{
		{ID: 5, Name: "News", Link: "/category/news/"},
	}
	r := RenderList(nil, &p, cats, 0, 1, "/")
	if !strings.Contains(r.HTML, "News") {
		t.Errorf("missing category name: %q", r.HTML)
	}
	if !strings.Contains(r.HTML, `/category/news/`) {
		t.Errorf("missing category link: %q", r.HTML)
	}
}

func TestRenderListConditionalTitle(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.ConditionalTitle = "Latest Posts"
	posts := []PostData{
		{ID: 1, Title: "Test", Permalink: "/test/", Status: "publish"},
	}
	r := RenderList(posts, &p, nil, 1, 1, "/")
	if !strings.Contains(r.HTML, "Latest Posts") {
		t.Errorf("missing conditional title: %q", r.HTML)
	}
	if !strings.Contains(r.HTML, "<h3>") {
		t.Errorf("conditional title should be in h3: %q", r.HTML)
	}
}

func TestRenderListConditionalTitleNoPostsHidden(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.ConditionalTitle = "Should Not Show"
	r := RenderList(nil, &p, nil, 0, 1, "/")
	if strings.Contains(r.HTML, "Should Not Show") {
		t.Errorf("conditional title should be hidden when no posts: %q", r.HTML)
	}
}

func TestRenderListWithTitleLimit(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.TitleLimit = "5"
	p.LinkTitles = "false"
	posts := []PostData{
		{ID: 1, Title: "Hello World Extra Long Title", Permalink: "/test/", Status: "publish"},
	}
	r := RenderList(posts, &p, nil, 1, 1, "/")
	if !strings.Contains(r.HTML, "&hellip;") {
		t.Errorf("title should be truncated with ellipsis: %q", r.HTML)
	}
}

func TestLimitTitle(t *testing.T) {
	got := limitTitle("Hello World", 5)
	if got != "Hello&hellip;" {
		t.Errorf("limitTitle = %q, want %q", got, "Hello&hellip;")
	}
	got2 := limitTitle("Hi", 5)
	if got2 != "Hi" {
		t.Errorf("short title should not be limited: %q", got2)
	}
}
