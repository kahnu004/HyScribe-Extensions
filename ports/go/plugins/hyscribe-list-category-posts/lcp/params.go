// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// Params holds all shortcode parameters with their values.
type Params struct {
	ID                           string
	Name                         string
	Orderby                      string
	Order                        string
	Numberposts                  string
	Date                         string
	DateTag                      string
	DateClass                    string
	Dateformat                   string
	DateModified                 string
	DateModifiedTag              string
	DateModifiedClass            string
	Author                       string
	AuthorPostsLink              string
	AuthorTag                    string
	AuthorClass                  string
	AuthorPosts                  string
	Template                     string
	Excerpt                      string
	ExcerptSize                  string
	ExcerptStrip                 string
	ExcerptOverwrite             string
	ExcerptTag                   string
	ExcerptClass                 string
	Exclude                      string
	Excludeposts                 string
	Includeposts                 string
	Offset                       string
	Tags                         string
	ExcludeTags                  string
	Currenttags                  string
	Content                      string
	ContentTag                   string
	ContentClass                 string
	DisplayID                    string
	Catlink                      string
	Catname                      string
	CatlinkString                string
	CatlinkTag                   string
	CatlinkClass                 string
	PostsTags                    string
	PostsTagsTag                 string
	PostsTagsClass               string
	PostsTagsPrefix              string
	PostsTagsGlue                string
	PostsTagsInner               string
	PostsTaglink                 string
	PostsCats                    string
	PostsCatsTag                 string
	PostsCatsClass               string
	PostsCatsPrefix              string
	PostsCatsGlue                string
	PostsCatsInner               string
	PostsCatlink                 string
	ChildCategories              string
	Comments                     string
	CommentsTag                  string
	CommentsClass                string
	StartingWith                 string
	Thumbnail                    string
	ThumbnailSize                string
	ThumbnailTag                 string
	ThumbnailClass               string
	ForceThumbnail               string
	TitleTag                     string
	TitleClass                   string
	TitleLimit                   string
	PostType                     string
	PostStatus                   string
	PostParent                   string
	PostSuffix                   string
	ShowProtected                string
	Class                        string
	ConditionalTitle             string
	ConditionalTitleTag          string
	ConditionalTitleClass        string
	CustomfieldName              string
	CustomfieldValue             string
	CustomfieldDisplay           string
	CustomfieldDisplayGlue       string
	CustomfieldDisplayName       string
	CustomfieldDisplayNameGlue   string
	CustomfieldDisplaySeparately string
	CustomfieldOrderby           string
	CustomfieldOrderbyType       string
	CustomfieldTag               string
	CustomfieldClass             string
	CustomfieldCompare           string
	Taxonomy                     string
	TaxonomiesAnd                string
	TaxonomiesOr                 string
	Terms                        string
	Currentterms                 string
	Categorypage                 string
	CategoryCount                string
	CategoryDescription          string
	CategoryDescriptionTag       string
	CategoryDescriptionClass     string
	Morelink                     string
	MorelinkClass                string
	MorelinkTag                  string
	PostsMorelink                string
	PostsMorelinkClass           string
	Year                         string
	Monthnum                     string
	Search                       string
	LinkTarget                   string
	Pagination                   string
	PaginationNext               string
	PaginationPrev               string
	PaginationPadding            string
	NoPostsText                  string
	Instance                     string
	NoPostTitles                 string
	LinkTitles                   string
	LinkCurrent                  string
	LinkDates                    string
	After                        string
	AfterYear                    string
	AfterMonth                   string
	AfterDay                     string
	Before                       string
	BeforeYear                   string
	BeforeMonth                  string
	BeforeDay                    string
	TagsAsClass                  string
	PaginationBookmarks          string
	OlOffset                     string
	MainQuery                    string
	KeepOrderbyFilters           string
	IgnoreStickyPosts            string
	CatStickyPosts               string
	MainCatOnly                  string
}

// DefaultParams returns the default shortcode parameters.
// dateformat defaults to the site's date_format option.
func DefaultParams(dateformat string) Params {
	if dateformat == "" {
		dateformat = "F j, Y"
	}
	return Params{
		ID:                           "0",
		Orderby:                      "",
		Order:                        "",
		Numberposts:                  "",
		Date:                         "no",
		Dateformat:                   dateformat,
		DateModified:                 "",
		Author:                       "no",
		AuthorPostsLink:              "no",
		Excerpt:                      "no",
		ExcerptSize:                  "55",
		ExcerptStrip:                 "yes",
		ExcerptOverwrite:             "no",
		Exclude:                      "0",
		Excludeposts:                 "0",
		Includeposts:                 "0",
		Offset:                       "0",
		Content:                      "no",
		DisplayID:                    "no",
		Catlink:                      "no",
		Catname:                      "no",
		PostsTagsPrefix:              " ",
		PostsTagsGlue:                ", ",
		PostsTaglink:                 "no",
		PostsCatsPrefix:              " ",
		PostsCatsGlue:                ", ",
		ChildCategories:              "yes",
		Comments:                     "no",
		Thumbnail:                    "no",
		ThumbnailSize:                "thumbnail",
		TitleLimit:                   "0",
		ShowProtected:                "no",
		CustomfieldDisplayNameGlue:   " : ",
		CustomfieldDisplaySeparately: "no",
		CategoryDescription:          "no",
		PaginationNext:               ">>",
		PaginationPrev:               "<<",
		PaginationPadding:            "5",
		Instance:                     "0",
		NoPostTitles:                 "no",
		LinkTitles:                   "true",
		LinkDates:                    "no",
		TagsAsClass:                  "no",
	}
}

// paramFields maps shortcode attribute names to Params field setters.
var paramFields = map[string]func(*Params, string){
	"id":                             func(p *Params, v string) { p.ID = v },
	"name":                           func(p *Params, v string) { p.Name = v },
	"orderby":                        func(p *Params, v string) { p.Orderby = v },
	"order":                          func(p *Params, v string) { p.Order = v },
	"numberposts":                    func(p *Params, v string) { p.Numberposts = v },
	"date":                           func(p *Params, v string) { p.Date = v },
	"date_tag":                       func(p *Params, v string) { p.DateTag = v },
	"date_class":                     func(p *Params, v string) { p.DateClass = v },
	"dateformat":                     func(p *Params, v string) { p.Dateformat = v },
	"date_modified":                  func(p *Params, v string) { p.DateModified = v },
	"date_modified_tag":              func(p *Params, v string) { p.DateModifiedTag = v },
	"date_modified_class":            func(p *Params, v string) { p.DateModifiedClass = v },
	"author":                         func(p *Params, v string) { p.Author = v },
	"author_posts_link":              func(p *Params, v string) { p.AuthorPostsLink = v },
	"author_tag":                     func(p *Params, v string) { p.AuthorTag = v },
	"author_class":                   func(p *Params, v string) { p.AuthorClass = v },
	"author_posts":                   func(p *Params, v string) { p.AuthorPosts = v },
	"template":                       func(p *Params, v string) { p.Template = v },
	"excerpt":                        func(p *Params, v string) { p.Excerpt = v },
	"excerpt_size":                   func(p *Params, v string) { p.ExcerptSize = v },
	"excerpt_strip":                  func(p *Params, v string) { p.ExcerptStrip = v },
	"excerpt_overwrite":              func(p *Params, v string) { p.ExcerptOverwrite = v },
	"excerpt_tag":                    func(p *Params, v string) { p.ExcerptTag = v },
	"excerpt_class":                  func(p *Params, v string) { p.ExcerptClass = v },
	"exclude":                        func(p *Params, v string) { p.Exclude = v },
	"excludeposts":                   func(p *Params, v string) { p.Excludeposts = v },
	"includeposts":                   func(p *Params, v string) { p.Includeposts = v },
	"offset":                         func(p *Params, v string) { p.Offset = v },
	"tags":                           func(p *Params, v string) { p.Tags = v },
	"exclude_tags":                   func(p *Params, v string) { p.ExcludeTags = v },
	"currenttags":                    func(p *Params, v string) { p.Currenttags = v },
	"content":                        func(p *Params, v string) { p.Content = v },
	"content_tag":                    func(p *Params, v string) { p.ContentTag = v },
	"content_class":                  func(p *Params, v string) { p.ContentClass = v },
	"display_id":                     func(p *Params, v string) { p.DisplayID = v },
	"catlink":                        func(p *Params, v string) { p.Catlink = v },
	"catname":                        func(p *Params, v string) { p.Catname = v },
	"catlink_string":                 func(p *Params, v string) { p.CatlinkString = v },
	"catlink_tag":                    func(p *Params, v string) { p.CatlinkTag = v },
	"catlink_class":                  func(p *Params, v string) { p.CatlinkClass = v },
	"posts_tags":                     func(p *Params, v string) { p.PostsTags = v },
	"posts_tags_tag":                 func(p *Params, v string) { p.PostsTagsTag = v },
	"posts_tags_class":               func(p *Params, v string) { p.PostsTagsClass = v },
	"posts_tags_prefix":              func(p *Params, v string) { p.PostsTagsPrefix = v },
	"posts_tags_glue":                func(p *Params, v string) { p.PostsTagsGlue = v },
	"posts_tags_inner":               func(p *Params, v string) { p.PostsTagsInner = v },
	"posts_taglink":                  func(p *Params, v string) { p.PostsTaglink = v },
	"posts_cats":                     func(p *Params, v string) { p.PostsCats = v },
	"posts_cats_tag":                 func(p *Params, v string) { p.PostsCatsTag = v },
	"posts_cats_class":               func(p *Params, v string) { p.PostsCatsClass = v },
	"posts_cats_prefix":              func(p *Params, v string) { p.PostsCatsPrefix = v },
	"posts_cats_glue":                func(p *Params, v string) { p.PostsCatsGlue = v },
	"posts_cats_inner":               func(p *Params, v string) { p.PostsCatsInner = v },
	"posts_catlink":                  func(p *Params, v string) { p.PostsCatlink = v },
	"child_categories":               func(p *Params, v string) { p.ChildCategories = v },
	"comments":                       func(p *Params, v string) { p.Comments = v },
	"comments_tag":                   func(p *Params, v string) { p.CommentsTag = v },
	"comments_class":                 func(p *Params, v string) { p.CommentsClass = v },
	"starting_with":                  func(p *Params, v string) { p.StartingWith = v },
	"thumbnail":                      func(p *Params, v string) { p.Thumbnail = v },
	"thumbnail_size":                 func(p *Params, v string) { p.ThumbnailSize = v },
	"thumbnail_tag":                  func(p *Params, v string) { p.ThumbnailTag = v },
	"thumbnail_class":                func(p *Params, v string) { p.ThumbnailClass = v },
	"force_thumbnail":                func(p *Params, v string) { p.ForceThumbnail = v },
	"title_tag":                      func(p *Params, v string) { p.TitleTag = v },
	"title_class":                    func(p *Params, v string) { p.TitleClass = v },
	"title_limit":                    func(p *Params, v string) { p.TitleLimit = v },
	"post_type":                      func(p *Params, v string) { p.PostType = v },
	"post_status":                    func(p *Params, v string) { p.PostStatus = v },
	"post_parent":                    func(p *Params, v string) { p.PostParent = v },
	"post_suffix":                    func(p *Params, v string) { p.PostSuffix = v },
	"show_protected":                 func(p *Params, v string) { p.ShowProtected = v },
	"class":                          func(p *Params, v string) { p.Class = v },
	"conditional_title":              func(p *Params, v string) { p.ConditionalTitle = v },
	"conditional_title_tag":          func(p *Params, v string) { p.ConditionalTitleTag = v },
	"conditional_title_class":        func(p *Params, v string) { p.ConditionalTitleClass = v },
	"customfield_name":               func(p *Params, v string) { p.CustomfieldName = v },
	"customfield_value":              func(p *Params, v string) { p.CustomfieldValue = v },
	"customfield_display":            func(p *Params, v string) { p.CustomfieldDisplay = v },
	"customfield_display_glue":       func(p *Params, v string) { p.CustomfieldDisplayGlue = v },
	"customfield_display_name":       func(p *Params, v string) { p.CustomfieldDisplayName = v },
	"customfield_display_name_glue":  func(p *Params, v string) { p.CustomfieldDisplayNameGlue = v },
	"customfield_display_separately": func(p *Params, v string) { p.CustomfieldDisplaySeparately = v },
	"customfield_orderby":            func(p *Params, v string) { p.CustomfieldOrderby = v },
	"customfield_orderby_type":       func(p *Params, v string) { p.CustomfieldOrderbyType = v },
	"customfield_tag":                func(p *Params, v string) { p.CustomfieldTag = v },
	"customfield_class":              func(p *Params, v string) { p.CustomfieldClass = v },
	"customfield_compare":            func(p *Params, v string) { p.CustomfieldCompare = v },
	"taxonomy":                       func(p *Params, v string) { p.Taxonomy = v },
	"taxonomies_and":                 func(p *Params, v string) { p.TaxonomiesAnd = v },
	"taxonomies_or":                  func(p *Params, v string) { p.TaxonomiesOr = v },
	"terms":                          func(p *Params, v string) { p.Terms = v },
	"currentterms":                   func(p *Params, v string) { p.Currentterms = v },
	"categorypage":                   func(p *Params, v string) { p.Categorypage = v },
	"category_count":                 func(p *Params, v string) { p.CategoryCount = v },
	"category_description":           func(p *Params, v string) { p.CategoryDescription = v },
	"category_description_tag":       func(p *Params, v string) { p.CategoryDescriptionTag = v },
	"category_description_class":     func(p *Params, v string) { p.CategoryDescriptionClass = v },
	"morelink":                       func(p *Params, v string) { p.Morelink = v },
	"morelink_class":                 func(p *Params, v string) { p.MorelinkClass = v },
	"morelink_tag":                   func(p *Params, v string) { p.MorelinkTag = v },
	"posts_morelink":                 func(p *Params, v string) { p.PostsMorelink = v },
	"posts_morelink_class":           func(p *Params, v string) { p.PostsMorelinkClass = v },
	"year":                           func(p *Params, v string) { p.Year = v },
	"monthnum":                       func(p *Params, v string) { p.Monthnum = v },
	"search":                         func(p *Params, v string) { p.Search = v },
	"link_target":                    func(p *Params, v string) { p.LinkTarget = v },
	"pagination":                     func(p *Params, v string) { p.Pagination = v },
	"pagination_next":                func(p *Params, v string) { p.PaginationNext = v },
	"pagination_prev":                func(p *Params, v string) { p.PaginationPrev = v },
	"pagination_padding":             func(p *Params, v string) { p.PaginationPadding = v },
	"no_posts_text":                  func(p *Params, v string) { p.NoPostsText = v },
	"instance":                       func(p *Params, v string) { p.Instance = v },
	"no_post_titles":                 func(p *Params, v string) { p.NoPostTitles = v },
	"link_titles":                    func(p *Params, v string) { p.LinkTitles = v },
	"link_current":                   func(p *Params, v string) { p.LinkCurrent = v },
	"link_dates":                     func(p *Params, v string) { p.LinkDates = v },
	"after":                          func(p *Params, v string) { p.After = v },
	"after_year":                     func(p *Params, v string) { p.AfterYear = v },
	"after_month":                    func(p *Params, v string) { p.AfterMonth = v },
	"after_day":                      func(p *Params, v string) { p.AfterDay = v },
	"before":                         func(p *Params, v string) { p.Before = v },
	"before_year":                    func(p *Params, v string) { p.BeforeYear = v },
	"before_month":                   func(p *Params, v string) { p.BeforeMonth = v },
	"before_day":                     func(p *Params, v string) { p.BeforeDay = v },
	"tags_as_class":                  func(p *Params, v string) { p.TagsAsClass = v },
	"pagination_bookmarks":           func(p *Params, v string) { p.PaginationBookmarks = v },
	"ol_offset":                      func(p *Params, v string) { p.OlOffset = v },
	"main_query":                     func(p *Params, v string) { p.MainQuery = v },
	"keep_orderby_filters":           func(p *Params, v string) { p.KeepOrderbyFilters = v },
	"ignore_sticky_posts":            func(p *Params, v string) { p.IgnoreStickyPosts = v },
	"cat_sticky_posts":               func(p *Params, v string) { p.CatStickyPosts = v },
	"main_cat_only":                  func(p *Params, v string) { p.MainCatOnly = v },
}

// ParseAtts parses the shortcode attributes JSON from the host and merges
// them with the defaults. The host sends attributes as a JSON object.
func ParseAtts(attsJSON, dateformat string) Params {
	p := DefaultParams(dateformat)
	if attsJSON == "" {
		return p
	}
	m := parseJSONObject(attsJSON)
	if m == nil {
		return p
	}
	for k, v := range m {
		if setter, ok := paramFields[strings.ToLower(k)]; ok {
			setter(&p, v)
		}
	}
	return p
}

// NotEmpty checks if a parameter is set and meaningful (not empty, not "0").
func NotEmpty(v string) bool {
	return v != "" && v != "0"
}

// Atoi converts a string to int, 0 on failure.
func Atoi(s string) int {
	n := 0
	neg := false
	i := 0
	if i < len(s) && s[i] == '-' {
		neg = true
		i++
	}
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			break
		}
		n = n*10 + int(s[i]-'0')
	}
	if neg {
		return -n
	}
	return n
}

// Itoa converts an int to string.
func Itoa(n int) string {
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
