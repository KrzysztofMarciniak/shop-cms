// currency.js
// Minimal currency helper with localStorage + fetch from /api/products/currencies

const STORAGE_KEY = 'currencies';
const API_ENDPOINT = '/api/products/currencies';

let currencyMap = new Map();

/**
 * Store an array of currencies (each {code,name,symbol}) in memory + localStorage
 * @param {Array<{code:string,name:string,symbol:string}>} arr
 */
export function StoreCurrencyData(arr = []) {
        currencyMap.clear();
        arr.forEach(({ code, name, symbol }) => {
                if (code) {
                        currencyMap.set(code.toLowerCase(), { name: name || '', symbol: symbol || '' });
                }
        });
        try {
                localStorage.setItem(STORAGE_KEY, JSON.stringify(arr));
        } catch {
                // ignore localStorage errors
        }
}

/**
 * Load currency data from localStorage and store in memory.
 * Returns true if successful, false if nothing found or parse failed.
 */
export function GetCurrencyData() {
        try {
                const raw = localStorage.getItem(STORAGE_KEY);
                if (!raw) return false;
                const arr = JSON.parse(raw);
                if (!Array.isArray(arr)) return false;
                StoreCurrencyData(arr);
                return true;
        } catch {
                return false;
        }
}

/**
 * Fetch currency data from the API endpoint and store it.
 * Returns a Promise that resolves when done.
 */
export async function FetchAndStoreCurrencyData() {
        try {
                const res = await fetch(API_ENDPOINT, { credentials: 'same-origin' });
                if (!res.ok) throw new Error(`Failed to fetch currencies: ${res.status}`);
                const json = await res.json();
                const arr = Array.isArray(json) ? json : Array.isArray(json.currencies) ? json.currencies : null;
                if (!arr) throw new Error('Invalid currencies response');
                StoreCurrencyData(arr);
        } catch (err) {
                console.error('currency.js fetch error:', err);
                throw err;
        }
}

/**
 * Convert a currency code (like 'usd') to a string like "US Dollar ($)".
 * Returns the code itself if no data found.
 *
 * @param {string} code
 * @returns {string}
 */
export function CodeToText(code) {
        if (!code) return '';
        const c = currencyMap.get(code.toLowerCase());
        if (!c) return code;
        return `${c.name} (${c.symbol})`;
}
