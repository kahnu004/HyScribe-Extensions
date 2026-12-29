// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// ShowPagination checks if pagination should be displayed.
func ShowPagination(pagination, optPagination string) bool {
	if pagination == "yes" || pagination == "true" {
		return true
	}
	if optPagination == "true" && pagination != "false" && pagination != "no" {
		return true
	}
	return false
}

// RenderPagination renders the pagination HTML, matching
// LcpPaginator::get_pagination().
func RenderPagination(p *Params, totalPosts, numberposts, page int, requestURI string) string {
	if !ShowPagination(p.Pagination, "") {
		return ""
	}
	if numberposts <= 0 {
		numberposts = 1
	}
	pagesCount := (totalPosts + numberposts - 1) / numberposts
	if pagesCount <= 1 {
		return ""
	}

	instance := p.Instance
	padding := Atoi(p.PaginationPadding)
	if padding <= 0 {
		padding = 5
	}
	bookmark := p.PaginationBookmarks

	elipsis := `<span class='lcp_elipsis'>...</span>`

	// Build page links
	var paginator strings.Builder

	// First page
	paginator.WriteString(pageLink(1, page, instance, bookmark, requestURI, ""))

	// Opening ellipsis
	if page-padding > 2 {
		paginator.WriteString(elipsis)
	}

	// Pages around current
	for i := 2; i < pagesCount; i++ {
		if i >= page-padding && i <= page+padding {
			paginator.WriteString(pageLink(i, page, instance, bookmark, requestURI, ""))
		}
	}

	// Closing ellipsis
	if page+padding < pagesCount-1 {
		paginator.WriteString(elipsis)
	}

	// Last page
	paginator.WriteString(pageLink(pagesCount, page, instance, bookmark, requestURI, ""))

	var out strings.Builder
	out.WriteString("<ul class='lcp_paginator'>")

	// Previous link
	if page > 1 {
		out.WriteString(pageLink(page-1, page, instance, bookmark, requestURI, p.PaginationPrev))
	}

	out.WriteString(paginator.String())

	// Next link
	if page < pagesCount {
		out.WriteString(pageLink(page+1, page, instance, bookmark, requestURI, p.PaginationNext))
	}

	out.WriteString("</ul>")
	return out.String()
}

func pageLink(pg, currentPage int, instance, bookmark, requestURI, char string) string {
	if pg == currentPage && char == "" {
		return "<li class='lcp_currentpage'>" + EscHTML(Itoa(currentPage)) + "</li>"
	}

	// Build the URL with the page parameter
	paramName := "lcp_page" + instance
	url := requestURI

	// Remove existing lcp_page parameter
	if idx := strings.Index(url, paramName+"="); idx > 0 {
		end := strings.IndexByte(url[idx:], '&')
		if end < 0 {
			url = url[:idx-1] // remove the ? or & before it
		} else {
			url = url[:idx] + url[idx+end+1:]
		}
	}

	// Add the new page parameter
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	pageURL := url + sep + paramName + "=" + Itoa(pg)

	// Clean up ?& pattern
	pageURL = strings.ReplaceAll(pageURL, "?&", "?")

	// Append bookmark
	if bookmark != "no" {
		pageURL += "#lcp_instance_" + instance
	}

	var link strings.Builder
	link.WriteString("<li><a href='")
	link.WriteString(EscAttr(pageURL))
	link.WriteString("' title='")
	link.WriteString(EscAttr(Itoa(pg)))
	link.WriteString("'")

	if char != "" {
		if pg < currentPage {
			link.WriteString(" class='lcp_prevlink'")
		} else {
			link.WriteString(" class='lcp_nextlink'")
		}
	}
	link.WriteString(">")

	if char != "" {
		link.WriteString(EscHTML(char))
	} else {
		link.WriteString(EscHTML(Itoa(pg)))
	}
	link.WriteString("</a></li>")
	return link.String()
}
