import { Head, Link, router, usePage } from '@inertiajs/react';
import { ChevronLeft, Printer } from 'lucide-react';

import type { Application } from '@/components/Application';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { DecisionLetter, type LetterContent } from '@/components/DecisionLetter';
import { useDay } from '@/components/Fees';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

import type { Outcome } from './Decision';

interface Props {
    application: Application;
    outcome: Outcome & { letter: NonNullable<Outcome['letter']> };
    letter: LetterContent;
    language: 'en' | 'fr';
}

export default function Letter({ application, outcome, letter, language }: Props) {
    const { t } = useTranslation();
    const day = useDay();
    const { institution } = usePage().props;
    const path = `/apply/applications/${application.id}`;
    const offer = outcome.letter.kind === 'offer';
    const intake = application.intake;
    const title = offer ? t('apply.letter.offerTitle') : t('apply.letter.title');

    return (
        <>
            <Head title={title} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <header className="flex flex-wrap items-end justify-between gap-4 print:hidden">
                    <div className="flex flex-col gap-1.5">
                        <Link
                            href={`${path}/decision`}
                            className="flex items-center gap-1 text-sm text-text-muted hover:text-text"
                        >
                            <ChevronLeft className="size-4" aria-hidden />
                            {t('apply.decision.title')}
                        </Link>
                        <h1 className="font-display text-2xl font-semibold tracking-tight">{title}</h1>
                        <span className="flex flex-wrap items-center gap-2 text-base text-text-muted">
                            <CodePill>{outcome.letter.reference}</CodePill>
                            {t('apply.letter.sent', { date: day(outcome.letter.sent_at.slice(0, 10)) })}
                        </span>
                    </div>
                    <Button onClick={() => window.print()}>
                        <Printer className="size-4" aria-hidden />
                        {t('apply.letter.print')}
                    </Button>
                </header>

                <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
                    <section className="-mx-4 min-w-0 bg-sand-100 p-3 md:mx-0 md:rounded-xl md:p-8 print:bg-transparent print:p-0">
                        <div className="mx-auto max-w-[680px]">
                            <DecisionLetter
                                letter={letter}
                                institution={institution.name}
                                faculty={localFaculty(outcome, language)}
                            />
                        </div>
                    </section>

                    <aside className="flex flex-col gap-4 lg:sticky lg:top-6 print:hidden">
                        <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-5">
                            <span className="text-base font-semibold">{t('apply.letter.view')}</span>
                            <div className="grid grid-cols-2 rounded-md bg-sand-100 p-1" role="radiogroup">
                                {(['en', 'fr'] as const).map((option) => (
                                    <button
                                        key={option}
                                        type="button"
                                        role="radio"
                                        aria-checked={language === option}
                                        onClick={() =>
                                            router.get(
                                                `${path}/letter`,
                                                { locale: option },
                                                { preserveScroll: true, preserveState: true, replace: true },
                                            )
                                        }
                                        className={cn(
                                            'rounded-sm py-1.5 text-sm',
                                            language === option
                                                ? 'bg-bg font-semibold text-text shadow-sm'
                                                : 'text-text-muted',
                                        )}
                                    >
                                        {option === 'en' ? 'English' : 'Français'}
                                    </button>
                                ))}
                            </div>
                            <span className="text-sm text-text-muted">{t('apply.letter.printHint')}</span>
                        </section>
                        {offer && intake.accept_by && (
                            <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-5">
                                <span className="text-base font-semibold">
                                    {t('apply.letter.acceptBy', { date: day(intake.accept_by) })}
                                </span>
                                <Link
                                    href={`${path}/decision`}
                                    className="flex items-center justify-center rounded-md bg-primary px-4 py-2.5 text-base font-semibold text-white hover:bg-primary-hover"
                                >
                                    {t('apply.letter.toDecision')}
                                </Link>
                            </section>
                        )}
                    </aside>
                </div>
            </div>
        </>
    );
}

Letter.layout = ApplicantLayout;

function localFaculty(outcome: Outcome, locale: string) {
    const faculty = outcome.programme?.department?.faculty;
    if (!faculty) return undefined;

    return locale === 'fr' && faculty.name_fr ? faculty.name_fr : faculty.name;
}
