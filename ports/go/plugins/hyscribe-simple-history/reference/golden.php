<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records Simple History 5.39.1 over WordPress, run inside the site's PHP:
//   php golden.php <wp-path>
// Outputs tab-separated rows: case\tkind\tdata.

if ($argc < 2) {
    fwrite(STDERR, "Usage: php golden.php <wp-path>\n");
    exit(1);
}

$wp_path = rtrim($argv[1], '/');
$_SERVER['HTTP_HOST'] = 'wordpress.test';
$_SERVER['REQUEST_URI'] = '/wp-admin/index.php?page=simple_history_page';
$_SERVER['REQUEST_METHOD'] = 'GET';
$_SERVER['SERVER_NAME'] = 'wordpress.test';
$_SERVER['SERVER_PORT'] = '443';
define('WP_USE_THEMES', false);
require $wp_path . '/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

const FLAGS = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;

function out($case, $kind, $data) {
    echo $case, "\t", $kind, "\t", json_encode($data, FLAGS), "\n";
}

$plugin_file = 'simple-history/index.php';

// Activate and record what options exist.
delete_option('simple_history_db_version');
activate_plugin($plugin_file);
out('fresh', 'db_version', get_option('simple_history_db_version'));
deactivate_plugins($plugin_file, true);

// Capability check.
$admin = get_user_by('login', 'admin');
if ($admin) {
    wp_set_current_user($admin->ID);
    out('capability', 'manage_options', current_user_can('manage_options') ? '1' : '0');
}
