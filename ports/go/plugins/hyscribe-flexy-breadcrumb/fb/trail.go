// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

import "strings"

// Trail builds the complete breadcrumb HTML for a request, matching the
// original Flexy Breadcrumb 1.3.2 output exactly.
type Trail struct {
	wp       Wp
	settings Settings
	items    []JSONLDItem // accumulated for JSON-LD
}

// NewTrail creates a Trail with the given WordPress host and settings.
func NewTrail(wp Wp, s Settings) *Trail {
	return &Trail{wp: wp, settings: s}
}

// schemaURL is the Schema.org ListItem type URL.
const schemaURL = "https://schema.org/ListItem"

func (t *Trail) addJSONLD(name, url string) {
	clean := StripTags(name)
	if strings.TrimSpace(clean) != "" {
		t.items = append(t.items, JSONLDItem{Name: clean, URL: url})
	}
}

func (t *Trail) limit(s string) string {
	return LimitString(s, t.settings.LimitStyle, t.settings.TextLimit, t.settings.EndText)
}

func (t *Trail) separator() string {
	return `<li class="fbc-separator-item" aria-hidden="true"><span class="fbc-separator">` +
		t.settings.Separator + `</span></li>`
}

// Render produces the full breadcrumb HTML for the [flexy_breadcrumb] shortcode.
// The showOnFront and isRTL parameters come from shortcode attributes and
// settings combined.
func (t *Trail) Render(showOnFront, isRTL bool) string {
	wp := t.wp

	// If on the front page and display is not enabled, return empty
	if wp.IsFrontPage() && !showOnFront {
		return ""
	}

	navClasses := "fbc fbc-page"
	if isRTL {
		navClasses += " fbc-rtl"
	}

	var b strings.Builder
	b.WriteString("<!-- Flexy Breadcrumb -->\n")
	b.WriteString(`<nav class="` + EscAttr(navClasses) + `"`)
	if isRTL {
		b.WriteString(` dir="rtl" data-server-rtl="1"`)
	}
	b.WriteString(` aria-label="Breadcrumbs">` + "\n")
	b.WriteString("\n<!-- Breadcrumb wrapper -->\n")
	b.WriteString(`<div class="fbc-wrap">` + "\n")
	b.WriteString("\n<!-- Ordered list-->\n")
	b.WriteString(`<ol class="fbc-items" itemscope itemtype="` + EscURL("https://schema.org/BreadcrumbList") + `">` + "\n")

	// Build the trail items
	if wp.IsFrontPage() {
		b.WriteString(t.frontPageTrail())
	} else {
		b.WriteString(t.homeTemplate())
		b.WriteString(t.contextTrail())
	}

	b.WriteString("</ol>\n")

	// JSON-LD
	b.WriteString(RenderJSONLD(t.items, wp.CurrentURL()))

	b.WriteString(`<div class="clearfix"></div>` + "\n")
	b.WriteString("</div>\n")
	b.WriteString("</nav>\n")

	return b.String()
}

// frontPageTrail renders the home breadcrumb as the active (current) item.
func (t *Trail) frontPageTrail() string {
	homeLabel := t.settings.FrontText
	if homeLabel == "" {
		homeLabel = "Home"
	}
	homeURL := t.settings.FrontURL
	iconClass := IconClass(t.settings.HomeIcon)

	t.addJSONLD(homeLabel, homeURL)

	var b strings.Builder
	b.WriteString(`<li class="active fbc-item fbc-item-home" aria-current="page" itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
	b.WriteString(`<span itemprop="name" title="` + EscAttr(homeLabel) + `">`)
	if iconClass != "" {
		b.WriteString(`<i class="` + EscAttr(iconClass) + `" aria-hidden="true"></i>`)
	}
	b.WriteString(EscHTML(homeLabel))
	b.WriteString(`</span>`)
	b.WriteString(`<meta itemprop="item" content="` + EscURL(homeURL) + `" />`)
	b.WriteString(`<meta itemprop="position" content="1" />`)
	b.WriteString("</li>\n")
	return b.String()
}

// homeTemplate renders the Home breadcrumb item with separator.
func (t *Trail) homeTemplate() string {
	homeLabel := t.settings.FrontText
	if homeLabel == "" {
		homeLabel = "Home"
	}
	homeURL := t.settings.FrontURL
	iconClass := IconClass(t.settings.HomeIcon)

	if homeLabel == "" && iconClass == "" {
		return ""
	}

	t.addJSONLD(homeLabel, homeURL)

	var b strings.Builder
	b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `" class="fbc-item fbc-item-home">`)
	b.WriteString(`<a itemprop="item" href="` + EscURL(homeURL) + `" title="` + EscAttr(homeLabel) + `">`)
	if iconClass != "" {
		b.WriteString(`<i class="` + EscAttr(iconClass) + `" aria-hidden="true"></i>`)
	}
	b.WriteString(`<span itemprop="name">` + EscHTML(homeLabel) + `</span>`)
	b.WriteString(`</a>`)
	b.WriteString(`<meta itemprop="position" content="1" />`)
	b.WriteString("</li>")
	b.WriteString(t.separator())
	return b.String()
}

// contextTrail renders the breadcrumb items after Home, based on context.
func (t *Trail) contextTrail() string {
	wp := t.wp

	switch {
	case wp.IsPage():
		return t.pageTrail()
	case wp.IsTax() && !wp.IsCategory() && !wp.IsTag():
		return t.cptTermsTrail()
	case wp.IsArchive() && !wp.IsTax() && !wp.IsCategory() && !wp.IsTag() &&
		!wp.IsMonth() && !wp.IsYear() && !wp.IsDay() && !wp.IsAuthor():
		return t.postArchiveTrail()
	case wp.IsSingle():
		return t.postDetailTrail()
	case wp.IsCategory():
		return t.categoryTrail()
	case wp.IsTag():
		return t.tagTrail()
	case wp.IsDay():
		return t.dayArchiveTrail()
	case wp.IsMonth():
		return t.monthlyArchiveTrail()
	case wp.IsYear():
		return t.yearlyArchiveTrail()
	case wp.IsAuthor():
		return t.authorPageTrail()
	case wp.IsSearch():
		return t.searchPageTrail()
	case wp.Is404():
		return t.trail404()
	case wp.IsHome() && !wp.IsFrontPage():
		return t.pagePostTrail()
	}
	return ""
}

// listItem renders a linked breadcrumb item with microdata.
func (t *Trail) listItem(title, url string, pos int, classes string) string {
	trimmed := t.limit(title)
	var b strings.Builder
	cls := ""
	if classes != "" {
		cls = ` class="` + classes + `"`
	}
	b.WriteString(`<li` + cls + ` itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
	b.WriteString(`<a itemprop="item" href="` + EscURL(url) + `" title="` + EscAttr(title) + `">`)
	b.WriteString(`<span itemprop="name">` + EscHTML(trimmed) + `</span>`)
	b.WriteString(`</a>`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(pos) + `" />`)
	b.WriteString("</li>")
	return b.String()
}

// activeItem renders the current (active) breadcrumb item.
func (t *Trail) activeItem(title, url string, pos int, classes string) string {
	trimmed := t.limit(title)
	cls := "active"
	if classes != "" {
		cls += " " + classes
	}
	var b strings.Builder
	b.WriteString(`<li class="` + cls + `" aria-current="page" itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
	b.WriteString(`<span itemprop="name" title="` + EscAttr(title) + `">` + EscHTML(trimmed) + `</span>`)
	b.WriteString(`<meta itemprop="item" content="` + EscURL(url) + `" />`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(pos) + `" />`)
	b.WriteString("</li>")
	return b.String()
}

// linkedItem renders a linked breadcrumb without title attr (for paged contexts).
func (t *Trail) linkedItem(title, url string, pos int, classes string) string {
	trimmed := t.limit(title)
	cls := ""
	if classes != "" {
		cls = ` class="` + classes + `"`
	}
	var b strings.Builder
	b.WriteString(`<li` + cls + ` itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
	b.WriteString(`<a itemprop="item" href="` + EscURL(url) + `">`)
	b.WriteString(`<span itemprop="name">` + EscHTML(trimmed) + `</span>`)
	b.WriteString(`</a>`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(pos) + `" />`)
	b.WriteString("</li>")
	return b.String()
}

// activeNoTitle renders an active item without title attr.
func (t *Trail) activeNoTitle(text, url string, pos int, classes string) string {
	cls := "active"
	if classes != "" {
		cls += " " + classes
	}
	var b strings.Builder
	b.WriteString(`<li class="` + cls + `" aria-current="page" itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
	b.WriteString(`<span itemprop="name">` + EscHTML(text) + `</span>`)
	b.WriteString(`<meta itemprop="item" content="` + EscURL(url) + `" />`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(pos) + `" />`)
	b.WriteString("</li>")
	return b.String()
}

// paginationTrail renders the "Page N" breadcrumb for paged archives.
func (t *Trail) paginationTrail(pos int) string {
	wp := t.wp
	paged := wp.IsPaged()
	if paged <= 1 {
		paged = 1
	}
	pageLabel := "Page " + itoa(paged)
	pageURL := wp.PageNumLink(paged)
	t.addJSONLD(pageLabel, pageURL)

	p := pos
	if p <= 0 {
		p = paged
		if p < 2 {
			p = 2
		}
	}

	var b strings.Builder
	b.WriteString(t.separator())
	b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `" class="active item-current-page" aria-current="page">`)
	b.WriteString(`<span itemprop="name">` + EscHTML(pageLabel) + `</span>`)
	b.WriteString(`<meta itemprop="item" content="` + EscURL(pageURL) + `" />`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(p) + `">`)
	b.WriteString("</li>")
	return b.String()
}

// blogLink renders the blog page breadcrumb item if page_for_posts is set.
// Returns the HTML and the incremented counter.
func (t *Trail) blogLink(counter int) (string, int) {
	postID := t.wp.PageForPosts()
	if postID <= 0 {
		return "", counter
	}
	title := StripTags(t.wp.PostTitleByID(postID))
	if title == "" {
		return "", counter
	}
	url := t.wp.PermalinkByID(postID)
	t.addJSONLD(title, url)
	html := t.listItem(title, url, counter, "")
	return html + t.separator(), counter + 1
}

// pageTrail renders the breadcrumb for a WordPress page.
func (t *Trail) pageTrail() string {
	wp := t.wp
	counter := 2
	var b strings.Builder

	// Parent page ancestors
	ancestors := wp.PostAncestors()
	if len(ancestors) > 0 {
		// Reverse to show top-level first
		reversed := make([]int64, len(ancestors))
		for i, id := range ancestors {
			reversed[len(ancestors)-1-i] = id
		}
		for _, id := range reversed {
			title := StripTags(wp.PostTitleByID(id))
			url := wp.PermalinkByID(id)
			t.addJSONLD(title, url)
			b.WriteString(t.listItem(title, url, counter, ""))
			b.WriteString(t.separator())
			counter++
		}
	}

	currentTitle := StripTags(wp.PostTitle())
	currentURL := wp.Permalink()
	t.addJSONLD(currentTitle, currentURL)

	paged := wp.IsPaged()
	if paged > 1 {
		b.WriteString(t.listItem(currentTitle, currentURL, counter, ""))
		b.WriteString(t.paginationTrail(counter + 1))
	} else {
		b.WriteString(t.activeItem(currentTitle, currentURL, counter, "post-page"))
	}
	return b.String()
}

// cptTermsTrail renders the breadcrumb for custom taxonomy archive pages.
func (t *Trail) cptTermsTrail() string {
	wp := t.wp
	counter := 2
	var b strings.Builder

	postType := wp.PostType()
	if postType == "post" {
		return ""
	}

	// CPT archive link
	archiveLink := wp.PostTypeArchiveLink(postType)
	if archiveLink != "" && wp.PostTypeHasArchive(postType) {
		label := StripTags(wp.PostTypeLabel(postType))
		t.addJSONLD(label, archiveLink)
		b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
		b.WriteString(`<a itemprop="item" class="fbc-cpt-archive" href="` + EscURL(archiveLink) + `" title="` + EscAttr(label) + `">`)
		b.WriteString(`<span itemprop="name">` + EscHTML(t.limit(label)) + `</span>`)
		b.WriteString(`</a><meta itemprop="position" content="` + itoa(counter) + `" /></li>`)
		b.WriteString(t.separator())
		counter++
	}

	// Queried term and its ancestors
	term := wp.QueriedTerm()
	if term != nil {
		ancestors := wp.TermAncestors(term.ID, term.Taxonomy)
		if len(ancestors) > 0 {
			reversed := make([]int64, len(ancestors))
			for i, id := range ancestors {
				reversed[len(ancestors)-1-i] = id
			}
			for _, id := range reversed {
				at := wp.TermByID(id, term.Taxonomy)
				if at != nil {
					termName := StripTags(at.Name)
					termLink := wp.TermLink(id, term.Taxonomy)
					t.addJSONLD(termName, termLink)
					b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
					b.WriteString(`<a itemprop="item" class="fbc-cpt-term" href="` + EscURL(termLink) + `" title="` + EscAttr(termName) + `">`)
					b.WriteString(`<span itemprop="name">` + EscHTML(t.limit(termName)) + `</span>`)
					b.WriteString(`</a><meta itemprop="position" content="` + itoa(counter) + `" /></li>`)
					b.WriteString(t.separator())
					counter++
				}
			}
		}

		currentName := StripTags(term.Name)
		currentURL := wp.CurrentURL()
		t.addJSONLD(currentName, currentURL)

		paged := wp.IsPaged()
		if paged > 1 {
			b.WriteString(t.linkedItem(currentName, currentURL, counter, "item-current item-archive"))
			b.WriteString(t.paginationTrail(counter + 1))
		} else {
			b.WriteString(t.activeItem(currentName, currentURL, counter, "item-current item-archive"))
		}
	}
	return b.String()
}

// postArchiveTrail renders the breadcrumb for post type archive pages.
func (t *Trail) postArchiveTrail() string {
	wp := t.wp
	counter := 2
	var b strings.Builder

	// Blog link for posts
	postType := wp.PostType()
	if postType == "post" {
		html, c := t.blogLink(counter)
		b.WriteString(html)
		counter = c
	}

	archiveTitle := StripTags(wp.ArchiveTitle())
	currentURL := wp.CurrentURL()
	t.addJSONLD(archiveTitle, currentURL)

	paged := wp.IsPaged()
	if paged > 1 {
		b.WriteString(t.linkedItem(archiveTitle, currentURL, counter, "item-current item-archive"))
		b.WriteString(t.paginationTrail(counter + 1))
	} else {
		b.WriteString(t.activeNoTitle(archiveTitle, currentURL, counter, "item-current item-archive"))
	}
	return b.String()
}

// postDetailTrail renders the breadcrumb for single post/CPT pages.
func (t *Trail) postDetailTrail() string {
	wp := t.wp
	counter := 2
	var b strings.Builder

	postType := wp.PostType()

	if postType != "post" {
		// CPT: archive link
		archiveLink := wp.PostTypeArchiveLink(postType)
		if archiveLink != "" && wp.PostTypeHasArchive(postType) {
			label := StripTags(wp.PostTypeLabel(postType))
			t.addJSONLD(label, archiveLink)
			b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
			b.WriteString(`<a itemprop="item" class="fbc-cpt-archive" href="` + EscURL(archiveLink) + `" title="` + EscAttr(label) + `">`)
			b.WriteString(`<span itemprop="name">` + EscHTML(t.limit(label)) + `</span>`)
			b.WriteString(`</a><meta itemprop="position" content="` + itoa(counter) + `" /></li>`)
			b.WriteString(t.separator())
			counter++
		}

		// CPT hierarchy
		b.WriteString(t.cptHierarchy(&counter))

		// Current post
		currentTitle := StripTags(wp.PostTitle())
		currentURL := wp.Permalink()
		t.addJSONLD(currentTitle, currentURL)
		b.WriteString(t.activeItem(currentTitle, currentURL, counter, "item-current"))
	} else {
		// Regular post: blog link
		html, c := t.blogLink(counter)
		b.WriteString(html)
		counter = c

		// Post hierarchy
		b.WriteString(t.postHierarchy(&counter))

		// Current post
		currentTitle := StripTags(wp.PostTitle())
		currentURL := wp.Permalink()
		t.addJSONLD(currentTitle, currentURL)
		b.WriteString(t.activeItem(currentTitle, currentURL, counter, "item-current"))
	}

	return b.String()
}

// cptHierarchy renders the CPT-specific hierarchy items (category, date, or tags).
func (t *Trail) cptHierarchy(counter *int) string {
	var b strings.Builder
	sep := t.separator()

	switch t.settings.Hierarchy {
	case "post-category":
		terms := t.wp.CPTTerms()
		if len(terms) > 0 {
			// Find child with parent, or use first
			var parent *Term
			var child *Term
			for i := range terms {
				if terms[i].Parent != 0 {
					child = &terms[i]
					break
				}
			}
			if child == nil && len(terms) > 0 {
				child = &terms[0]
			}
			if child != nil && child.Parent != 0 {
				pt := t.wp.TermByID(child.Parent, child.Taxonomy)
				if pt != nil {
					parent = pt
				}
			}
			if parent != nil {
				parentName := StripTags(parent.Name)
				parentLink := t.wp.TermLink(parent.ID, parent.Taxonomy)
				t.addJSONLD(parentName, parentLink)
				b.WriteString(t.listItem(parentName, parentLink, *counter, ""))
				b.WriteString(sep)
				*counter++
			}
			if child != nil {
				childName := StripTags(child.Name)
				childLink := t.wp.TermLink(child.ID, child.Taxonomy)
				t.addJSONLD(childName, childLink)
				b.WriteString(t.listItem(childName, childLink, *counter, ""))
				b.WriteString(sep)
				*counter++
			}
		}
	case "post-date":
		b.WriteString(t.dayArchiveTemplate(counter))
		b.WriteString(sep)
	case "post-tags":
		tags := t.wp.CPTTags()
		if len(tags) > 0 {
			b.WriteString(t.renderTagLinks(tags, counter))
			b.WriteString(sep)
		}
	}
	return b.String()
}

// postHierarchy renders the post-specific hierarchy items.
func (t *Trail) postHierarchy(counter *int) string {
	var b strings.Builder
	sep := t.separator()

	switch t.settings.Hierarchy {
	case "post-category":
		cats := t.wp.Categories()
		if len(cats) > 0 {
			b.WriteString(t.renderCategoryHierarchy(cats, counter))
		}
	case "post-date":
		b.WriteString(t.dayArchiveTemplate(counter))
		b.WriteString(sep)
	case "post-tags":
		tags := t.wp.Tags()
		if len(tags) > 0 {
			b.WriteString(t.renderTagLinks(tags, counter))
			b.WriteString(sep)
		}
	}
	return b.String()
}

// renderCategoryHierarchy renders the category chain for a post.
func (t *Trail) renderCategoryHierarchy(cats []Term, counter *int) string {
	wp := t.wp
	sep := t.separator()
	var b strings.Builder

	// Find deepest category path
	var bestCat *Term
	bestDepth := -1
	bestChildCount := -1
	var bestAncestors []int64

	for i := range cats {
		ancestors := wp.CategoryAncestors(cats[i].ID)
		children := wp.CategoryChildren(cats[i].ID)
		depth := len(ancestors)
		childCount := len(children)
		if depth > bestDepth || (depth == bestDepth && childCount >= bestChildCount) {
			bestCat = &cats[i]
			bestDepth = depth
			bestChildCount = childCount
			bestAncestors = ancestors
		}
	}

	if bestCat == nil {
		return ""
	}

	// Find root parent
	var rootID int64
	if len(bestAncestors) > 0 {
		rootID = bestAncestors[len(bestAncestors)-1]
	} else if bestCat.Parent == 0 {
		rootID = bestCat.ID
	}

	if rootID > 0 && len(bestAncestors) > 0 {
		rootCat := wp.CategoryByID(rootID)
		if rootCat != nil {
			rootName := StripTags(rootCat.Name)
			rootLink := wp.CategoryLink(rootID)
			t.addJSONLD(rootName, rootLink)
			b.WriteString(t.listItem(rootName, rootLink, *counter, ""))
			b.WriteString(sep)
			*counter++
		}

		// Child categories in the path
		children := wp.CategoryChildren(rootID)
		for _, childID := range children {
			inPath := false
			for _, a := range bestAncestors {
				if a == childID {
					inPath = true
					break
				}
			}
			if !inPath && bestCat != nil && childID != bestCat.ID {
				continue
			}
			childCat := wp.CategoryByID(childID)
			if childCat != nil {
				childName := StripTags(childCat.Name)
				childLink := wp.CategoryLink(childID)
				t.addJSONLD(childName, childLink)
				b.WriteString(t.listItem(childName, childLink, *counter, ""))
				b.WriteString(sep)
				*counter++
			}
		}
	}

	return b.String()
}

// renderTagLinks renders tag items in a single li element, comma-separated.
func (t *Trail) renderTagLinks(tags []Term, counter *int) string {
	var links []string
	for _, tag := range tags {
		trimTag := t.limit(StripTags(tag.Name))
		tagURL := tag.URL
		t.addJSONLD(tag.Name, tagURL)
		links = append(links, `<a itemprop="item" href="`+EscURL(tagURL)+`" title="`+EscAttr(tag.Name)+`"><span itemprop="name">`+EscHTML(trimTag)+`</span></a>`)
	}
	html := `<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">` +
		strings.Join(links, ", ") +
		`<meta itemprop="position" content="` + itoa(*counter) + `" /></li>`
	*counter++
	return html
}

// dayArchiveTemplate renders the year/month/day links used by post hierarchy date.
func (t *Trail) dayArchiveTemplate(counter *int) string {
	wp := t.wp
	sep := t.separator()
	var b strings.Builder

	year := wp.DateYear()
	month := wp.DateMonthNum()
	day := wp.DateDayPadded()

	yearLink := wp.YearLink(year)
	monthLink := wp.MonthLink(year, month)
	dayLink := wp.DayLink(year, month, day)

	t.addJSONLD(year, yearLink)
	t.addJSONLD(wp.DateMonth(), monthLink)
	t.addJSONLD(wp.DateDay(), dayLink)

	// Year
	b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
	b.WriteString(`<a itemprop="item" href="` + EscURL(yearLink) + `" title="` + EscAttr(year) + `">`)
	b.WriteString(`<span itemprop="name">` + EscHTML(year) + `</span></a>`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(*counter) + `"></li>`)
	b.WriteString(sep)
	*counter++

	// Month
	b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
	b.WriteString(`<a itemprop="item" href="` + EscURL(monthLink) + `" title="` + EscAttr(wp.DateMonthShort()) + `">`)
	b.WriteString(`<span itemprop="name">` + EscHTML(wp.DateMonth()) + `</span></a>`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(*counter) + `"></li>`)
	b.WriteString(sep)
	*counter++

	// Day
	b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `" class="item-current item-` + EscAttr(day) + `">`)
	b.WriteString(`<a itemprop="item" href="` + EscURL(dayLink) + `" title="` + EscAttr(wp.DateMonthShort()) + `">`)
	b.WriteString(`<span itemprop="name">` + EscHTML(wp.DateDay()) + `</span></a>`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(*counter) + `"></li>`)

	return b.String()
}

// categoryTrail renders the breadcrumb for category archive pages.
func (t *Trail) categoryTrail() string {
	wp := t.wp
	counter := 2
	var b strings.Builder

	// Blog link
	html, c := t.blogLink(counter)
	b.WriteString(html)
	counter = c

	// Category ancestors
	term := wp.QueriedTerm()
	if term == nil {
		return b.String()
	}

	ancestors := wp.CategoryAncestors(term.ID)
	if len(ancestors) > 0 {
		reversed := make([]int64, len(ancestors))
		for i, id := range ancestors {
			reversed[len(ancestors)-1-i] = id
		}
		for _, id := range reversed {
			cat := wp.CategoryByID(id)
			if cat != nil {
				catName := StripTags(cat.Name)
				catLink := wp.CategoryLink(id)
				t.addJSONLD(catName, catLink)
				b.WriteString(t.listItem(catName, catLink, counter, ""))
				b.WriteString(t.separator())
				counter++
			}
		}
	}

	catName := StripTags(term.Name)
	catURL := wp.CategoryLink(term.ID)
	t.addJSONLD(catName, catURL)

	paged := wp.IsPaged()
	if paged > 1 {
		b.WriteString(t.linkedItem(catName, catURL, counter, ""))
		b.WriteString(t.paginationTrail(counter + 1))
	} else {
		b.WriteString(t.activeItem(catName, catURL, counter, "item-current"))
	}

	return b.String()
}

// tagTrail renders the breadcrumb for tag archive pages.
func (t *Trail) tagTrail() string {
	wp := t.wp
	counter := 2

	term := wp.QueriedTerm()
	if term == nil {
		return ""
	}

	tagName := StripTags(term.Name)
	tagURL := wp.TagLink(term.ID)
	t.addJSONLD(tagName, tagURL)

	paged := wp.IsPaged()
	if paged > 1 {
		html := t.linkedItem(tagName, tagURL, counter, "item-current item-tag-"+itoa(int(term.ID)))
		return html + t.paginationTrail(counter+1)
	}
	return t.activeItem(tagName, tagURL, counter, "item-current item-tag-"+itoa(int(term.ID)))
}

// dayArchiveTrail renders the breadcrumb for day archive pages.
func (t *Trail) dayArchiveTrail() string {
	wp := t.wp
	counter := 2
	sep := t.separator()
	var b strings.Builder

	year := wp.DateYear()
	monthNum := wp.DateMonthNum()
	day := wp.DateDay()

	yearLink := wp.YearLink(year)
	monthLink := wp.MonthLink(year, monthNum)
	dayLink := wp.DayLink(year, monthNum, day)

	t.addJSONLD(year, yearLink)
	t.addJSONLD(wp.DateMonth(), monthLink)
	t.addJSONLD(day, dayLink)

	// Year
	b.WriteString(t.listItem(year, yearLink, counter, ""))
	b.WriteString(sep)
	counter++

	// Month
	b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `">`)
	b.WriteString(`<a itemprop="item" href="` + EscURL(monthLink) + `" title="` + EscAttr(wp.DateMonthShort()) + `">`)
	b.WriteString(`<span itemprop="name">` + EscHTML(wp.DateMonth()) + `</span></a>`)
	b.WriteString(`<meta itemprop="position" content="` + itoa(counter) + `"></li>`)
	b.WriteString(sep)
	counter++

	paged := wp.IsPaged()
	if paged > 1 {
		b.WriteString(`<li itemprop="itemListElement" itemscope itemtype="` + EscURL(schemaURL) + `" class="item-` + EscAttr(day) + `">`)
		b.WriteString(`<a itemprop="item" href="` + EscURL(dayLink) + `">`)
		b.WriteString(`<span itemprop="name">` + EscHTML(day) + `</span></a>`)
		b.WriteString(`<meta itemprop="position" content="` + itoa(counter) + `"></li>`)
		b.WriteString(t.paginationTrail(counter + 1))
	} else {
		b.WriteString(t.activeNoTitle(day, dayLink, counter, "item-current item-"+EscAttr(day)))
	}
	return b.String()
}

// monthlyArchiveTrail renders the breadcrumb for month archive pages.
func (t *Trail) monthlyArchiveTrail() string {
	wp := t.wp
	counter := 2
	sep := t.separator()
	var b strings.Builder

	year := wp.DateYear()
	monthNum := wp.DateMonthNum()
	monthName := wp.DateMonth()

	yearLink := wp.YearLink(year)
	monthLink := wp.MonthLink(year, monthNum)

	t.addJSONLD(year, yearLink)
	t.addJSONLD(monthName, monthLink)

	// Year
	b.WriteString(t.listItem(year, yearLink, counter, ""))
	b.WriteString(sep)
	counter++

	paged := wp.IsPaged()
	if paged > 1 {
		b.WriteString(t.linkedItem(monthName, monthLink, counter, ""))
		b.WriteString(t.paginationTrail(counter + 1))
	} else {
		b.WriteString(t.activeNoTitle(monthName, monthLink, counter, "item-current item-"+EscAttr(monthName)))
	}
	return b.String()
}

// yearlyArchiveTrail renders the breadcrumb for year archive pages.
func (t *Trail) yearlyArchiveTrail() string {
	wp := t.wp
	counter := 2

	year := wp.DateYear()
	yearLink := wp.YearLink(year)
	t.addJSONLD(year, yearLink)

	paged := wp.IsPaged()
	if paged > 1 {
		html := t.linkedItem(year, yearLink, counter, "")
		return html + t.paginationTrail(counter+1)
	}
	return t.activeNoTitle(year, yearLink, counter, "item-current item-"+EscAttr(year))
}

// authorPageTrail renders the breadcrumb for author pages.
func (t *Trail) authorPageTrail() string {
	wp := t.wp
	counter := 2

	authorName := wp.AuthorName()
	authorURL := wp.AuthorURL()
	authorLabel := "Author: " + t.limit(authorName)
	t.addJSONLD(authorName, authorURL)

	paged := wp.IsPaged()
	if paged > 1 {
		html := t.linkedItem(authorLabel, authorURL, counter, "")
		return html + t.paginationTrail(counter+1)
	}
	return t.activeNoTitle(authorLabel, authorURL, counter, "item-current")
}

// searchPageTrail renders the breadcrumb for search results.
func (t *Trail) searchPageTrail() string {
	wp := t.wp

	query := wp.SearchQuery()
	searchURL := wp.SearchLink(query)
	searchLabel := "Search: " + t.limit(query)
	t.addJSONLD(searchLabel, searchURL)

	paged := wp.IsPaged()
	if paged > 1 {
		html := t.linkedItem(searchLabel, searchURL, 2, "")
		return html + t.paginationTrail(3)
	}
	return t.activeNoTitle(searchLabel, searchURL, 2, "item-current")
}

// trail404 renders the breadcrumb for 404 pages.
func (t *Trail) trail404() string {
	currentURL := t.wp.CurrentURL()
	title := "Error 404"
	t.addJSONLD(title, currentURL)
	return t.activeNoTitle(title, currentURL, 2, "item-current")
}

// pagePostTrail renders the breadcrumb for the blog index page.
func (t *Trail) pagePostTrail() string {
	wp := t.wp

	postID := wp.PageForPosts()
	title := "Blog"
	blogURL := wp.HomeURL() + "/"
	if postID > 0 {
		title = StripTags(wp.PostTitleByID(postID))
		blogURL = wp.PermalinkByID(postID)
	}
	t.addJSONLD(title, blogURL)

	paged := wp.IsPaged()
	if paged > 1 {
		html := t.linkedItem(title, blogURL, 2, "")
		return html + t.paginationTrail(3)
	}
	return t.activeItem(title, blogURL, 2, "item-current")
}
