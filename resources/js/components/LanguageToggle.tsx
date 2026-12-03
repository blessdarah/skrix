import { cn } from '@/lib/cn';
import { type Locale, switchLocale, useTranslation } from '@/lib/i18n';

export function LanguageToggle({ long = false }: { long?: boolean }) {
    const { locale, t } = useTranslation();
    const options: Array<{ code: Locale; short: string; long: string }> = [
        { code: 'en', short: 'EN', long: t('common.english') },
        { code: 'fr', short: 'FR', long: t('common.french') },
    ];

    return (
        <div
            role="group"
            aria-label={t('common.language')}
            className="flex rounded-[10px] border border-border bg-sand-100 p-[3px] shadow-track"
        >
            {options.map((option) => (
                <button
                    key={option.code}
                    type="button"
                    lang={option.code}
                    aria-pressed={locale === option.code}
                    onClick={() => locale !== option.code && switchLocale(option.code)}
                    className={cn(
                        'h-7 rounded-[7px] px-2.5 text-xs font-medium transition',
                        locale === option.code
                            ? 'bg-bg font-semibold text-text shadow-thumb'
                            : 'text-text-muted hover:text-text',
                    )}
                >
                    {long ? option.long : option.short}
                </button>
            ))}
        </div>
    );
}
