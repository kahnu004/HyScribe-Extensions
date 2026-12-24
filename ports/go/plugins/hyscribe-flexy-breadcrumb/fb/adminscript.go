// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

// AdminJS is the settings page script: tab switching, number-only inputs,
// and color picker / icon picker init when available. The original's AJAX
// save handler is replaced with a normal form submit because HyScribe
// processes settings through the standard options.php POST.
const AdminJS = `
(function () {
    'use strict';

    // Toggle Settings Option's Tabs
    window.toggleDiv = function (id) {
        if (!id || id.indexOf('#') !== 0) {
            return;
        }
        var items = document.querySelectorAll('.sub-menu li');
        for (var i = 0; i < items.length; i++) {
            items[i].classList.remove('active');
        }
        var link = document.querySelector('.sub-menu a[href="' + id + '"]');
        if (link) {
            link.closest('li').classList.add('active');
        }
        var sections = document.querySelectorAll('.main-content > div');
        for (var j = 0; j < sections.length; j++) {
            sections[j].style.display = 'none';
        }
        var target = document.querySelector(id);
        if (target) {
            target.style.display = '';
        }
        if (window.history && window.history.replaceState) {
            window.history.replaceState(null, null, id + '-show');
        }
    };

    document.addEventListener('DOMContentLoaded', function () {

        // Tab click delegation
        var tabLinks = document.querySelectorAll('.sub-menu a[href^="#"]');
        for (var i = 0; i < tabLinks.length; i++) {
            tabLinks[i].addEventListener('click', function (e) {
                e.preventDefault();
                window.toggleDiv(this.getAttribute('href'));
            });
        }

        // On load: show saved/active tab
        var hash = window.location.hash ? window.location.hash.substring(1) : '';
        var id = hash ? hash.split('-show')[0] : '';
        if (id && document.getElementById(id)) {
            var items = document.querySelectorAll('.sub-menu li');
            for (var j = 0; j < items.length; j++) {
                items[j].classList.remove('active');
            }
            var activeLink = document.querySelector('.sub-menu a[href="#' + id + '"]');
            if (activeLink) {
                activeLink.closest('li').classList.add('active');
            }
            var sections = document.querySelectorAll('.main-content > div');
            for (var k = 0; k < sections.length; k++) {
                sections[k].style.display = 'none';
            }
            document.getElementById(id).style.display = '';
        }

        // WP Color Picker (if jQuery and wpColorPicker are available)
        if (typeof jQuery !== 'undefined' && jQuery.fn && jQuery.fn.wpColorPicker) {
            jQuery('.fbc-color-picker').wpColorPicker();
        }

        // Accept Numbers Input Only
        var numInputs = document.querySelectorAll('.numbers-only');
        for (var n = 0; n < numInputs.length; n++) {
            numInputs[n].addEventListener('keypress', function (evt) {
                var charCode = evt.which || evt.keyCode;
                if (charCode > 31 && (charCode < 48 || charCode > 57)) {
                    evt.preventDefault();
                }
            });
        }

        // The form submits normally to options.php (no AJAX).
        // HyScribe handles the POST through its settings infrastructure.
    });
})();`
