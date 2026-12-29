// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import (
	"strings"
	"testing"
)

func TestBuildQueryArgsBasic(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "10"
	p.ID = "5"
	args := BuildQueryArgs(&p, "", "")
	if !strings.Contains(args, `"numberposts":10`) {
		t.Errorf("missing numberposts: %s", args)
	}
	if !strings.Contains(args, `"cat":"5"`) {
		t.Errorf("missing cat: %s", args)
	}
	if !strings.Contains(args, `"posts_per_page":10`) {
		t.Errorf("missing posts_per_page: %s", args)
	}
}

func TestBuildQueryArgsCatAnd(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "5"
	p.ID = "1+2+3"
	args := BuildQueryArgs(&p, "", "")
	if !strings.Contains(args, `"category__and":[1,2,3]`) {
		t.Errorf("expected category__and: %s", args)
	}
}

func TestBuildQueryArgsCatNoChild(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "5"
	p.ID = "1,2"
	p.ChildCategories = "no"
	args := BuildQueryArgs(&p, "", "")
	if !strings.Contains(args, `"category__in":[1,2]`) {
		t.Errorf("expected category__in: %s", args)
	}
}

func TestBuildQueryArgsOrder(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "5"
	p.Orderby = "title"
	p.Order = "ASC"
	args := BuildQueryArgs(&p, "", "")
	if !strings.Contains(args, `"orderby":"title"`) {
		t.Errorf("missing orderby: %s", args)
	}
	if !strings.Contains(args, `"order":"ASC"`) {
		t.Errorf("missing order: %s", args)
	}
}

func TestBuildQueryArgsOptionFallback(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "5"
	args := BuildQueryArgs(&p, "date", "DESC")
	if !strings.Contains(args, `"orderby":"date"`) {
		t.Errorf("missing option orderby: %s", args)
	}
	if !strings.Contains(args, `"order":"DESC"`) {
		t.Errorf("missing option order: %s", args)
	}
}

func TestBuildQueryArgsExclude(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "5"
	p.Excludeposts = "10,20,30"
	args := BuildQueryArgs(&p, "", "")
	if !strings.Contains(args, `"post__not_in":[10,20,30]`) {
		t.Errorf("expected post__not_in: %s", args)
	}
}

func TestBuildQueryArgsTags(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "5"
	p.Tags = "news"
	args := BuildQueryArgs(&p, "", "")
	if !strings.Contains(args, `"tag":"news"`) {
		t.Errorf("expected tag: %s", args)
	}
}

func TestBuildQueryArgsSearch(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "5"
	p.Search = "hello"
	args := BuildQueryArgs(&p, "", "")
	if !strings.Contains(args, `"s":"hello"`) {
		t.Errorf("expected search: %s", args)
	}
}

func TestBuildQueryArgsDateQuery(t *testing.T) {
	p := DefaultParams("")
	p.Numberposts = "5"
	p.AfterYear = "2024"
	p.AfterMonth = "1"
	args := BuildQueryArgs(&p, "", "")
	if !strings.Contains(args, `"date_query":{`) {
		t.Errorf("expected date_query: %s", args)
	}
	if !strings.Contains(args, `"year":"2024"`) {
		t.Errorf("expected year in date_query: %s", args)
	}
}

func TestConvertCompare(t *testing.T) {
	tests := []struct{ in, want string }{
		{"greaterthan", ">"},
		{"lessthan", "<"},
		{"equals", "="},
		{"not_equals", "!="},
		{"not_exists", "NOT EXISTS"},
		{"LIKE", "LIKE"},
	}
	for _, tc := range tests {
		got := convertCompare(tc.in)
		if got != tc.want {
			t.Errorf("convertCompare(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
