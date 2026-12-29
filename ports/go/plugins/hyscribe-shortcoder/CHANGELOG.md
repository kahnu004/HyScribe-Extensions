<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# Changelog

## 6.7

Initial port of Shortcoder 6.7 by Aakash Chakravarthy.

Ported:
- `[sc]` shortcode with name and sc_id lookup
- Custom post type `shortcoder` with `sc_tag` taxonomy
- Custom parameter replacement (`%%param:default%%`)
- WordPress parameter replacement (`$$url$$`, `$$title$$`, `$$post_id$$`, etc.)
- Custom field replacement (`$$custom_field:name:default$$`)
- Per-shortcode settings (disable, disable for admin, device filtering)
- Nested shortcode execution via host's `do_shortcode`
- Settings page (default editor, default content, list content, sanitization,
  editor insert permission)
- Plugin action links
- Activation (version option)

Not yet ported:
- Admin post editor UI (edit.php, form.php) with code/text/visual editors
- TinyMCE button for inserting shortcodes
- Gutenberg block for inserting shortcodes
- Insert window (admin-ajax popup)
- Import/export guidance UI
- Changelog popup
- Custom column display in All Shortcodes list
- CodeMirror integration
- i18n / translations
- Migration from pre-5.0 option-based storage
- Custom capabilities and role registration
- Block execution (`do_blocks`) in shortcode content
