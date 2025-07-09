const Lang = {
        lang: 'en',
        dict: {},

        async init(lang = null) {
                this.lang = lang || this.getLangFromCookie() || 'en';
                this.dict = await this.loadDict(this.lang);
        },

        async loadDict(lang) {
                const key = `dict_${lang}`;
                const cached = localStorage.getItem(key);
                if (cached) return JSON.parse(cached);
                try {
                        const res = await fetch(`/lang/${lang}.json`);
                        if (!res.ok) throw new Error(`Failed to load /lang/${lang}.json`);
                        const dict = await res.json();
                        localStorage.setItem(key, JSON.stringify(dict));
                        return dict;
                } catch (e) {
                        console.error(e);
                        return {};
                }
        },

        getLangFromCookie() {
                return document.cookie
                        .split('; ')
                        .find((row) => row.startsWith('lang='))
                        ?.split('=')[1];
        },

        t(key) {
                if (!this.dict) return '[Translation error]';
                return this.dict[key] ?? `[Missing: ${key}]`;
        },
};

export default Lang;
