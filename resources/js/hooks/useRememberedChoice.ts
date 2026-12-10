import { useState } from 'react';

const read = (key: string) => {
    try {
        return typeof window === 'undefined' ? '' : (window.localStorage.getItem(key) ?? '');
    } catch {
        return '';
    }
};

// Keeps a choice on this device so the cashier does not pick it again on the next sale.
export function useRememberedChoice(key: string): [string, (value: string) => void] {
    const [value, setValue] = useState(() => read(key));
    const remember = (next: string) => {
        setValue(next);
        try {
            window.localStorage.setItem(key, next);
        } catch {
            // Private browsing can refuse storage; the choice still holds for this page.
        }
    };
    return [value, remember];
}
