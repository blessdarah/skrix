import { Head, router } from '@inertiajs/react';
import { ShieldCheck } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { Button } from '@/components/Button';
import { Field, TextInput } from '@/components/Field';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { useTranslation } from '@/lib/i18n';

export default function Index() {
    const { t } = useTranslation();

    return (
        <>
            <Head title={t('verify.title')} />
            <div className="mx-auto flex max-w-[560px] flex-col gap-6 py-4">
                <header className="flex flex-col gap-2">
                    <span className="flex size-10 items-center justify-center rounded-md bg-success-tint text-success">
                        <ShieldCheck className="size-5" aria-hidden />
                    </span>
                    <h1 className="font-display text-2xl font-semibold tracking-tight">{t('verify.title')}</h1>
                    <p className="text-base text-text-muted">{t('verify.intro')}</p>
                </header>
                <CodeForm />
            </div>
        </>
    );
}

Index.layout = ApplicantLayout;

export function CodeForm({ initial = '' }: { initial?: string }) {
    const { t } = useTranslation();
    const [code, setCode] = useState(initial);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        router.get('/verify', { code });
    };

    return (
        <form onSubmit={submit} className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-5">
            <Field label={t('verify.code')} hint={t('verify.codeHint')}>
                {({ id, describedBy }) => (
                    <TextInput
                        id={id}
                        aria-describedby={describedBy}
                        mono
                        required
                        autoComplete="off"
                        autoCapitalize="characters"
                        spellCheck={false}
                        placeholder="HU-V7K2-9QPD"
                        value={code}
                        onChange={(event) => setCode(event.target.value)}
                    />
                )}
            </Field>
            <Button type="submit" variant="primary" className="self-start">
                {t('verify.check')}
            </Button>
        </form>
    );
}
