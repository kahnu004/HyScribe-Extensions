// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

// AdminJS is the original flexy-breadcrumb-admin.js embedded for inline use.
const AdminJS = `
/**
 * Flexy Breadcrumb JS File - V 1.3.0
 *
 * @author PressTigers <support@presstigers.com>
 *
 * Actions List:
 * - Toggle Settings Option's Tabs Callback
 * - WP Color Picker Callback
 * - Accept Numbers Input Callback
 * - Save Settings Ajax Callback (jQuery 3.0+ compatible)
 * - Font Awesome Icon Picker Callback
 */
(function ($) {
    'use strict';

    $(document).ready(function () {

        // Toggle Settings Option's Tabs
        window.toggleDiv = function (id) {
            if (!id || id.indexOf('#') !== 0) {
                return;
            }
            $('.sub-menu li').removeClass('active');
            var $item = $('.sub-menu').find('a[href="' + id + '"]');
            $item.closest('li').addClass('active');
            $('.main-content').children().not('.save-options').hide();
            $(id).fadeIn(200);
            if (window.history && window.history.replaceState) {
                window.history.replaceState(null, null, id + '-show');
            } else {
                window.location.hash = id + '-show';
            }
        };

        // Tab click delegation
        $('.sub-menu').on('click', 'a[href^="#"]', function (e) {
            e.preventDefault();
            window.toggleDiv($(this).attr('href'));
        });

        // On load -> Show saved/active option's Tab
        var hash = window.location.hash.substring(1);
        var id = hash ? hash.split('-show')[0] : '';
        if (id && $('#' + id).length) {
            $('.sub-menu li').removeClass('active');
            var $activeItem = $('.sub-menu').find('a[href="#' + id + '"]');
            $activeItem.closest('li').addClass('active');
            $('.main-content').children().not('.save-options').hide();
            $('#' + id).show();
        }

        // WP Color Picker
        if ($.fn.wpColorPicker) {
            $('.fbc-color-picker').wpColorPicker();
        }

        // Accept Numbers Input Only
        $('.numbers-only').on('keypress', function (evt) {
            var charCode = (evt.which) ? evt.which : evt.keyCode;
            if (charCode > 31 && (charCode < 48 || charCode > 57)) {
                return false;
            }
            return true;
        });

        // Save Settings Options (jQuery 3.0+ compatible .done() / .fail())
        $('#fbc-options-form').on('submit', function (e) {
            e.preventDefault();
            $('.loading-div').fadeIn(100);
            $('.error-msg, .success-msg').hide();
            var formData = $(this).serialize();

            $.post('options.php', formData)
                .done(function () {
                    $('.loading-div').fadeOut(100);
                    $('.success-msg').slideDown();
                    setTimeout(function () {
                        $('.success-msg').slideUp();
                    }, 4000);
                })
                .fail(function () {
                    $('.loading-div').fadeOut(100);
                    $('.error-msg').slideDown();
                });

            return false;
        });

        // Font Awesome Icon Picker
        if ($.fn.iconpicker) {
            var $homeIcon = $('.fbc-home-icon');

            // Normalize existing value (e.g. 'fa fa-home' -> 'fa-home') so iconpicker matches it
            var initialVal = $homeIcon.val();
            if (initialVal) {
                var normalizedInitial = initialVal.replace(/^fa\s+/, '').trim();
                if (normalizedInitial !== initialVal) {
                    $homeIcon.val(normalizedInitial);
                }
            }

            $homeIcon.iconpicker({
                placement: 'bottomRight',
                selectedCustomClass: 'bg-primary',
                hideOnSelect: true,
                fullClassFormatter: function (val) {
                    val = val ? val.replace(/^fa\s+/, '').trim() : '';
                    return 'fa ' + val;
                }
            });

            // Synchronize addon icon preview on icon select, change, or typing
            var syncIconPreview = function () {
                var val = $homeIcon.val();
                if (val) {
                    var cleanClass = val.replace(/^fa\s+/, '').trim();
                    var fullClass = 'fa ' + cleanClass;
                    var $addon = $homeIcon.siblings('.input-group-addon');
                    if ($addon.length) {
                        var $i = $addon.find('i');
                        if (!$i.length) {
                            $addon.html('<i class="' + fullClass + '"></i>');
                        } else {
                            $i.attr('class', fullClass);
                        }
                    }
                }
            };

            $homeIcon.on('iconpickerSelected iconpickerSetValue change keyup', syncIconPreview);
            syncIconPreview();
        }
    });
})(jQuery);`
