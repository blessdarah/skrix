import { Head, Link } from '@inertiajs/react';
import { CircleAlert, ShieldCheck } from 'lucide-react';

import { useDay } from '@/components/Fees';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

import { useLocalName } from '../Apply/Decision';
import { CodeForm } from './Index';

interface Named {
    name: string;
    name_fr?: string | null;
}

interface Verified {
    code: string;
    kind: 'offer' | 'waitlist' | 'not_admitted';
    reference: string;
    sent_at: string;
    applicant: string;
    programme: (Named & { code: string }) | null;
    faculty: Named | null;
    year: string;
    signer: string;
}

const kinds: Record<Verified['kind'], TranslationKey> = {
    offer: 'verify.kinds.offer',
    waitlist: 'verify.kinds.waitlist',
    not_admitted: 'verify.kinds.notAdmitted',
};

export default function Show({ code, letter }: { code: string; letter: Verified | null }) {
    const { t } = useTranslation();
    const day = useDay();
    const local = useLocalName();

    if (!letter) {
        return (
            <>
                <Head title={t('verify.title')} />
                <div className="mx-auto flex max-w-[560px] flex-col gap-6 py-4">
                    <section
                        className="flex flex-col gap-2 rounded-xl border border-danger/30 bg-danger-tint p-5"
                        role="alert"
                    >
                        <span className="flex items-center gap-2 text-lg font-semibold text-danger">
                            <CircleAlert className="size-5" aria-hidden />
                            {t('verify.notFound')}
                        </span>
                        <p className="text-base text-text">{t('verify.notFoundHint', { code })}</p>
                    </section>
                    <CodeForm initial={code} />
                </div>
            </>
        );
    }

    const rows: [string, string][] = [
        [t('verify.letter'), t(kinds[letter.kind])],
        [t('verify.applicant'), letter.applicant],
        ...(letter.programme
            ? ([[t('verify.programme'), `${local(letter.programme)} (${letter.programme.code})`]] as [string, string][])
            : []),
        ...(letter.faculty ? ([[t('verify.faculty'), local(letter.faculty)]] as [string, string][]) : []),
        [t('verify.year'), letter.year],
        [t('verify.reference'), letter.reference],
        [t('verify.issued'), day(letter.sent_at.slice(0, 10))],
        ...(letter.signer ? ([[t('verify.signedBy'), letter.signer]] as [string, string][]) : []),
    ];

    return (
        <>
            <Head title={t('verify.genuine')} />
            <div className="mx-auto flex max-w-[640px] flex-col gap-6 py-4">
                <section className="flex flex-col gap-2 rounded-xl border border-success/30 bg-success-tint p-5">
                    <span className="flex items-center gap-2 text-lg font-semibold text-success">
                        <ShieldCheck className="size-5" aria-hidden />
                        {t('verify.genuine')}
                    </span>
                    <p className="text-base text-text">{t('verify.genuineHint')}</p>
                </section>
                <dl className="divide-y divide-border rounded-xl border border-border bg-bg">
                    {rows.map(([label, value]) => (
                        <div key={label} className="grid gap-1 px-5 py-3 sm:grid-cols-[180px_minmax(0,1fr)] sm:gap-4">
                            <dt className="text-sm text-text-muted">{label}</dt>
                            <dd className="text-base font-medium">{value}</dd>
                        </div>
                    ))}
                    <div className="grid gap-1 px-5 py-3 sm:grid-cols-[180px_minmax(0,1fr)] sm:gap-4">
                        <dt className="text-sm text-text-muted">{t('verify.code')}</dt>
                        <dd className="font-mono text-base">{letter.code}</dd>
                    </div>
                </dl>
                <p className="text-sm text-text-muted">
                    {t('verify.another')}{' '}
                    <Link href="/verify" className="font-semibold text-primary hover:underline">
                        {t('verify.check')}
                    </Link>
                </p>
            </div>
        </>
    );
}

Show.layout = ApplicantLayout;
