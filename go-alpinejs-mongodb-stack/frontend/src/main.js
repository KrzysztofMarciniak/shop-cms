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

export function useFormHandler(url, method = 'POST', fields = [], useGlobalNotifications = false) {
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

                                const successMsg = result.lang_code
                                        ? window.Lang.t(result.lang_code)
                                        : result.message
                                          ? window.Lang.t(result.message)
                                          : '';

                                this.successMessage = successMsg;
                                
                                if (useGlobalNotifications && successMsg) {
                                        window.showGlobalNotification(successMsg, 'success');
                                }

                                return result;
                        } catch (error) {
                                const code = error.lang_code || 'Generic_Error_Network';
                                const errorMsg = window.Lang.t(code);
                                this.errorMessage = errorMsg;
                                
                                if (useGlobalNotifications && errorMsg) {
                                        window.showGlobalNotification(errorMsg, 'error');
                                }
                                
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
        type: 'success',
        timeout: null
};

window.showGlobalNotification = function(message, type = 1, duration = 4000) {
        const state = window.globalNotificationState;
        
        // Clear existing timeout if notification is already showing
        if (state.timeout) {
                clearTimeout(state.timeout);
                state.timeout = null;
        }
        
        state.message = message;
        state.type = type;
        state.show = true;
        
        // Trigger cart update event if it's a cart-related notification
        if (message.toLowerCase().includes('cart') || message.toLowerCase().includes('added')) {
                window.dispatchEvent(new CustomEvent('cartUpdated'));
        }
        
        // Auto-hide after specified duration
        if (duration > 0) {
                state.timeout = setTimeout(() => {
                        state.show = false;
                        state.timeout = null;
                }, duration);
        }
};

window.hideGlobalNotification = function() {
        const state = window.globalNotificationState;
        if (state.timeout) {
                clearTimeout(state.timeout);
                state.timeout = null;
        }
        state.show = false;
};

(async () => {
        ensureLangCookie();
        
        await Lang.init();
        window.Lang = Lang;
        window.useFormHandler = useFormHandler;
        Alpine.data('lang', () => Lang);
        window.Alpine = Alpine;
        
        // Helper to watch for form handler messages and show global notifications
        window.watchFormMessages = function(formHandler) {
                const originalHandle = formHandler.handle.bind(formHandler);
                formHandler.handle = async function(data) {
                        try {
                                const result = await originalHandle(data);
                                if (formHandler.successMessage) {
                                        window.showGlobalNotification(formHandler.successMessage, 'success');
                                }
                                return result;
                        } catch (error) {
                                if (formHandler.errorMessage) {
                                        window.showGlobalNotification(formHandler.errorMessage, 'error');
                                }
                                throw error;
                        }
                };
                return formHandler;
        };
        
        Alpine.start();
    	delete Alpine.version;
    	delete window.Alpine.version;
})();
