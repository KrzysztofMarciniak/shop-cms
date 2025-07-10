import './style.css';
import Lang from './lang.js';
import Alpine from 'alpinejs';

function ensureLangCookie() {
        if (!document.cookie.includes('lang=')) {
                document.cookie = 'lang=en; path=/; max-age=31536000'; // 1 year
        }
        
}

function ensureThemeLocal() {
    if (!localStorage.getItem('theme')) {
        localStorage.setItem('theme', 'dark');
    }
}

export function useFormHandler(submitFn, { onSuccessMsg = '', onErrorMsg = '' } = {}) {
        return {
                loading: false,
                errorMessage: '',
                successMessage: '',
                async handle(...args) {
                        this.errorMessage = '';
                        this.successMessage = '';
                        this.loading = true;
                        try {
                                const data = await submitFn(...args);
                                this.successMessage = onSuccessMsg || data.message || '';
                                return data;
                        } catch (err) {
                                if (err?.lang_code) {
                                        this.errorMessage = window.Lang.t(err.lang_code);
                                } else {
                                        this.errorMessage = onErrorMsg || err?.message || '';
                                }
                                throw err;
                        } finally {
                                this.loading = false;
                        }
                },
        };
}
(async () => {
        ensureLangCookie();
        ensureThemeLocal();
        await Lang.init();

        window.Lang = Lang;
        window.useFormHandler = useFormHandler;

        Alpine.data('lang', () => Lang);
        window.Alpine = Alpine;
        Alpine.start();
})();
