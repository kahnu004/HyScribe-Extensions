// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

// RenderInlineCSS produces the dynamic CSS the plugin injects via
// wp_add_inline_style, matching the PHP Flexy_Breadcrumb_Typography class.
func RenderInlineCSS(s Settings) string {
	bg := cleanColor(s.BackgroundColor, "#edeff0")
	text := cleanColor(s.TextColor, "#27272a")
	link := cleanColor(s.LinkColor, "#337ab7")
	sep := cleanColor(s.SeparateColor, "#cccccc")
	fs := itoa(s.FontSize)

	return "\n" +
		"            .fbc-page .fbc-wrap .fbc-items {\n" +
		"                background-color: " + bg + ";\n" +
		"            }\n" +
		"            .fbc-page .fbc-wrap .fbc-items li {\n" +
		"                font-size: " + fs + "px;\n" +
		"            }\n" +
		"            .fbc-page .fbc-wrap .fbc-items li a {\n" +
		"                color: " + link + ";\n" +
		"            }\n" +
		"            .fbc-page .fbc-wrap .fbc-items li .fbc-separator {\n" +
		"                color: " + sep + ";\n" +
		"            }\n" +
		"            .fbc-page .fbc-wrap .fbc-items li.active span,\n" +
		"            .fbc-page .fbc-wrap .fbc-items li.active,\n" +
		"            .fbc-page .fbc-wrap .fbc-items li .fbc-end-text {\n" +
		"                color: " + text + ";\n" +
		"                font-size: " + fs + "px;\n" +
		"            }\n" +
		"        "
}

// cleanColor validates a hex or rgba color string, returning the default
// if the input is not valid.
func cleanColor(color, fallback string) string {
	if color == "" {
		return fallback
	}
	// Accept #xxx or #xxxxxx
	if len(color) == 4 || len(color) == 7 {
		if color[0] == '#' {
			valid := true
			for _, c := range color[1:] {
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
					valid = false
					break
				}
			}
			if valid {
				return color
			}
		}
	}
	// Accept rgba(...) or rgb(...)
	if (len(color) > 4 && color[:4] == "rgba") || (len(color) > 3 && color[:3] == "rgb") {
		return color
	}
	return fallback
}
