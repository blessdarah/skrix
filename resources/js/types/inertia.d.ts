import type { Locale } from '@/lib/i18n';

export interface SharedProps {
    name: string;
    status: string | null;
    locale: Locale;
    locales: Locale[];
    [key: string]: unknown;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: SharedProps;
    }
}
