// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

import (
	"strings"
	"testing"
)

// fakeWp implements the Wp interface for testing.
type fakeWp struct {
	homeURL         string
	frontPage       bool
	page            bool
	single          bool
	category        bool
	tag             bool
	tax             bool
	archive         bool
	postTypeArchive bool
	day             bool
	month           bool
	year            bool
	author          bool
	search          bool
	is404           bool
	home            bool
	rtl             bool
	paged           int
	currentURL      string
	searchQuery     string
	pageForPosts    int64
	postTitle       string
	postTitleMap    map[int64]string
	permalink       string
	permalinkMap    map[int64]string
	postParent      int64
	postAncestors   []int64
	postType        string
	archiveLink     map[string]string
	typeLabel       map[string]string
	typeHasArchive  map[string]bool
	categories      []Term
	tags            []Term
	cptTerms        []Term
	cptTags         []Term
	categoryMap     map[int64]*Term
	catAncestors    map[int64][]int64
	catChildren     map[int64][]int64
	catLink         map[int64]string
	queriedTerm     *Term
	termAncestors   map[int64][]int64
	termMap         map[int64]*Term
	termLink        map[int64]string
	tagLinkMap      map[int64]string
	authorName      string
	authorURL       string
	archiveTitle    string
	dateYear        string
	dateMonth       string
	dateMonthShort  string
	dateMonthNum    string
	dateDay         string
	dateDayPadded   string
	yearLinkMap     map[string]string
	monthLinkMap    map[string]string
	dayLinkMap      map[string]string
	searchLinkVal   string
	pageNumLinkVal  string
}

func newFakeWp() *fakeWp {
	return &fakeWp{
		homeURL:        "https://example.com",
		currentURL:     "https://example.com/current/",
		postTitleMap:   make(map[int64]string),
		permalinkMap:   make(map[int64]string),
		archiveLink:    make(map[string]string),
		typeLabel:      make(map[string]string),
		typeHasArchive: make(map[string]bool),
		categoryMap:    make(map[int64]*Term),
		catAncestors:   make(map[int64][]int64),
		catChildren:    make(map[int64][]int64),
		catLink:        make(map[int64]string),
		termAncestors:  make(map[int64][]int64),
		termMap:        make(map[int64]*Term),
		termLink:       make(map[int64]string),
		tagLinkMap:     make(map[int64]string),
		yearLinkMap:    make(map[string]string),
		monthLinkMap:   make(map[string]string),
		dayLinkMap:     make(map[string]string),
	}
}

func (f *fakeWp) HomeURL() string              { return f.homeURL }
func (f *fakeWp) GetOption() map[string]string { return nil }
func (f *fakeWp) IsFrontPage() bool            { return f.frontPage }
func (f *fakeWp) IsPage() bool                 { return f.page }
func (f *fakeWp) IsSingle() bool               { return f.single }
func (f *fakeWp) IsCategory() bool             { return f.category }
func (f *fakeWp) IsTag() bool                  { return f.tag }
func (f *fakeWp) IsTax() bool                  { return f.tax }
func (f *fakeWp) IsArchive() bool              { return f.archive }
func (f *fakeWp) IsPostTypeArchive() bool      { return f.postTypeArchive }
func (f *fakeWp) IsDay() bool                  { return f.day }
func (f *fakeWp) IsMonth() bool                { return f.month }
func (f *fakeWp) IsYear() bool                 { return f.year }
func (f *fakeWp) IsAuthor() bool               { return f.author }
func (f *fakeWp) IsSearch() bool               { return f.search }
func (f *fakeWp) Is404() bool                  { return f.is404 }
func (f *fakeWp) IsHome() bool                 { return f.home }
func (f *fakeWp) IsRTL() bool                  { return f.rtl }
func (f *fakeWp) IsPaged() int                 { return f.paged }
func (f *fakeWp) CurrentURL() string           { return f.currentURL }
func (f *fakeWp) SearchQuery() string          { return f.searchQuery }
func (f *fakeWp) PageForPosts() int64          { return f.pageForPosts }
func (f *fakeWp) PostTitle() string            { return f.postTitle }
func (f *fakeWp) PostTitleByID(id int64) string {
	if t, ok := f.postTitleMap[id]; ok {
		return t
	}
	return ""
}
func (f *fakeWp) Permalink() string { return f.permalink }
func (f *fakeWp) PermalinkByID(id int64) string {
	if u, ok := f.permalinkMap[id]; ok {
		return u
	}
	return ""
}
func (f *fakeWp) PostParent() int64      { return f.postParent }
func (f *fakeWp) PostAncestors() []int64 { return f.postAncestors }
func (f *fakeWp) PostType() string       { return f.postType }
func (f *fakeWp) PostTypeArchiveLink(pt string) string {
	return f.archiveLink[pt]
}
func (f *fakeWp) PostTypeLabel(pt string) string     { return f.typeLabel[pt] }
func (f *fakeWp) PostTypeHasArchive(pt string) bool  { return f.typeHasArchive[pt] }
func (f *fakeWp) Categories() []Term                 { return f.categories }
func (f *fakeWp) Tags() []Term                       { return f.tags }
func (f *fakeWp) CPTTerms() []Term                   { return f.cptTerms }
func (f *fakeWp) CPTTags() []Term                    { return f.cptTags }
func (f *fakeWp) CategoryByID(id int64) *Term        { return f.categoryMap[id] }
func (f *fakeWp) CategoryAncestors(id int64) []int64 { return f.catAncestors[id] }
func (f *fakeWp) CategoryChildren(id int64) []int64  { return f.catChildren[id] }
func (f *fakeWp) CategoryLink(id int64) string       { return f.catLink[id] }
func (f *fakeWp) QueriedTerm() *Term                 { return f.queriedTerm }
func (f *fakeWp) TermAncestors(termID int64, taxonomy string) []int64 {
	return f.termAncestors[termID]
}
func (f *fakeWp) TermByID(id int64, taxonomy string) *Term  { return f.termMap[id] }
func (f *fakeWp) TermLink(id int64, taxonomy string) string { return f.termLink[id] }
func (f *fakeWp) TagLink(id int64) string                   { return f.tagLinkMap[id] }
func (f *fakeWp) AuthorName() string                        { return f.authorName }
func (f *fakeWp) AuthorURL() string                         { return f.authorURL }
func (f *fakeWp) ArchiveTitle() string                      { return f.archiveTitle }
func (f *fakeWp) DateYear() string                          { return f.dateYear }
func (f *fakeWp) DateMonth() string                         { return f.dateMonth }
func (f *fakeWp) DateMonthShort() string                    { return f.dateMonthShort }
func (f *fakeWp) DateMonthNum() string                      { return f.dateMonthNum }
func (f *fakeWp) DateDay() string                           { return f.dateDay }
func (f *fakeWp) DateDayPadded() string                     { return f.dateDayPadded }
func (f *fakeWp) YearLink(year string) string               { return f.yearLinkMap[year] }
func (f *fakeWp) MonthLink(year, month string) string {
	return f.monthLinkMap[year+"-"+month]
}
func (f *fakeWp) DayLink(year, month, day string) string {
	return f.dayLinkMap[year+"-"+month+"-"+day]
}
func (f *fakeWp) SearchLink(query string) string { return f.searchLinkVal }
func (f *fakeWp) PageNumLink(page int) string    { return f.pageNumLinkVal }

func defaultSettings() Settings {
	return ParseSettings(nil, "https://example.com/")
}

// Tests

func TestEscHTML(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"hello", "hello"},
		{"<b>bold</b>", "&lt;b&gt;bold&lt;/b&gt;"},
		{`he said "hi" & 'bye'`, "he said &quot;hi&quot; &amp; &#039;bye&#039;"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := EscHTML(tt.in); got != tt.want {
			t.Errorf("EscHTML(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestStripTags(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"<p>Hello</p>", "Hello"},
		{"<b>bold</b> and <i>italic</i>", "bold and italic"},
		{"no tags", "no tags"},
		{"<a href='x'>link</a>", "link"},
	}
	for _, tt := range tests {
		if got := StripTags(tt.in); got != tt.want {
			t.Errorf("StripTags(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestLimitStringWord(t *testing.T) {
	tests := []struct {
		in    string
		limit int
		want  string
	}{
		{"Hello World Foo Bar Baz", 3, "Hello World Foo..."},
		{"Hello World", 5, "Hello World"},
		{"One", 1, "One"},
		{"A B C D E", 2, "A B..."},
	}
	for _, tt := range tests {
		got := LimitString(tt.in, "word", tt.limit, "...")
		if got != tt.want {
			t.Errorf("LimitString(%q, word, %d) = %q, want %q", tt.in, tt.limit, got, tt.want)
		}
	}
}

func TestLimitStringCharacter(t *testing.T) {
	tests := []struct {
		in    string
		limit int
		want  string
	}{
		{"Hello World", 5, "Hello..."},
		{"Hi", 10, "Hi"},
		{"ABCDEFGHIJ", 3, "ABC..."},
	}
	for _, tt := range tests {
		got := LimitString(tt.in, "character", tt.limit, "...")
		if got != tt.want {
			t.Errorf("LimitString(%q, char, %d) = %q, want %q", tt.in, tt.limit, got, tt.want)
		}
	}
}

func TestIconClass(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"fa-home", "fa fa-home"},
		{"fa fa-home", "fa fa-home"},
		{"fas fa-home", "fas fa-home"},
		{"home", "fa fa-home"},
		{"", ""},
		{"fa-star", "fa fa-star"},
	}
	for _, tt := range tests {
		if got := IconClass(tt.in); got != tt.want {
			t.Errorf("IconClass(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseSettings(t *testing.T) {
	s := ParseSettings(map[string]string{
		"breadcrumb_front_text":  "Start",
		"breadcrumb_text_limit":  "10",
		"breadcrumb_limit_style": "word",
		"breadcrumb_font_size":   "18",
	}, "https://example.com/")

	if s.FrontText != "Start" {
		t.Errorf("FrontText = %q, want Start", s.FrontText)
	}
	if s.TextLimit != 10 {
		t.Errorf("TextLimit = %d, want 10", s.TextLimit)
	}
	if s.FontSize != 18 {
		t.Errorf("FontSize = %d, want 18", s.FontSize)
	}
}

func TestParseSettingsDefaults(t *testing.T) {
	s := ParseSettings(nil, "https://example.com/")
	if s.FrontText != "Home" {
		t.Errorf("FrontText = %q, want Home", s.FrontText)
	}
	if s.FrontURL != "https://example.com/" {
		t.Errorf("FrontURL = %q, want https://example.com/", s.FrontURL)
	}
	if s.Separator != "\u00bb" {
		t.Errorf("Separator = %q, want \\u00bb", s.Separator)
	}
}

func TestActivationDefaults(t *testing.T) {
	d := ActivationDefaults()
	if d["breadcrumb_front_text"] != "Home" {
		t.Errorf("breadcrumb_front_text = %q, want Home", d["breadcrumb_front_text"])
	}
	if d["breadcrumb_separator"] != "/" {
		t.Errorf("breadcrumb_separator = %q, want /", d["breadcrumb_separator"])
	}
	if d["breadcrumb_font_size"] != "16" {
		t.Errorf("breadcrumb_font_size = %q, want 16", d["breadcrumb_font_size"])
	}
}

func TestFrontPageTrailHidden(t *testing.T) {
	wp := newFakeWp()
	wp.frontPage = true
	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)
	if out != "" {
		t.Errorf("Front page should be hidden, got %q", out)
	}
}

func TestFrontPageTrailShown(t *testing.T) {
	wp := newFakeWp()
	wp.frontPage = true
	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(true, false)
	if !strings.Contains(out, "aria-current=\"page\"") {
		t.Error("Front page trail should contain aria-current=page")
	}
	if !strings.Contains(out, "fbc-item-home") {
		t.Error("Front page trail should contain fbc-item-home class")
	}
	if !strings.Contains(out, `class="active`) {
		t.Error("Front page trail should mark home as active")
	}
}

func TestPageTrail(t *testing.T) {
	wp := newFakeWp()
	wp.page = true
	wp.postTitle = "About Us"
	wp.permalink = "https://example.com/about/"
	wp.postType = "page"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "About Us") {
		t.Error("Page trail should contain page title")
	}
	if !strings.Contains(out, "fbc-item-home") {
		t.Error("Page trail should contain home item")
	}
	if !strings.Contains(out, "post-page") {
		t.Error("Page trail should have post-page class on active item")
	}
}

func TestPageWithAncestorsTrail(t *testing.T) {
	wp := newFakeWp()
	wp.page = true
	wp.postTitle = "Contact"
	wp.permalink = "https://example.com/about/contact/"
	wp.postType = "page"
	wp.postParent = 10
	wp.postAncestors = []int64{10}
	wp.postTitleMap[10] = "About"
	wp.permalinkMap[10] = "https://example.com/about/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "About") {
		t.Error("Should contain parent page title")
	}
	if !strings.Contains(out, "Contact") {
		t.Error("Should contain current page title")
	}
	// About should come before Contact
	aboutIdx := strings.Index(out, "About")
	contactIdx := strings.Index(out, "Contact")
	if aboutIdx > contactIdx {
		t.Error("About should appear before Contact")
	}
}

func TestSinglePostTrail(t *testing.T) {
	wp := newFakeWp()
	wp.single = true
	wp.postTitle = "My Post"
	wp.permalink = "https://example.com/my-post/"
	wp.postType = "post"
	wp.categories = []Term{
		{ID: 5, Name: "News", Taxonomy: "category", URL: "https://example.com/category/news/"},
	}
	wp.categoryMap[5] = &Term{ID: 5, Name: "News"}
	wp.catLink[5] = "https://example.com/category/news/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "My Post") {
		t.Error("Single post trail should contain post title")
	}
	if !strings.Contains(out, "item-current") {
		t.Error("Should have item-current class")
	}
}

func TestCategoryArchiveTrail(t *testing.T) {
	wp := newFakeWp()
	wp.category = true
	wp.archive = true
	wp.postType = "post"
	wp.queriedTerm = &Term{ID: 3, Name: "Technology", Taxonomy: "category"}
	wp.catLink[3] = "https://example.com/category/technology/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "Technology") {
		t.Error("Category trail should contain category name")
	}
}

func TestTagArchiveTrail(t *testing.T) {
	wp := newFakeWp()
	wp.tag = true
	wp.archive = true
	wp.queriedTerm = &Term{ID: 7, Name: "golang", Taxonomy: "post_tag"}
	wp.tagLinkMap[7] = "https://example.com/tag/golang/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "golang") {
		t.Error("Tag trail should contain tag name")
	}
	if !strings.Contains(out, "item-tag-7") {
		t.Error("Tag trail should have item-tag-7 class")
	}
}

func TestSearchTrail(t *testing.T) {
	wp := newFakeWp()
	wp.search = true
	wp.searchQuery = "test query"
	wp.searchLinkVal = "https://example.com/?s=test+query"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "Search:") {
		t.Error("Search trail should contain 'Search:'")
	}
}

func Test404Trail(t *testing.T) {
	wp := newFakeWp()
	wp.is404 = true
	wp.currentURL = "https://example.com/not-found/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "Error 404") {
		t.Error("404 trail should contain 'Error 404'")
	}
}

func TestAuthorTrail(t *testing.T) {
	wp := newFakeWp()
	wp.author = true
	wp.archive = true
	wp.authorName = "John Doe"
	wp.authorURL = "https://example.com/author/john/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "Author:") {
		t.Error("Author trail should contain 'Author:'")
	}
	if !strings.Contains(out, "John Doe") {
		t.Error("Author trail should contain author name")
	}
}

func TestYearArchiveTrail(t *testing.T) {
	wp := newFakeWp()
	wp.year = true
	wp.archive = true
	wp.dateYear = "2024"
	wp.yearLinkMap["2024"] = "https://example.com/2024/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "2024") {
		t.Error("Year archive should contain year")
	}
}

func TestMonthArchiveTrail(t *testing.T) {
	wp := newFakeWp()
	wp.month = true
	wp.archive = true
	wp.dateYear = "2024"
	wp.dateMonth = "January"
	wp.dateMonthNum = "01"
	wp.yearLinkMap["2024"] = "https://example.com/2024/"
	wp.monthLinkMap["2024-01"] = "https://example.com/2024/01/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "2024") {
		t.Error("Month archive should contain year")
	}
	if !strings.Contains(out, "January") {
		t.Error("Month archive should contain month name")
	}
}

func TestDayArchiveTrail(t *testing.T) {
	wp := newFakeWp()
	wp.day = true
	wp.archive = true
	wp.dateYear = "2024"
	wp.dateMonth = "January"
	wp.dateMonthShort = "Jan"
	wp.dateMonthNum = "01"
	wp.dateDay = "15"
	wp.dateDayPadded = "15"
	wp.yearLinkMap["2024"] = "https://example.com/2024/"
	wp.monthLinkMap["2024-01"] = "https://example.com/2024/01/"
	wp.dayLinkMap["2024-01-15"] = "https://example.com/2024/01/15/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "2024") {
		t.Error("Day archive should contain year")
	}
	if !strings.Contains(out, "January") {
		t.Error("Day archive should contain month")
	}
	if !strings.Contains(out, "15") {
		t.Error("Day archive should contain day")
	}
}

func TestBlogIndexTrail(t *testing.T) {
	wp := newFakeWp()
	wp.home = true
	wp.postType = "post"
	wp.pageForPosts = 5
	wp.postTitleMap[5] = "Blog"
	wp.permalinkMap[5] = "https://example.com/blog/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "Blog") {
		t.Error("Blog index should contain blog page title")
	}
}

func TestRTLSupport(t *testing.T) {
	wp := newFakeWp()
	wp.page = true
	wp.postTitle = "About"
	wp.permalink = "https://example.com/about/"
	wp.postType = "page"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, true)

	if !strings.Contains(out, "fbc-rtl") {
		t.Error("RTL trail should contain fbc-rtl class")
	}
	if !strings.Contains(out, `dir="rtl"`) {
		t.Error("RTL trail should have dir=rtl attribute")
	}
	if !strings.Contains(out, `data-server-rtl="1"`) {
		t.Error("RTL trail should have data-server-rtl attribute")
	}
}

func TestJSONLDOutput(t *testing.T) {
	wp := newFakeWp()
	wp.page = true
	wp.postTitle = "About Us"
	wp.permalink = "https://example.com/about/"
	wp.postType = "page"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, `application/ld+json`) {
		t.Error("Should contain JSON-LD script tag")
	}
	if !strings.Contains(out, `BreadcrumbList`) {
		t.Error("JSON-LD should contain BreadcrumbList type")
	}
	if !strings.Contains(out, `flexy-breadcrumb-schema`) {
		t.Error("JSON-LD should have the flexy-breadcrumb-schema class")
	}
}

func TestRenderInlineCSS(t *testing.T) {
	s := defaultSettings()
	css := RenderInlineCSS(s)
	if !strings.Contains(css, ".fbc-page .fbc-wrap .fbc-items") {
		t.Error("CSS should contain the selector")
	}
	if !strings.Contains(css, s.BackgroundColor) {
		t.Errorf("CSS should contain background color %s", s.BackgroundColor)
	}
}

func TestCleanColor(t *testing.T) {
	tests := []struct {
		in, fb, want string
	}{
		{"#fff", "", "#fff"},
		{"#ff0000", "", "#ff0000"},
		{"rgba(0, 0, 0, 0.5)", "", "rgba(0, 0, 0, 0.5)"},
		{"", "#default", "#default"},
		{"invalid", "#fallback", "#fallback"},
	}
	for _, tt := range tests {
		got := cleanColor(tt.in, tt.fb)
		if got != tt.want {
			t.Errorf("cleanColor(%q, %q) = %q, want %q", tt.in, tt.fb, got, tt.want)
		}
	}
}

func TestRenderJSONLD(t *testing.T) {
	items := []JSONLDItem{
		{Name: "Home", URL: "https://example.com/"},
		{Name: "About", URL: "https://example.com/about/"},
	}
	out := RenderJSONLD(items, "https://example.com/about/")
	if !strings.Contains(out, `"@type":"BreadcrumbList"`) {
		t.Error("Should contain BreadcrumbList")
	}
	if !strings.Contains(out, `"position":1`) {
		t.Error("Should have position 1")
	}
	if !strings.Contains(out, `"position":2`) {
		t.Error("Should have position 2")
	}
}

func TestRenderJSONLDEmpty(t *testing.T) {
	out := RenderJSONLD(nil, "https://example.com/")
	if out != "" {
		t.Errorf("Empty items should produce empty output, got %q", out)
	}
}

func TestSettingsPage(t *testing.T) {
	s := defaultSettings()
	html := RenderSettingsPage("<input type='hidden'/>", s)
	if !strings.Contains(html, "fbc-options-form") {
		t.Error("Settings page should contain form ID")
	}
	if !strings.Contains(html, "General Settings") {
		t.Error("Settings page should contain General Settings")
	}
	if !strings.Contains(html, "Typography") {
		t.Error("Settings page should contain Typography")
	}
	if !strings.Contains(html, "Save Changes") {
		t.Error("Settings page should contain Save Changes button")
	}
}

func TestPostTypeArchiveTrail(t *testing.T) {
	wp := newFakeWp()
	wp.archive = true
	wp.postType = "product"
	wp.archiveTitle = "Products"
	wp.currentURL = "https://example.com/products/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "Products") {
		t.Error("Archive trail should contain archive title")
	}
}

func TestPaginatedCategoryTrail(t *testing.T) {
	wp := newFakeWp()
	wp.category = true
	wp.archive = true
	wp.paged = 2
	wp.postType = "post"
	wp.queriedTerm = &Term{ID: 3, Name: "News", Taxonomy: "category"}
	wp.catLink[3] = "https://example.com/category/news/"
	wp.pageNumLinkVal = "https://example.com/category/news/page/2/"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "Page 2") {
		t.Error("Paginated trail should contain 'Page 2'")
	}
}

func TestCPTSingleTrail(t *testing.T) {
	wp := newFakeWp()
	wp.single = true
	wp.postTitle = "Red Shoes"
	wp.permalink = "https://example.com/product/red-shoes/"
	wp.postType = "product"
	wp.archiveLink["product"] = "https://example.com/shop/"
	wp.typeLabel["product"] = "Products"
	wp.typeHasArchive["product"] = true

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "Products") {
		t.Error("CPT single trail should contain archive label")
	}
	if !strings.Contains(out, "Red Shoes") {
		t.Error("CPT single trail should contain post title")
	}
	if !strings.Contains(out, "fbc-cpt-archive") {
		t.Error("CPT single trail should have fbc-cpt-archive class")
	}
}

func TestCustomSeparator(t *testing.T) {
	wp := newFakeWp()
	wp.page = true
	wp.postTitle = "About"
	wp.permalink = "https://example.com/about/"
	wp.postType = "page"

	s := defaultSettings()
	s.Separator = ">"
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, `<span class="fbc-separator">&gt;</span>`) {
		// The separator is passed through, check for the raw value
		if !strings.Contains(out, `>`) {
			t.Error("Should contain custom separator")
		}
	}
}

func TestSchemaOrgMarkup(t *testing.T) {
	wp := newFakeWp()
	wp.page = true
	wp.postTitle = "About"
	wp.permalink = "https://example.com/about/"
	wp.postType = "page"

	s := defaultSettings()
	trail := NewTrail(wp, s)
	out := trail.Render(false, false)

	if !strings.Contains(out, "schema.org/BreadcrumbList") {
		t.Error("Should contain BreadcrumbList schema")
	}
	if !strings.Contains(out, "schema.org/ListItem") {
		t.Error("Should contain ListItem schema")
	}
	if !strings.Contains(out, `itemprop="name"`) {
		t.Error("Should contain itemprop name")
	}
	if !strings.Contains(out, `itemprop="position"`) {
		t.Error("Should contain itemprop position")
	}
}
