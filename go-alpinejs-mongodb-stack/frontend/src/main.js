import './style.css';
import Lang from './lang.js';
import Alpine from 'alpinejs';

function ensureLangCookie() {
        if (!document.cookie.includes('lang=')) {
                document.cookie = 'lang=en; path=/; max-age=31536000'; // 1 year
        }
}

(async () => {
        ensureLangCookie();
        await Lang.init();

        window.Lang = Lang;

        Alpine.data('lang', () => Lang);
        window.Alpine = Alpine;
        Alpine.start();
})();
