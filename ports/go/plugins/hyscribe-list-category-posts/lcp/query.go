// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// BuildQueryArgs builds the WP_Query JSON arguments from the parsed
// shortcode parameters. This matches the PHP plugin's
// LcpParameters::get_query_params() and CatList::set_lcp_parameters().
func BuildQueryArgs(p *Params, optOrderby, optOrder string) string {
	var b strings.Builder
	b.WriteString("{")

	numberposts := p.Numberposts
	if numberposts == "" {
		numberposts = "10"
	}

	orderby := p.Orderby
	if orderby == "" && optOrderby != "" {
		orderby = optOrderby
	}
	order := p.Order
	if order == "" && optOrder != "" {
		order = optOrder
	}

	b.WriteString(`"numberposts":`)
	b.WriteString(numberposts)
	b.WriteString(`,"posts_per_page":`)
	b.WriteString(numberposts)
	if orderby != "" {
		b.WriteString(`,"orderby":`)
		b.WriteString(jsonString(orderby))
	}
	if order != "" {
		b.WriteString(`,"order":`)
		b.WriteString(jsonString(order))
	}
	if p.Offset != "0" && p.Offset != "" {
		b.WriteString(`,"offset":`)
		b.WriteString(p.Offset)
	}

	// Category by id
	if p.ID != "" && p.ID != "0" {
		if strings.Contains(p.ID, "+") {
			// AND relationship
			ids := strings.Split(p.ID, "+")
			b.WriteString(`,"category__and":[`)
			for i, id := range ids {
				if i > 0 {
					b.WriteByte(',')
				}
				b.WriteString(strings.TrimSpace(id))
			}
			b.WriteByte(']')
		} else if p.ChildCategories == "no" || p.ChildCategories == "false" {
			// No child categories
			b.WriteString(`,"category__in":[`)
			for i, id := range strings.Split(p.ID, ",") {
				if i > 0 {
					b.WriteByte(',')
				}
				b.WriteString(strings.TrimSpace(id))
			}
			b.WriteByte(']')
		} else {
			b.WriteString(`,"cat":`)
			b.WriteString(jsonString(p.ID))
		}
	}

	// Exclude categories
	if NotEmpty(p.Exclude) {
		b.WriteString(`,"category__not_in":[`)
		b.WriteString(p.Exclude)
		b.WriteByte(']')
	}

	// Exclude posts
	if NotEmpty(p.Excludeposts) {
		ids := strings.Split(p.Excludeposts, ",")
		b.WriteString(`,"post__not_in":[`)
		for i, id := range ids {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strings.TrimSpace(id))
		}
		b.WriteByte(']')
	}

	// Include posts
	if NotEmpty(p.Includeposts) {
		ids := strings.Split(p.Includeposts, ",")
		b.WriteString(`,"post__in":[`)
		for i, id := range ids {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strings.TrimSpace(id))
		}
		b.WriteByte(']')
	}

	// Post type
	if NotEmpty(p.PostType) {
		types := strings.Split(p.PostType, ",")
		if len(types) == 1 {
			b.WriteString(`,"post_type":`)
			b.WriteString(jsonString(types[0]))
		} else {
			b.WriteString(`,"post_type":[`)
			for i, t := range types {
				if i > 0 {
					b.WriteByte(',')
				}
				b.WriteString(jsonString(strings.TrimSpace(t)))
			}
			b.WriteByte(']')
		}
	}

	// Post status
	if NotEmpty(p.PostStatus) {
		statuses := strings.Split(p.PostStatus, ",")
		b.WriteString(`,"post_status":[`)
		for i, s := range statuses {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(jsonString(strings.TrimSpace(s)))
		}
		b.WriteByte(']')
	}

	// Post parent
	if p.PostParent != "" {
		b.WriteString(`,"post_parent":`)
		b.WriteString(p.PostParent)
	}

	// Search
	if NotEmpty(p.Search) {
		b.WriteString(`,"s":`)
		b.WriteString(jsonString(p.Search))
	}

	// Tags
	if NotEmpty(p.Tags) {
		b.WriteString(`,"tag":`)
		b.WriteString(jsonString(p.Tags))
	}

	// Year, monthnum
	if NotEmpty(p.Year) {
		b.WriteString(`,"year":`)
		b.WriteString(p.Year)
	}
	if NotEmpty(p.Monthnum) {
		b.WriteString(`,"monthnum":`)
		b.WriteString(p.Monthnum)
	}

	// Author
	if NotEmpty(p.AuthorPosts) {
		if strings.Contains(p.AuthorPosts, ",") {
			b.WriteString(`,"author":`)
			b.WriteString(jsonString(p.AuthorPosts))
		} else {
			b.WriteString(`,"author_name":`)
			b.WriteString(jsonString(p.AuthorPosts))
		}
	}

	// Ignore sticky posts
	if p.IgnoreStickyPosts == "yes" {
		b.WriteString(`,"ignore_sticky_posts":true`)
	}

	// Date query
	dateQuery := buildDateQuery(p)
	if dateQuery != "" {
		b.WriteString(`,"date_query":`)
		b.WriteString(dateQuery)
	}

	// Meta query (custom fields)
	metaQuery := buildMetaQuery(p)
	if metaQuery != "" {
		b.WriteString(`,"meta_query":`)
		b.WriteString(metaQuery)
	}

	// Tax query (custom taxonomies)
	taxQuery := buildTaxQuery(p)
	if taxQuery != "" {
		b.WriteString(`,"tax_query":`)
		b.WriteString(taxQuery)
	}

	b.WriteString(`,"perm":"readable"`)
	b.WriteString("}")
	return b.String()
}

func buildDateQuery(p *Params) string {
	var parts []string

	if NotEmpty(p.After) {
		parts = append(parts, `"after":`+jsonString(p.After))
	} else {
		var sub []string
		if NotEmpty(p.AfterYear) {
			sub = append(sub, `"year":`+jsonString(p.AfterYear))
		}
		if NotEmpty(p.AfterMonth) {
			sub = append(sub, `"month":`+jsonString(p.AfterMonth))
		}
		if NotEmpty(p.AfterDay) {
			sub = append(sub, `"day":`+jsonString(p.AfterDay))
		}
		if len(sub) > 0 {
			parts = append(parts, `"after":{`+strings.Join(sub, ",")+`}`)
		}
	}

	if NotEmpty(p.Before) {
		parts = append(parts, `"before":`+jsonString(p.Before))
	} else {
		var sub []string
		if NotEmpty(p.BeforeYear) {
			sub = append(sub, `"year":`+jsonString(p.BeforeYear))
		}
		if NotEmpty(p.BeforeMonth) {
			sub = append(sub, `"month":`+jsonString(p.BeforeMonth))
		}
		if NotEmpty(p.BeforeDay) {
			sub = append(sub, `"day":`+jsonString(p.BeforeDay))
		}
		if len(sub) > 0 {
			parts = append(parts, `"before":{`+strings.Join(sub, ",")+`}`)
		}
	}

	if len(parts) == 0 {
		return ""
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func buildMetaQuery(p *Params) string {
	var clauses []string

	if NotEmpty(p.CustomfieldName) {
		clause := `{"key":` + jsonString(p.CustomfieldName)
		if p.CustomfieldValue != "" {
			clause += `,"value":` + jsonString(p.CustomfieldValue)
		}
		clause += `}`
		clauses = append(clauses, clause)
	}

	if NotEmpty(p.CustomfieldOrderby) {
		clause := `{"key":` + jsonString(p.CustomfieldOrderby) + `,"compare":"EXISTS"`
		if NotEmpty(p.CustomfieldOrderbyType) {
			clause += `,"type":` + jsonString(strings.ToUpper(p.CustomfieldOrderbyType))
		}
		clause += `}`
		clauses = append(clauses, clause)
	}

	if NotEmpty(p.CustomfieldCompare) {
		queries := strings.Split(p.CustomfieldCompare, ";")
		for _, q := range queries {
			args := strings.Split(q, ",")
			if len(args) < 2 {
				continue
			}
			clause := `{"key":` + jsonString(args[0]) + `,"compare":` + jsonString(convertCompare(args[1]))
			if len(args) > 2 {
				clause += `,"value":` + jsonString(args[2])
			}
			if len(args) > 3 {
				clause += `,"type":` + jsonString(strings.ToUpper(args[3]))
			}
			clause += `}`
			clauses = append(clauses, clause)
		}
	}

	if len(clauses) == 0 {
		return ""
	}
	return `[{"relation":"AND"},` + strings.Join(clauses, ",") + `]`
}

func convertCompare(v string) string {
	switch v {
	case "greaterthan":
		return ">"
	case "greaterthanequal":
		return ">="
	case "lessthan":
		return "<"
	case "lessthanequal":
		return "<="
	case "equals":
		return "="
	case "not_equals":
		return "!="
	case "not_exists":
		return "NOT EXISTS"
	default:
		return v
	}
}

func buildTaxQuery(p *Params) string {
	var clauses []string

	if NotEmpty(p.Taxonomy) && NotEmpty(p.Terms) {
		operator := "IN"
		terms := p.Terms
		if strings.Contains(terms, "+") {
			operator = "AND"
			terms = strings.ReplaceAll(terms, "+", `","`)
		} else {
			terms = strings.ReplaceAll(terms, ",", `","`)
		}
		clause := `{"taxonomy":` + jsonString(p.Taxonomy) + `,"field":"slug","terms":["` + terms + `"],"operator":` + jsonString(operator) + `}`
		clauses = append(clauses, clause)
	}

	if NotEmpty(p.TaxonomiesOr) || NotEmpty(p.TaxonomiesAnd) {
		relation := "OR"
		taxonomies := p.TaxonomiesOr
		if NotEmpty(p.TaxonomiesAnd) {
			relation = "AND"
			taxonomies = p.TaxonomiesAnd
		}
		// Parse format: tax1:{term1,term2};tax2:{term3}
		parts := strings.Split(taxonomies, ";")
		for _, part := range parts {
			idx := strings.Index(part, ":{")
			if idx < 0 {
				continue
			}
			tax := part[:idx]
			termStr := strings.TrimSuffix(strings.TrimPrefix(part[idx+2:], ""), "}")
			terms := strings.Split(termStr, ",")
			clause := `{"taxonomy":` + jsonString(tax) + `,"field":"slug","terms":[`
			for j, t := range terms {
				if j > 0 {
					clause += ","
				}
				clause += jsonString(strings.TrimSpace(t))
			}
			clause += `]}`
			clauses = append(clauses, clause)
		}
		if len(clauses) > 0 {
			return `[{"relation":` + jsonString(relation) + `},` + strings.Join(clauses, ",") + `]`
		}
	}

	if len(clauses) == 0 {
		return ""
	}
	return `[` + strings.Join(clauses, ",") + `]`
}
