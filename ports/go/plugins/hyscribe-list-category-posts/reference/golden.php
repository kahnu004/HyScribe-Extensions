<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records golden outputs from the PHP List Category Posts plugin.
// Usage: php golden.php <wp-path> <mode>
// Modes:
//   activate  - activation defaults
//   shortcode - shortcode rendering for various attribute sets
//   link      - plugin_row_meta filter output

$wp_path = $argv[1] ?? (getenv('WP_PATH') ?: die("Usage: php golden.php <wp-path> <mode>\n"));
$mode    = $argv[2] ?? 'activate';

$_SERVER['HTTP_HOST']   = 'wordpress.test';
$_SERVER['REQUEST_URI'] = '/';
$_SERVER['SERVER_PORT'] = '443';
$_SERVER['HTTPS']       = 'on';

define('WP_USE_THEMES', false);
require $wp_path . '/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

$plugin_file = 'list-category-posts/list-category-posts.php';

function row($case, $kind, $data) {
    echo $case . "\t" . $kind . "\t" . $data . "\n";
}

switch ($mode) {
case 'activate':
    // Ensure plugin is active
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    row('numberposts', 'option', get_option('numberposts'));
    row('lcp_pagination', 'option', get_option('lcp_pagination') ?: '(empty)');
    break;

case 'shortcode':
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    // Get a category that has posts
    $cats = get_categories(['number' => 1, 'orderby' => 'count', 'order' => 'DESC']);
    if (empty($cats)) {
        row('no_categories', 'error', 'No categories found');
        break;
    }
    $cat = $cats[0];
    $catid = $cat->cat_ID;

    // Basic shortcode
    $html = do_shortcode('[catlist id=' . $catid . ' numberposts=3]');
    row('basic', 'html', json_encode($html));

    // With date
    $html = do_shortcode('[catlist id=' . $catid . ' numberposts=2 date=yes]');
    row('with_date', 'html', json_encode($html));

    // With author
    $html = do_shortcode('[catlist id=' . $catid . ' numberposts=2 author=yes]');
    row('with_author', 'html', json_encode($html));

    // With excerpt
    $html = do_shortcode('[catlist id=' . $catid . ' numberposts=2 excerpt=yes excerpt_size=10]');
    row('with_excerpt', 'html', json_encode($html));

    // With catlink
    $html = do_shortcode('[catlist id=' . $catid . ' numberposts=2 catlink=yes]');
    row('with_catlink', 'html', json_encode($html));

    // No posts text
    $html = do_shortcode('[catlist id=99999 no_posts_text="Nothing here"]');
    row('no_posts', 'html', json_encode($html));

    // Ordered list
    $html = do_shortcode('[catlist id=' . $catid . ' numberposts=2 template=ol]');
    row('ordered_list', 'html', json_encode($html));

    // Div template
    $html = do_shortcode('[catlist id=' . $catid . ' numberposts=2 template=div]');
    row('div_template', 'html', json_encode($html));
    break;

case 'link':
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    // Test plugin_row_meta filter
    $input = ['Version 0.96.0'];
    $output = apply_filters('plugin_row_meta', $input, $plugin_file);
    row('meta_links', 'json', json_encode($output));
    break;
}
