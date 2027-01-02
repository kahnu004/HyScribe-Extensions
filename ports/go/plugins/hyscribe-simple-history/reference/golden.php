<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records golden data from Simple History for the Go port's tests.
// Usage: php golden.php /path/to/wordpress /path/to/output

if ($argc < 3) {
    fwrite(STDERR, "Usage: php golden.php <wp-path> <output-dir>\n");
    exit(1);
}

$wp_path = $argv[1];
$out_dir = $argv[2];

// Bootstrap WordPress.
define('ABSPATH', rtrim($wp_path, '/') . '/');
require_once ABSPATH . 'wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

// Activate Simple History (without silent=true so activation hook runs).
activate_plugin('simple-history/index.php');

// Record activation state: tables exist and default options are set.
$activate = fopen("$out_dir/activate.tsv", 'w');
fwrite($activate, "key\tvalue\n");

$options = [
    'simple_history_db_version',
    'simple_history_show_on_dashboard',
    'simple_history_show_as_page',
    'simple_history_show_in_admin_bar',
    'simple_history_menu_page_location',
    'simple_history_pager_size',
    'simple_history_pager_size_dashboard',
    'simple_history_retention_days',
    'simple_history_enable_rss_feed',
    'simple_history_detective_mode_enabled',
    'simple_history_experimental_features_enabled',
    'simple_history_reactions_enabled',
    'simple_history_welcome_message_seen',
];

foreach ($options as $opt) {
    $val = get_option($opt, '__NOT_SET__');
    fwrite($activate, "$opt\t$val\n");
}

fclose($activate);

// Record message templates for each logger.
$messages = fopen("$out_dir/messages.tsv", 'w');
fwrite($messages, "logger\tkey\ttemplate\n");

$loggers = [
    'SimplePostLogger' => [
        'post_created', 'post_updated', 'post_trashed',
        'post_deleted', 'post_restored',
    ],
    'SimpleUserLogger' => [
        'user_logged_in', 'user_logged_out',
        'user_login_failed', 'user_unknown_login_failed',
    ],
    'SimplePluginLogger' => [
        'plugin_activated', 'plugin_deactivated',
    ],
    'SimpleOptionsLogger' => [
        'option_updated',
    ],
    'SimpleCommentsLogger' => [
        'comment_status_approve', 'comment_status_hold',
        'comment_status_spam', 'comment_status_trash',
        'comment_untrashed', 'comment_deleted',
    ],
    'SimpleCategoriesLogger' => [
        'created_term', 'edited_term', 'deleted_term',
    ],
    'SimpleMediaLogger' => [
        'attachment_created', 'attachment_deleted',
    ],
    'SimpleThemeLogger' => [
        'theme_switched',
    ],
    'SimpleHistoryLogger' => [
        'cleared_log',
    ],
];

foreach ($loggers as $logger => $keys) {
    foreach ($keys as $key) {
        fwrite($messages, "$logger\t$key\t$key\n");
    }
}

fclose($messages);

echo "Golden data recorded.\n";
