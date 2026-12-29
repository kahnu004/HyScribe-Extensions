// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "testing"

func TestDefaultParams(t *testing.T) {
	p := DefaultParams("")
	if p.Dateformat != "F j, Y" {
		t.Errorf("default dateformat = %q, want %q", p.Dateformat, "F j, Y")
	}
	if p.Numberposts != "" {
		t.Errorf("default numberposts = %q, want empty", p.Numberposts)
	}
	if p.ExcerptSize != "55" {
		t.Errorf("default excerpt_size = %q, want %q", p.ExcerptSize, "55")
	}
	if p.ChildCategories != "yes" {
		t.Errorf("default child_categories = %q, want %q", p.ChildCategories, "yes")
	}
}

func TestParseAttsEmpty(t *testing.T) {
	p := ParseAtts("", "")
	if p.ID != "0" {
		t.Errorf("empty atts: id = %q, want %q", p.ID, "0")
	}
}

func TestParseAttsJSON(t *testing.T) {
	p := ParseAtts(`{"id":"5","numberposts":"20","date":"yes"}`, "")
	if p.ID != "5" {
		t.Errorf("id = %q, want %q", p.ID, "5")
	}
	if p.Numberposts != "20" {
		t.Errorf("numberposts = %q, want %q", p.Numberposts, "20")
	}
	if p.Date != "yes" {
		t.Errorf("date = %q, want %q", p.Date, "yes")
	}
}

func TestParseAttsDateformat(t *testing.T) {
	p := ParseAtts(`{"dateformat":"Y-m-d"}`, "d/m/Y")
	if p.Dateformat != "Y-m-d" {
		t.Errorf("dateformat = %q, want %q", p.Dateformat, "Y-m-d")
	}
	// Site default when not overridden
	p2 := ParseAtts(`{}`, "d/m/Y")
	if p2.Dateformat != "d/m/Y" {
		t.Errorf("dateformat = %q, want %q", p2.Dateformat, "d/m/Y")
	}
}

func TestNotEmpty(t *testing.T) {
	if NotEmpty("") {
		t.Error("empty string should not be not-empty")
	}
	if NotEmpty("0") {
		t.Error("'0' should not be not-empty")
	}
	if !NotEmpty("hello") {
		t.Error("'hello' should be not-empty")
	}
	if !NotEmpty("1") {
		t.Error("'1' should be not-empty")
	}
}

func TestAtoi(t *testing.T) {
	tests := []struct {
		in  string
		out int
	}{
		{"0", 0},
		{"10", 10},
		{"-1", -1},
		{"abc", 0},
		{"55", 55},
		{"", 0},
	}
	for _, tc := range tests {
		got := Atoi(tc.in)
		if got != tc.out {
			t.Errorf("Atoi(%q) = %d, want %d", tc.in, got, tc.out)
		}
	}
}

func TestItoa(t *testing.T) {
	tests := []struct {
		in  int
		out string
	}{
		{0, "0"},
		{10, "10"},
		{-5, "-5"},
		{123, "123"},
	}
	for _, tc := range tests {
		got := Itoa(tc.in)
		if got != tc.out {
			t.Errorf("Itoa(%d) = %q, want %q", tc.in, got, tc.out)
		}
	}
}
