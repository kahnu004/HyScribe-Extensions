<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records golden outputs from the PHP Flexy Breadcrumb 1.3.2 plugin.
// Usage: php golden.php <wp-path> <mode>
// Modes:
//   activate  - activation defaults
//   shortcode - shortcode rendering on various pages
//   settings  - settings page output

$wp_path = $argv[1] ?? (getenv('WP_PATH') ?: die("Usage: php golden.php <wp-path> <mode>\n"));
$mode    = $argv[2] ?? 'activate';

$_SERVER['HTTP_HOST']   = 'wordpress.test';
$_SERVER['REQUEST_URI'] = '/';
$_SERVER['SERVER_PORT'] = '443';
$_SERVER['HTTPS']       = 'on';

define('WP_USE_THEMES', false);
require $wp_path . '/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

$plugin_file = 'flexy-breadcrumb/flexy-breadcrumb.php';

function row($case, $kind, $data) {
    echo $case . "\t" . $kind . "\t" . json_encode($data, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE) . "\n";
}

switch ($mode) {
case 'activate':
    delete_option('fbc_settings_options');
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    row('defaults', 'option', get_option('fbc_settings_options'));
    break;

case 'shortcode':
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    $html = do_shortcode('[flexy_breadcrumb]');
    row('front_page', 'html', $html);
    break;

case 'settings':
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    row('stored', 'option', get_option('fbc_settings_options'));
    break;
}
