<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records the Change Username plugin's behaviour from PHP WordPress for the
// golden tests in cu/golden_test.go. Each output line is case\tkind\tdata.
//
// Usage: php golden.php <wp-path>
//
// wp-path is the WordPress installation root (e.g. /path/to/wordpress).

if ($argc < 2) {
    fwrite(STDERR, "Usage: php golden.php <wp-path>\n");
    exit(1);
}

$wp_path = $argv[1];
$_SERVER['HTTP_HOST'] = 'wordpress.test';
$_SERVER['REQUEST_URI'] = '/';
$_SERVER['SERVER_PROTOCOL'] = 'HTTP/1.1';
$_SERVER['REQUEST_METHOD'] = 'GET';
define('WP_USE_THEMES', false);
define('ABSPATH', rtrim($wp_path, '/') . '/');
require ABSPATH . 'wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

$plugin_file = WP_PLUGIN_DIR . '/change-username/change-username.php';
if (!file_exists($plugin_file)) {
    fwrite(STDERR, "Plugin not installed at $plugin_file\n");
    exit(1);
}

// Activate the plugin.
activate_plugin('change-username/change-username.php');

// Load the plugin's functions.
require_once $plugin_file;
require_once WP_PLUGIN_DIR . '/change-username/src/functions.php';

// Record: does the admin have edit_users?
$admin = get_user_by('login', 'admin');
if ($admin) {
    wp_set_current_user($admin->ID);
    $can = current_user_can('edit_users') ? '1' : '0';
    echo "capability\tcheck\t$can\n";
}

// Record: what does username_exists return for a known user?
$id = username_exists('admin');
echo "username_exists\tadmin\t" . ($id ? $id : '0') . "\n";

// Record: what does username_exists return for an unknown user?
$id = username_exists('nonexistent_user_xyz');
echo "username_exists\tnonexistent\t" . ($id ? $id : '0') . "\n";
