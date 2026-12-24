// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

// PageTitle is the admin page title.
const PageTitle = "Flexy Breadcrumb"

// MenuTitle is the admin menu title.
const MenuTitle = "Flexy Breadcrumb"

// PageSlug is the admin page slug.
const PageSlug = "flexy-breadcrumb-settings"

// Capability required to manage settings.
const Capability = "manage_options"

// OptionName is the WordPress option key.
const OptionName = "fbc_settings_options"

// Version of the original plugin.
const Version = "1.3.2"

// RenderSettingsPage produces the admin settings page HTML, matching the
// PHP plugin's settings_tab_menu() output with inline styles for the admin.
func RenderSettingsPage(hidden string, s Settings) string {
	return `<style type="text/css">` + AdminCSS + `
/* Inline icon replacements since FA font files are not available */
.fbc-icon-general::before { content: "\2699"; font-size: 16px; margin-right: 6px; }
.fbc-icon-typo::before { content: "A"; font-size: 14px; font-weight: bold; margin-right: 8px; }
</style>
<div class="wrap">
<div class="fbc-wrap">
<form id="fbc-options-form" method="POST" action="options.php">` + hidden + `
<div class="loading-div">
<div class="loading">Loading...</div>
</div>
<div class="fbc-container-fluid pt-wrapper-bg">
<div class="fbc-col-lg-2 fbc-col-md-3 fbc-col-sm-4 fbc-col-xs-1" style="padding:0;">
<div class="success-msg">Settings have been saved.</div>
<div class="error-msg">There was an error saving settings. Please try again.</div>
<div class="fbc-sidebar">
<div class="branding">
<strong>Flexy Breadcrumb</strong><br/>` + EscHTML(Version) + `
</div>
<div class="main-nav">
<ul class="sub-menu categoryitems" style="display:block">
<li class="active"><a href="#general-settings" onClick="toggleDiv(this.hash); return false;"><span class="fbc-icon-general"></span><span>General</span></a></li>
<li class=""><a href="#typography-settings" onClick="toggleDiv(this.hash); return false;"><span class="fbc-icon-typo"></span><span>Typography</span></a></li>
</ul>
</div>
</div>
</div>
<div class="fbc-col-lg-10 fbc-col-md-9 fbc-col-sm-8 fbc-col-xs-11" style="padding: 0;">
<div class="save-options">
<input type="submit" id="submit-btn" name="submit-btn" class="button button-primary topbtn" value="Save Changes" />
</div>
<div class="main-content">
<div id="general-settings">` + renderGeneralSection(s) + `</div>
<div id="typography-settings" style="display:none;">` + renderTypographySection(s) + `</div>
</div>
<div class="save-options">
<input type="submit" id="submit-btn-bottom" name="submit-btn" class="button button-primary topbtn" value="Save Changes" />
</div>
<div class="clear"></div>
</div>
</div>
</form>
</div>
</div>
<script type="text/javascript">` + AdminJS + `</script>`
}

func checked(condition bool) string {
	if condition {
		return ` checked="checked"`
	}
	return ""
}

func renderGeneralSection(s Settings) string {
	iconVal := s.HomeIcon

	return `
<div class="theme-header">
<h1>General Settings</h1>
</div>
<ul class="form-elements">
<li class="field-label"><label>Home Text</label></li>
<li class="element-field">
<input type="text" id="breadcrumb-front-text" name="fbc_settings_options[breadcrumb_front_text]" value="` + EscAttr(s.FrontText) + `" />
<label>Breadcrumb Front Text</label>
</li>
<li class="field-label"><label>Home Text URL</label></li>
<li class="element-field">
<input type="text" id="breadcrumb-front-url" name="fbc_settings_options[breadcrumb_front_url]" value="` + EscURL(s.FrontURL) + `" />
<label>Breadcrumb Front Text URL</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Home Icon</label></li>
<li class="element-field">
<input type="text" id="breadcrumb-home-icon" class="fbc-home-icon" name="fbc_settings_options[breadcrumb_home_icon]" placeholder="fa-home" value="` + EscAttr(iconVal) + `" />
<label>Add any Font Awesome Icon class (e.g. fa-home, fa-star)</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Breadcrumb Separator</label></li>
<li class="element-field">
<input type="text" id="breadcrumb-separator" name="fbc_settings_options[breadcrumb_separator]" value="` + EscAttr(s.Separator) + `" />
<label>Link Separator, ex: &#187;, Alt Code</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Set title limit in Words/Character</label></li>
<li class="element-field">
<label class="fbc-radio-label">
<input type="radio" id="fbc-words-limit" name="fbc_settings_options[breadcrumb_limit_style]" value="word"` + checked(s.LimitStyle == "word") + `/>
<span>Words</span>
</label>
<label class="fbc-radio-label">
<input type="radio" id="fbc-characters-limit" name="fbc_settings_options[breadcrumb_limit_style]" value="character"` + checked(s.LimitStyle == "character") + `/>
<span>Characters</span>
</label>
<input type="text" id="breadcrumb-text-limit" name="fbc_settings_options[breadcrumb_text_limit]" placeholder="25" value="` + EscAttr(itoa(s.TextLimit)) + `" maxlength="2" />
<label class="fbc-field-desc">Limit Your Title Strings</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Ending Character</label></li>
<li class="element-field">
<input type="text" id="breadcrumb-end-text" name="fbc_settings_options[breadcrumb_end_text]" value="` + EscAttr(s.EndText) + `" maxlength="3" />
<label>Up to 3 Characters</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Post Types Hierarchy</label></li>
<li class="element-field-radio">
<label class="fbc-radio-label">
<input type="radio" id="fbc-post-category" name="fbc_settings_options[post_hierarchy]" value="post-category"` + checked(s.Hierarchy == "post-category") + `/>
<span>Category</span>
</label>
<label class="fbc-radio-label">
<input type="radio" id="fbc-post-dates" name="fbc_settings_options[post_hierarchy]" value="post-date"` + checked(s.Hierarchy == "post-date") + `/>
<span>Date</span>
</label>
<label class="fbc-radio-label">
<input type="radio" id="fbc-post-tags" name="fbc_settings_options[post_hierarchy]" value="post-tags"` + checked(s.Hierarchy == "post-tags") + `/>
<span>Tags</span>
</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Front / Home Page</label></li>
<li class="element-field">
<label class="fbc-checkbox-label">
<input type="checkbox" id="fbc-show-on-front" name="fbc_settings_options[show_on_front]" value="1"` + checked(s.ShowOnFront) + ` />
<span>Display breadcrumb on Front / Home page</span>
</label>
<label class="fbc-field-desc">By default, breadcrumbs are hidden on the home page. Enable this if you want breadcrumbs to appear on the front page.</label>
</li>
</ul>
<div class="clear"></div>`
}

func renderTypographySection(s Settings) string {
	return `
<div class="theme-header">
<h1>Typography</h1>
</div>
<ul class="form-elements">
<li class="field-label"><label>Breadcrumb Text Color</label></li>
<li class="element-field">
<input type="text" name="fbc_settings_options[breadcrumb_text_color]" id="breadcrumb-text-color" class="fbc-color-picker" data-alpha="true" value="` + EscAttr(s.TextColor) + `" data-default-color="#27272a" placeholder="#27272a" />
<label>Breadcrumb Text Color</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Breadcrumb Link Color</label></li>
<li class="element-field">
<input type="text" name="fbc_settings_options[breadcrumb_link_color]" id="breadcrumb-link-color" class="fbc-color-picker" data-alpha="true" value="` + EscAttr(s.LinkColor) + `" data-default-color="#337ab7" placeholder="#337ab7" />
<label>Breadcrumb Link Color</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Breadcrumb Separator Color</label></li>
<li class="element-field">
<input type="text" name="fbc_settings_options[breadcrumb_separate_color]" id="breadcrumb-separate-color" class="fbc-color-picker" data-alpha="true" value="` + EscAttr(s.SeparateColor) + `" data-default-color="#cccccc" placeholder="#cccccc" />
<label>Breadcrumb Separator Color</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Breadcrumb Background Color</label></li>
<li class="element-field">
<input type="text" name="fbc_settings_options[breadcrumb_background_color]" id="breadcrumb-background-color" class="fbc-color-picker" data-alpha="true" value="` + EscAttr(s.BackgroundColor) + `" data-default-color="#edeff0" placeholder="#edeff0" />
<label>Breadcrumb Background Color</label>
</li>
</ul>
<ul class="form-elements">
<li class="field-label"><label>Breadcrumb Font Size</label></li>
<li class="element-field">
<input type="text" name="fbc_settings_options[breadcrumb_font_size]" id="breadcrumb-font-size" placeholder="12px" class="fbc-breadcrumb-font-size numbers-only" value="` + EscAttr(itoa(s.FontSize)) + `"  />
<span class="add-on">px</span>
<label>Breadcrumb Font Size</label>
</li>
</ul>
<div class="clear"></div>`
}
