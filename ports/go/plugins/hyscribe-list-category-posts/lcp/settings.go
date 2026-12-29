// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// PageSlug is the settings page slug, matching the original plugin.
const PageSlug = "list-category-posts"

// NonceName is the nonce action for the settings form.
const NonceName = "lcp_update_options"

// PluginFile is the original plugin's main file path, used for replaces
// and plugin_row_meta.
const PluginFile = "list-category-posts/list-category-posts.php"

// Settings holds the plugin's global options.
type Settings struct {
	Numberposts string
	Pagination  string
	Orderby     string
	Order       string
}

// DefaultSettings returns the default settings.
func DefaultSettings() Settings {
	return Settings{
		Numberposts: "10",
		Pagination:  "false",
		Orderby:     "",
		Order:       "",
	}
}

// Orders returns the list of order-by options.
func Orders() []struct{ Key, Label string } {
	return []struct{ Key, Label string }{
		{"date", "Date"},
		{"modified", "Modified Date"},
		{"title", "Post title"},
		{"author", "Author"},
		{"ID", "ID"},
		{"rand", "Random"},
	}
}

// ParsePostData parses URL-encoded or JSON POST data into a string map.
func ParsePostData(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '{' {
		return parseJSONObject(raw)
	}
	m := make(map[string]string)
	for _, pair := range strings.Split(raw, "&") {
		if idx := strings.IndexByte(pair, '='); idx >= 0 {
			m[pair[:idx]] = pair[idx+1:]
		}
	}
	return m
}

// SaveSettings reads the form POST data and returns updated Settings.
func SaveSettings(post map[string]string) *Settings {
	s := &Settings{}
	s.Numberposts = post["numberposts"]
	if s.Numberposts == "" {
		s.Numberposts = "10"
	}
	s.Pagination = post["lcp_pagination"]
	if s.Pagination == "" {
		s.Pagination = "false"
	}
	s.Orderby = post["lcp_orderby"]
	s.Order = post["lcp_order"]
	return s
}

// RenderPage renders the settings page HTML.
func RenderPage(s *Settings, saved, nonceField string) string {
	var b strings.Builder

	b.WriteString(`<div class="wrap">`)
	b.WriteString(`<h2>List Category Posts</h2>`)
	b.WriteString(`<p>These are general default options for List Category Posts. The idea in general will be that you can override them using the corresponding parameters in your shortcodes.</p>`)

	if saved != "" {
		b.WriteString(`<div id="setting-error-settings_updated" class="updated settings-error notice is-dismissible"><p><strong>Settings saved.</strong></p></div>`)
	}

	b.WriteString(`<form method="post">`)
	b.WriteString(nonceField)
	b.WriteString(`<input type="hidden" name="lcp_save" value="1" />`)

	b.WriteString(`<table class="form-table"><tbody>`)

	// Numberposts
	b.WriteString(`<tr valign="top"><th scope="row"><label for="numberposts"><strong>Number of Posts :</strong></label></th>`)
	b.WriteString(`<td><input type="text" id="numberposts" name="numberposts" value="`)
	b.WriteString(EscAttr(s.Numberposts))
	b.WriteString(`" /><small><ul>`)
	b.WriteString(`<li>Default number of posts (overriden using <code>numberposts</code> parameter on each shortcode).</li>`)
	b.WriteString(`<li>0 - displays the max number of posts per page</li>`)
	b.WriteString(`<li>-1 - displays ALL THE POSTS (no limit)</li>`)
	b.WriteString(`</ul></small></td></tr>`)

	// Pagination
	b.WriteString(`<tr valign="top"><th scope="row"><label for="lcp_pagination"><strong>Pagination </strong></label></th>`)
	b.WriteString(`<td><select name="lcp_pagination" id="lcp_pagination">`)
	b.WriteString(`<option value="false"`)
	if s.Pagination != "true" {
		b.WriteString(` selected="selected"`)
	}
	b.WriteString(`>false</option>`)
	b.WriteString(`<option value="true"`)
	if s.Pagination == "true" {
		b.WriteString(` selected="selected"`)
	}
	b.WriteString(`>true</option>`)
	b.WriteString(`</select></td></tr>`)

	// Order by
	b.WriteString(`<tr><th scope="row"><label for="lcp_orderby"><strong>Order by</strong></label></th>`)
	b.WriteString(`<td><select id="lcp_orderby" name="lcp_orderby" type="text">`)
	for _, o := range Orders() {
		b.WriteString(`<option value="`)
		b.WriteString(o.Key)
		b.WriteString(`"`)
		if s.Orderby == o.Key {
			b.WriteString(` selected="selected"`)
		}
		b.WriteString(`>`)
		b.WriteString(EscHTML(o.Label))
		b.WriteString(`</option>`)
	}
	b.WriteString(`</select></td></tr>`)

	// Order
	b.WriteString(`<th scope="row"><label for="lcp_order"><strong>Order</strong></label></th>`)
	b.WriteString(`<td><select id="lcp_order" name="lcp_order" type="text">`)
	b.WriteString(`<option value="desc"`)
	if s.Order == "desc" {
		b.WriteString(` selected="selected"`)
	}
	b.WriteString(`>Descending</option>`)
	b.WriteString(`<option value="asc"`)
	if s.Order == "asc" {
		b.WriteString(` selected="selected"`)
	}
	b.WriteString(`>Ascending</option>`)
	b.WriteString(`</select></td>`)

	b.WriteString(`</tbody></table>`)
	b.WriteString(`<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes" /></p>`)
	b.WriteString(`</form>`)

	b.WriteString(`<p><em>Thanks for using List Category Posts. `)
	b.WriteString(`If you need help with the plugin, please visit the WordPress support forum. `)
	b.WriteString(`Make sure you read the instructions to be aware of all the things you can do with List Category Posts.</em></p>`)

	b.WriteString(`</div>`)
	return b.String()
}

// MetaLinks returns the HTML for the plugin_row_meta links.
func MetaLinks() string {
	return `<a href="http://wordpress.org/extend/plugins/list-category-posts/other_notes/">How to use</a>`
}
