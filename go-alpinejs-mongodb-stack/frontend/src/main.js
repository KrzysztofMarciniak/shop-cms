import './style.css';
import Lang from './lang.js';
import Alpine from 'alpinejs';

function ensureLangCookie() {
        if (!document.cookie.includes('lang=')) {
                const lang = (navigator.language || navigator.userLanguage || 'en').slice(0, 2);
                const supported = ['de', 'en', 'fre', 'jp', 'pl', 'zh'];
                const chosen = supported.includes(lang) ? lang : 'en';
                document.cookie = `lang=${chosen}; path=/; max-age=31536000`;
        }
}
function ensureThemeLocal() {
        if (!localStorage.getItem('theme')) {
                localStorage.setItem('theme', 'dark');
        }
}
export function useFormHandler(url, method = 'POST', fields = []) {
        return {
                loading: false,
                errorMessage: '',
                successMessage: '',

                async handle(data) {
                        this.errorMessage = '';
                        this.successMessage = '';
                        this.loading = true;

                        try {
                                const payload = {};
                                for (const field of fields) {
                                        if (!(field in data)) throw new Error(`Missing field: ${field}`);
                                        payload[field] = data[field];
                                }

                                const response = await fetch(url, {
                                        method,
                                        headers: { 'Content-Type': 'application/json' },
                                        body: JSON.stringify(payload),
                                });

                                const result = await response.json();

                                if (!response.ok) throw result;

                                this.successMessage = result.lang_code
                                        ? window.Lang.t(result.lang_code)
                                        : result.message
                                          ? window.Lang.t(result.message)
                                          : '';

                                return result;
                        } catch (error) {
                                const code = error.lang_code || 'Generic_Error_Network';
                                this.errorMessage = window.Lang.t(code);
                                throw error;
                        } finally {
                                this.loading = false;
                        }
                },
        };
}

// Global notification system
window.globalNotificationState = {
        show: false,
        message: '',
        type: 'success'
};

window.showGlobalNotification = function(message, type = 'success') {
        window.globalNotificationState.message = message;
        window.globalNotificationState.type = type;
        window.globalNotificationState.show = true;
        
        // Trigger cart update event if it's a cart-related notification
        if (message.toLowerCase().includes('cart') || message.toLowerCase().includes('added')) {
                window.dispatchEvent(new CustomEvent('cartUpdated'));
        }
        
        // Auto-hide after 4 seconds
        setTimeout(() => {
                window.globalNotificationState.show = false;
        }, 4000);
};

(async () => {
        ensureLangCookie();
        ensureThemeLocal();
        await Lang.init();
        window.Lang = Lang;
        window.useFormHandler = useFormHandler;
        Alpine.data('lang', () => Lang);
        window.Alpine = Alpine;
        Alpine.start();
    	delete Alpine.version;
    	delete window.Alpine.version;
})();
