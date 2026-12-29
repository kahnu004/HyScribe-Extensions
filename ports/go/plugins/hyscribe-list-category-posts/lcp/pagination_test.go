// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import (
	"strings"
	"testing"
)

func TestShowPagination(t *testing.T) {
	if !ShowPagination("yes", "") {
		t.Error("pagination=yes should show")
	}
	if !ShowPagination("true", "") {
		t.Error("pagination=true should show")
	}
	if ShowPagination("no", "") {
		t.Error("pagination=no should not show")
	}
	if ShowPagination("false", "") {
		t.Error("pagination=false should not show")
	}
	if !ShowPagination("", "true") {
		t.Error("option=true should show when param empty")
	}
	if ShowPagination("false", "true") {
		t.Error("param=false should override option=true")
	}
}

func TestRenderPaginationSinglePage(t *testing.T) {
	p := DefaultParams("")
	p.Pagination = "yes"
	p.Numberposts = "10"
	got := RenderPagination(&p, 5, 10, 1, "/")
	if got != "" {
		t.Errorf("single page should not render pagination: %q", got)
	}
}

func TestRenderPaginationMultiPage(t *testing.T) {
	p := DefaultParams("")
	p.Pagination = "yes"
	p.Numberposts = "10"
	got := RenderPagination(&p, 25, 10, 1, "/page/")
	if !strings.Contains(got, "lcp_paginator") {
		t.Errorf("missing paginator class: %q", got)
	}
	if !strings.Contains(got, "lcp_currentpage") {
		t.Errorf("missing current page: %q", got)
	}
	if !strings.Contains(got, "&gt;&gt;") {
		t.Errorf("missing next link: %q", got)
	}
}

func TestRenderPaginationMiddlePage(t *testing.T) {
	p := DefaultParams("")
	p.Pagination = "yes"
	p.Numberposts = "10"
	got := RenderPagination(&p, 100, 10, 5, "/page/")
	if !strings.Contains(got, "&lt;&lt;") {
		t.Errorf("missing prev link on middle page: %q", got)
	}
	if !strings.Contains(got, "&gt;&gt;") {
		t.Errorf("missing next link on middle page: %q", got)
	}
}
