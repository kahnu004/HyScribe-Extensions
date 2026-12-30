// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import (
	"strings"
	"unicode/utf8"
)

// PostData is the data for a single post needed for rendering.
// It is populated by main.go from host calls.
type PostData struct {
	ID               int64
	Title            string // the_title filtered
	Content          string // post_content
	Excerpt          string // post_excerpt
	Permalink        string
	DateGMT          string // raw date
	ModifiedGMT      string // raw modified date
	FormattedDate    string // get_the_time() result
	FormattedModDate string // get_the_modified_time() result
	AuthorID         int64
	AuthorName       string
	AuthorLink       string // get_author_posts_url()
	CommentCount     int64
	Status           string
	PostType         string
	ThumbnailHTML    string // get_the_post_thumbnail() result
	Tags             []TermData
	Categories       []TermData
	CustomFields     map[string][]string
	IsCurrent        bool // is this the parent post
}

// TermData is a simplified taxonomy term.
type TermData struct {
	ID   int64
	Name string
	Slug string
	Link string
}

// CategoryData is category info for the category link header.
type CategoryData struct {
	ID    int64
	Name  string
	Link  string
	Count int64
	Desc  string
}

// RenderResult is the output of RenderList.
type RenderResult struct {
	HTML string
}

// RenderList renders the list of posts as HTML, matching the default template.
func RenderList(posts []PostData, p *Params, cats []CategoryData, totalPosts int, page int, requestURI string) RenderResult {
	var out strings.Builder

	// Category link
	out.WriteString(renderCategoryLink(p, cats))

	// Category description
	out.WriteString(renderCategoryDescription(p, cats))

	// Conditional title
	if NotEmpty(p.ConditionalTitle) && len(posts) > 0 {
		tag := p.ConditionalTitleTag
		if tag == "" {
			tag = "h3"
		}
		out.WriteString(Wrap(EscHTML(strings.TrimSpace(p.ConditionalTitle)), tag, p.ConditionalTitleClass))
	}

	// Outer tag
	outerTag := "ul"
	innerTag := "li"
	switch strings.ToLower(p.Template) {
	case "div":
		outerTag = "div"
		innerTag = "p"
	case "ol":
		outerTag = "ol"
	}

	cssClass := "lcp_catlist"
	if p.Class != "" {
		cssClass = p.Class
	}

	// Open outer tag
	outerProps := []string{"class", SanitizeHTMLClasses(cssClass), "id", EscAttr("lcp_instance_" + p.Instance)}
	if outerTag == "ol" && NotEmpty(p.OlOffset) {
		outerProps = append(outerProps, "start", EscAttr(p.OlOffset))
	}
	if outerTag == "ol" && page > 1 {
		numberposts := Atoi(p.Numberposts)
		if numberposts <= 0 {
			numberposts = 10
		}
		start := numberposts*(page-1) + 1
		outerProps = append(outerProps, "start", EscAttr(Itoa(start)))
	}
	out.WriteString(ToHTML(outerTag, outerProps, "", false))

	// Posts loop
	for _, post := range posts {
		// Inner tag
		innerProps := []string{}
		innerClass := ""
		if post.IsCurrent {
			innerClass = "current"
		}
		if p.TagsAsClass == "yes" && len(post.Tags) > 0 {
			for _, tag := range post.Tags {
				innerClass += " " + tag.Slug + " "
			}
		}
		innerClass = strings.TrimSpace(innerClass)
		if innerClass != "" {
			innerProps = append(innerProps, "class", EscAttr(innerClass))
		}
		out.WriteString(ToHTML(innerTag, innerProps, "", false))

		// Title
		out.WriteString(renderPostTitle(post, p))

		// Post categories
		out.WriteString(renderPostTerms(post.Categories, p, "cat"))

		// Post tags
		out.WriteString(renderPostTerms(post.Tags, p, "tag"))

		// Comments
		if p.Comments == "yes" {
			info := " (" + Itoa64(post.CommentCount) + ")"
			out.WriteString(Wrap(EscHTML(info), p.CommentsTag, p.CommentsClass))
		}

		// Date
		if p.Date == "yes" {
			dateStr := " " + EscHTML(post.FormattedDate)
			if p.LinkDates == "yes" || p.LinkDates == "true" {
				dateStr = renderPostLink(post, dateStr, "", p.LinkTarget)
			}
			out.WriteString(Wrap(dateStr, p.DateTag, p.DateClass))
		}

		// Modified date
		if p.DateModified == "yes" {
			out.WriteString(Wrap(" "+EscHTML(post.FormattedModDate), p.DateModifiedTag, p.DateModifiedClass))
		}

		// Author
		out.WriteString(renderAuthor(post, p))

		// Display ID
		if p.DisplayID == "yes" {
			out.WriteString(EscHTML(Itoa64(post.ID)))
		}

		// Custom fields
		out.WriteString(renderCustomFields(post, p))

		// Thumbnail
		if p.Thumbnail == "yes" && post.ThumbnailHTML != "" {
			out.WriteString(post.ThumbnailHTML)
		}

		// Content
		out.WriteString(renderContent(post, p))

		// Excerpt
		out.WriteString(renderExcerpt(post, p))

		// Posts morelink
		if NotEmpty(p.PostsMorelink) {
			props := []string{"href", EscAttr(post.Permalink)}
			if p.PostsMorelinkClass != "" {
				props = append(props, "class", EscAttr(p.PostsMorelinkClass))
			}
			out.WriteString(ToHTML("a", props, EscHTML(p.PostsMorelink), true))
		}

		// Close inner tag
		out.WriteString("</")
		out.WriteString(TagEscape(innerTag))
		out.WriteString(">")
	}

	// No posts text
	if len(posts) == 0 && p.NoPostsText != "" {
		out.WriteString(EscHTML(p.NoPostsText))
	}

	// Close outer tag
	out.WriteString("</")
	out.WriteString(TagEscape(outerTag))
	out.WriteString(">")

	// More link
	if NotEmpty(p.Morelink) && len(cats) > 0 {
		moreLinkProps := []string{"href", EscAttr(cats[0].Link)}
		moreText := p.Morelink
		if moreText == "" {
			moreText = "More posts"
		}
		moreHTML := ToHTML("a", moreLinkProps, EscHTML(moreText), true)
		out.WriteString(Wrap(moreHTML, p.MorelinkTag, p.MorelinkClass))
	}

	// Pagination
	numberposts := Atoi(p.Numberposts)
	if numberposts <= 0 {
		numberposts = 10
	}
	out.WriteString(RenderPagination(p, totalPosts, numberposts, page, requestURI))

	return RenderResult{HTML: out.String()}
}

func renderCategoryLink(p *Params, cats []CategoryData) string {
	if (p.Catlink != "yes" && p.Catname != "yes") || len(cats) == 0 {
		return ""
	}
	var links []string
	for _, cat := range cats {
		name := cat.Name
		if NotEmpty(p.CatlinkString) {
			name = p.CatlinkString
		}
		s := EscHTML(name)
		if p.CategoryCount == "yes" {
			s += " " + EscHTML(Itoa64(cat.Count))
		}
		if p.Catlink == "yes" {
			s = ToHTML("a", []string{"href", EscAttr(cat.Link)}, s, true)
		}
		links = append(links, s)
	}
	tag := p.CatlinkTag
	if tag == "" {
		tag = "strong"
	}
	return Wrap(strings.Join(links, ", "), tag, p.CatlinkClass)
}

func renderCategoryDescription(p *Params, cats []CategoryData) string {
	if p.CategoryDescription != "yes" || len(cats) == 0 {
		return ""
	}
	desc := cats[0].Desc
	if desc == "" {
		return ""
	}
	tag := p.CategoryDescriptionTag
	if tag == "" {
		tag = "p"
	}
	return Wrap(EscHTML(desc), tag, p.CategoryDescriptionClass)
}

func renderPostTitle(post PostData, p *Params) string {
	if p.NoPostTitles == "yes" {
		return ""
	}
	title := post.Title
	title = limitTitle(title, Atoi(p.TitleLimit))

	suffix := ""
	if p.PostSuffix != "" {
		suffix = " " + p.PostSuffix
	}

	tag := p.TitleTag
	cssClass := p.TitleClass

	linkCurrent := p.LinkCurrent != "no"
	link := true
	if p.LinkTitles == "false" || p.LinkTitles == "no" {
		link = false
	}
	if post.IsCurrent && !linkCurrent {
		link = false
	}

	if !link {
		output := Wrap(EscHTML(title)+suffix, tag, cssClass)
		return output
	}
	if tag == "" {
		return renderPostLink(post, title, cssClass, p.LinkTarget) + EscHTML(suffix)
	}
	inner := renderPostLink(post, title, "", p.LinkTarget) + EscHTML(suffix)
	return Wrap(inner, tag, cssClass)
}

func limitTitle(title string, limit int) string {
	if limit <= 0 {
		return title
	}
	if utf8.RuneCountInString(title) > limit {
		runes := []rune(title)
		return string(runes[:limit]) + "&hellip;"
	}
	return title
}

func renderPostLink(post PostData, text, cssClass, linkTarget string) string {
	props := []string{"href", EscAttr(post.Permalink)}
	if cssClass != "" {
		props = append(props, "class", EscAttr(cssClass))
	}
	if linkTarget != "" {
		props = append(props, "target", EscAttr(linkTarget))
	}
	output := ToHTML("a", props, text, true)
	if post.Status == "private" {
		output += Wrap(" private", "span", "lcp_private")
	}
	return output
}

func renderAuthor(post PostData, p *Params) string {
	if p.Author != "yes" {
		return ""
	}
	info := EscHTML(post.AuthorName)
	if p.AuthorPostsLink == "yes" && post.AuthorLink != "" {
		info = ToHTML("a", []string{
			"href", EscAttr(post.AuthorLink),
			"title", EscAttr(post.AuthorName),
		}, EscHTML(post.AuthorName), true)
	}
	return Wrap(info, p.AuthorTag, p.AuthorClass)
}

func renderPostTerms(terms []TermData, p *Params, tax string) string {
	showParam := ""
	prefix := ""
	glue := ""
	inner := ""
	linkTerms := false
	tag := ""
	cssClass := ""

	if tax == "tag" {
		showParam = p.PostsTags
		prefix = p.PostsTagsPrefix
		glue = p.PostsTagsGlue
		inner = p.PostsTagsInner
		linkTerms = p.PostsTaglink == "yes"
		tag = p.PostsTagsTag
		cssClass = p.PostsTagsClass
	} else {
		showParam = p.PostsCats
		prefix = p.PostsCatsPrefix
		glue = p.PostsCatsGlue
		inner = p.PostsCatsInner
		linkTerms = p.PostsCatlink == "yes"
		tag = p.PostsCatsTag
		cssClass = p.PostsCatsClass
	}

	if showParam != "yes" || len(terms) == 0 {
		return ""
	}
	// Reject script inner tag
	if inner != "" && TagEscape(inner) == "script" {
		inner = ""
	}

	var parts []string
	for _, term := range terms {
		s := term.Name
		if linkTerms && term.Link != "" {
			s = ToHTML("a", []string{"href", EscAttr(term.Link)}, EscHTML(s), true)
		}
		if inner != "" {
			s = ToHTML(inner, []string{"class", EscAttr(tax + "-" + term.Slug)}, s, true)
		}
		parts = append(parts, s)
	}

	output := EscHTML(prefix) + strings.Join(parts, glue)
	return Wrap(output, tag, cssClass)
}

func renderCustomFields(post PostData, p *Params) string {
	if p.CustomfieldDisplay == "" || post.CustomFields == nil {
		return ""
	}
	keys := strings.Split(strings.TrimSpace(p.CustomfieldDisplay), ",")
	var values []string
	for _, key := range keys {
		key = strings.TrimSpace(key)
		vals, ok := post.CustomFields[key]
		if !ok {
			continue
		}
		for _, v := range vals {
			if v == "" {
				continue
			}
			if p.CustomfieldDisplayName != "no" && p.CustomfieldDisplayName != "" {
				v = key + p.CustomfieldDisplayNameGlue + v
			}
			values = append(values, v)
		}
	}
	if len(values) == 0 {
		return ""
	}

	tag := p.CustomfieldTag
	if tag == "" {
		tag = "div"
	}
	cssClass := p.CustomfieldClass
	if cssClass == "" {
		cssClass = "lcp-customfield"
	}

	if p.CustomfieldDisplaySeparately == "yes" {
		var out strings.Builder
		for _, v := range values {
			out.WriteString(Wrap(v, tag, cssClass))
		}
		return out.String()
	}
	return Wrap(strings.Join(values, p.CustomfieldDisplayGlue), tag, cssClass)
}

func renderContent(post PostData, p *Params) string {
	if p.Content != "yes" && p.Content != "full" {
		return ""
	}
	if post.Content == "" {
		return ""
	}
	tag := p.ContentTag
	if tag == "" {
		tag = "div"
	}
	cssClass := p.ContentClass
	if cssClass == "" {
		cssClass = "lcp_content"
	}
	return Wrap(post.Content, tag, cssClass)
}

func renderExcerpt(post PostData, p *Params) string {
	if p.Excerpt != "yes" && p.Excerpt != "full" {
		return ""
	}
	excerpt := post.Excerpt
	if excerpt == "" && post.Content != "" {
		excerpt = TrimExcerpt(post.Content, Atoi(p.ExcerptSize), p.ExcerptStrip == "yes")
	}
	if excerpt == "" {
		excerpt = post.Title
	}
	tag := p.ExcerptTag
	if tag == "" {
		tag = "div"
	}
	cssClass := p.ExcerptClass
	if cssClass == "" {
		cssClass = "lcp_excerpt"
	}
	return Wrap(excerpt, tag, cssClass)
}
