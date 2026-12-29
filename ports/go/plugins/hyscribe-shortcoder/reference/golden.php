<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records golden outputs from the PHP Shortcoder plugin.
// Usage: php golden.php <wp-path> <mode>
// Modes:
//   activate  - activation defaults
//   shortcode - shortcode execution for various inputs
//   link      - plugin_action_links filter output

$wp_path = $argv[1] ?? (getenv('WP_PATH') ?: die("Usage: php golden.php <wp-path> <mode>\n"));
$mode    = $argv[2] ?? 'activate';

$_SERVER['HTTP_HOST']   = 'wordpress.test';
$_SERVER['REQUEST_URI'] = '/';
$_SERVER['SERVER_PORT'] = '443';
$_SERVER['HTTPS']       = 'on';

define('WP_USE_THEMES', false);
require $wp_path . '/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

$plugin_file = 'shortcoder/shortcoder.php';

function row($case, $kind, $data) {
    echo $case . "\t" . $kind . "\t" . $data . "\n";
}

switch ($mode) {
case 'activate':
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    row('version', 'option', get_option('shortcoder_version'));
    row('settings', 'option', json_encode(get_option('sc_settings')));
    break;

case 'shortcode':
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    // Create a test shortcode post
    $post_id = wp_insert_post(array(
        'post_title' => 'test-golden',
        'post_name' => 'test-golden',
        'post_content' => '<p>Hello %%name:World%%!</p>',
        'post_type' => 'shortcoder',
        'post_status' => 'publish',
    ));
    if ($post_id) {
        update_post_meta($post_id, '_sc_disable_sc', 'no');
        update_post_meta($post_id, '_sc_disable_admin', 'no');
        update_post_meta($post_id, '_sc_allowed_devices', 'all');

        // Reset cached shortcodes
        Shortcoder::$shortcodes = array();

        // Basic execution
        $html = do_shortcode('[sc name="test-golden"]');
        row('basic', 'html', json_encode($html));

        // With parameter
        $html = do_shortcode('[sc name="test-golden" name_param="Alice"]');
        row('with_param', 'html', json_encode($html));

        // Missing name
        $html = do_shortcode('[sc]');
        row('missing_name', 'html', json_encode($html));

        // Nonexistent
        $html = do_shortcode('[sc name="does-not-exist"]');
        row('nonexistent', 'html', json_encode($html));

        // Clean up
        wp_delete_post($post_id, true);
    }
    break;

case 'link':
    if (!is_plugin_active($plugin_file)) {
        activate_plugin($plugin_file);
    }
    $input = array('deactivate' => '<a href="#">Deactivate</a>');
    $output = apply_filters('plugin_action_links_' . $plugin_file, $input);
    row('action_links', 'json', json_encode($output));
    break;
}
