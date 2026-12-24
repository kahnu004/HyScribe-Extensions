// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

// Wp abstracts every WordPress host call the plugin makes so the logic is
// testable with a fake implementation and no SDK imports.
type Wp interface {
	// HomeURL returns the site's home URL (home_url).
	HomeURL() string
	// GetOption returns the fbc_settings_options value as a map, or nil.
	GetOption() map[string]string
	// IsFrontPage returns true when the current request is the front page.
	IsFrontPage() bool
	// IsPage returns true when the current request is a page.
	IsPage() bool
	// IsSingle returns true when the current request is a single post.
	IsSingle() bool
	// IsCategory returns true when the current request is a category archive.
	IsCategory() bool
	// IsTag returns true when the current request is a tag archive.
	IsTag() bool
	// IsTax returns true when the current request is a custom taxonomy archive.
	IsTax() bool
	// IsArchive returns true when the current request is any archive.
	IsArchive() bool
	// IsPostTypeArchive returns true when the current request is a CPT archive.
	IsPostTypeArchive() bool
	// IsDay returns true when the current request is a day archive.
	IsDay() bool
	// IsMonth returns true when the current request is a month archive.
	IsMonth() bool
	// IsYear returns true when the current request is a year archive.
	IsYear() bool
	// IsAuthor returns true when the current request is an author archive.
	IsAuthor() bool
	// IsSearch returns true when the current request is a search results page.
	IsSearch() bool
	// Is404 returns true when the current request is a 404 page.
	Is404() bool
	// IsHome returns true when the current request is the blog index.
	IsHome() bool
	// IsRTL returns true when the current locale is RTL.
	IsRTL() bool
	// IsPaged returns the current page number (0 if not paged).
	IsPaged() int

	// CurrentURL returns the current request URL.
	CurrentURL() string
	// SearchQuery returns the current search query string.
	SearchQuery() string
	// PageForPosts returns the page ID set as the blog page (0 if none).
	PageForPosts() int64

	// PostTitle returns the title of the current post/page.
	PostTitle() string
	// PostTitleByID returns the title of a post by ID.
	PostTitleByID(id int64) string
	// Permalink returns the permalink of the current post/page.
	Permalink() string
	// PermalinkByID returns the permalink of a post by ID.
	PermalinkByID(id int64) string
	// PostParent returns the parent post ID (0 if none).
	PostParent() int64
	// PostAncestors returns the ancestor post IDs (parent first, root last).
	PostAncestors() []int64
	// PostType returns the post type of the current context.
	PostType() string

	// PostTypeArchiveLink returns the archive link for a post type.
	PostTypeArchiveLink(pt string) string
	// PostTypeLabel returns the label (plural name) for a post type.
	PostTypeLabel(pt string) string
	// PostTypeHasArchive returns true if the post type has an archive.
	PostTypeHasArchive(pt string) bool

	// Categories returns the categories of the current post, sorted for
	// breadcrumb display (deepest hierarchy first).
	Categories() []Term
	// Tags returns the tags of the current post.
	Tags() []Term
	// CPTTerms returns the first hierarchical taxonomy terms for the current CPT post.
	CPTTerms() []Term
	// CPTTags returns the tag-like taxonomy terms for the current CPT post.
	CPTTags() []Term

	// CategoryByID returns a category term by ID.
	CategoryByID(id int64) *Term
	// CategoryAncestors returns ancestor category IDs (parent first, root last).
	CategoryAncestors(id int64) []int64
	// CategoryChildren returns children category IDs of a parent.
	CategoryChildren(id int64) []int64
	// CategoryLink returns the URL for a category.
	CategoryLink(id int64) string

	// QueriedTerm returns the currently queried taxonomy term (for is_tax, is_category, is_tag).
	QueriedTerm() *Term
	// TermAncestors returns ancestor term IDs for a taxonomy term.
	TermAncestors(termID int64, taxonomy string) []int64
	// TermByID returns a term by ID and taxonomy.
	TermByID(id int64, taxonomy string) *Term
	// TermLink returns the URL for a term.
	TermLink(id int64, taxonomy string) string
	// TagLink returns the URL for a tag.
	TagLink(id int64) string

	// AuthorName returns the display name of the current author.
	AuthorName() string
	// AuthorURL returns the author posts URL.
	AuthorURL() string

	// ArchiveTitle returns the current archive title.
	ArchiveTitle() string

	// DateYear returns the year of the current date context.
	DateYear() string
	// DateMonth returns the full month name.
	DateMonth() string
	// DateMonthShort returns the abbreviated month name.
	DateMonthShort() string
	// DateMonthNum returns the zero-padded month number.
	DateMonthNum() string
	// DateDay returns the day of the month (no leading zero).
	DateDay() string
	// DateDayPadded returns the zero-padded day of the month.
	DateDayPadded() string
	// YearLink returns the URL for a year archive.
	YearLink(year string) string
	// MonthLink returns the URL for a month archive.
	MonthLink(year, month string) string
	// DayLink returns the URL for a day archive.
	DayLink(year, month, day string) string

	// SearchLink returns the URL for a search query.
	SearchLink(query string) string
	// PageNumLink returns the URL for a specific page number.
	PageNumLink(page int) string
}

// Term represents a taxonomy term.
type Term struct {
	ID       int64
	Name     string
	Taxonomy string
	URL      string
	Parent   int64
}
