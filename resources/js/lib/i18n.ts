import { router, usePage } from '@inertiajs/react';

import en from '../../lang/en.json';
import fr from '../../lang/fr.json';

export type Locale = 'en' | 'fr';

type Dictionary = typeof en;

type Leaves<T, Prefix extends string = ''> = {
    [K in keyof T & string]: T[K] extends string ? `${Prefix}${K}` : Leaves<T[K], `${Prefix}${K}.`>;
}[keyof T & string];

export type TranslationKey = Leaves<Dictionary>;

const dictionaries: Record<Locale, Dictionary> = { en, fr };

export function translate(locale: Locale, key: TranslationKey, replacements: Record<string, string | number> = {}) {
    const text = lookup(dictionaries[locale], key) ?? lookup(dictionaries.en, key) ?? key;

    return text.replace(/\{(\w+)\}/g, (match, name: string) =>
        name in replacements ? String(replacements[name]) : match,
    );
}

export function useTranslation() {
    const locale = usePage().props.locale ?? 'en';

    return {
        locale,
        t: (key: TranslationKey, replacements?: Record<string, string | number>) =>
            translate(locale, key, replacements),
    };
}

export function switchLocale(locale: Locale) {
    router.put('/language', { locale }, { preserveScroll: true, preserveState: true });
}

function lookup(dictionary: Dictionary, key: string): string | undefined {
    let node: unknown = dictionary;

    for (const part of key.split('.')) {
        if (typeof node !== 'object' || node === null) return undefined;
        node = (node as Record<string, unknown>)[part];
    }

    return typeof node === 'string' ? node : undefined;
}
