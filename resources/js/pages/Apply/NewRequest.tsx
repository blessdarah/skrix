import { Head, Link, useForm } from '@inertiajs/react';
import { Check, ChevronLeft, Lock } from 'lucide-react';

import { Card } from '@/components/ApplicationStatus';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useDay } from '@/components/Fees';
import { Field, TextArea, TextInput } from '@/components/Field';
import { FileUpload } from '@/components/FileUpload';
import { type HelpKind, kindIcons } from '@/components/HelpRequests';
import { formatPhone } from '@/components/Payments';
import { Select } from '@/components/Select';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface Props {
    application: { id: number; number: string | null; name: string; date_of_birth: string | null };
    phone: string | null;
    replyDays: number;
}

const kinds: HelpKind[] = ['correction', 'payment', 'document', 'other'];

export default function NewRequest({ application, phone, replyDays }: Props) {
    const { t } = useTranslation();
    const day = useDay();
    const form = useForm<{
        application: number;
        kind: HelpKind;
        subject: string;
        field: 'name' | 'date_of_birth';
        requested_value: string;
        body: string;
        file: File | null;
    }>({
        application: application.id,
        kind: 'correction',
        subject: '',
        field: 'name',
        requested_value: '',
        body: '',
        file: null,
    });
    const correction = form.data.kind === 'correction';
    const current =
        form.data.field === 'name'
            ? application.name
            : application.date_of_birth
              ? day(application.date_of_birth)
              : t('help.form.notGiven');
    const submit = () => form.post('/apply/requests', { forceFormData: true });

    return (
        <>
            <Head title={t('help.form.title')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <header className="flex flex-col gap-1.5">
                    <Link
                        href="/apply/requests"
                        className="flex items-center gap-1 text-sm text-text-muted hover:text-text"
                    >
                        <ChevronLeft className="size-4" aria-hidden />
                        {t('help.title')}
                    </Link>
                    <h1 className="font-display text-2xl font-semibold tracking-tight">{t('help.form.title')}</h1>
                    <span className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                        {application.number && <CodePill>{application.number}</CodePill>}
                        {application.name}
                    </span>
                </header>
                <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                    <form
                        className="flex flex-col gap-5 rounded-xl border border-border bg-bg p-4 md:p-6"
                        onSubmit={(event) => {
                            event.preventDefault();
                            submit();
                        }}
                    >
                        <fieldset className="flex flex-col gap-2.5">
                            <legend className="mb-2.5 text-sm font-semibold">{t('help.form.what')}</legend>
                            <div className="grid gap-2.5 sm:grid-cols-2">
                                {kinds.map((kind) => {
                                    const Icon = kindIcons[kind];
                                    const chosen = form.data.kind === kind;

                                    return (
                                        <label
                                            key={kind}
                                            className={cn(
                                                'flex cursor-pointer items-start gap-3 rounded-lg border px-3.5 py-3',
                                                chosen
                                                    ? 'border-primary bg-cobalt-50/40 ring-2 ring-cobalt-100'
                                                    : 'border-border hover:border-border-strong',
                                            )}
                                        >
                                            <input
                                                type="radio"
                                                name="kind"
                                                value={kind}
                                                checked={chosen}
                                                onChange={() => form.setData('kind', kind)}
                                                className="mt-1 accent-primary"
                                            />
                                            <span className="flex flex-col">
                                                <span className="flex items-center gap-1.5 font-semibold">
                                                    <Icon className="size-4 text-text-subtle" aria-hidden />
                                                    {t(`help.kinds.${kind}` as TranslationKey)}
                                                </span>
                                                <span className="text-sm text-text-muted">
                                                    {t(`help.kinds.${kind}Lead` as TranslationKey)}
                                                </span>
                                            </span>
                                        </label>
                                    );
                                })}
                            </div>
                        </fieldset>
                        <hr className="border-border" />

                        {correction ? (
                            <>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label={t('help.form.which')} error={form.errors.field}>
                                        {() => (
                                            <Select
                                                value={form.data.field}
                                                onChange={(field) => {
                                                    form.setData((data) => ({ ...data, field, requested_value: '' }));
                                                }}
                                                options={[
                                                    { value: 'name' as const, label: t('help.fields.name') },
                                                    {
                                                        value: 'date_of_birth' as const,
                                                        label: t('help.fields.date_of_birth'),
                                                    },
                                                ]}
                                            />
                                        )}
                                    </Field>
                                    <Field label={t('help.form.onRecord')}>
                                        {(field) => <TextInput id={field.id} value={current} readOnly disabled />}
                                    </Field>
                                </div>
                                <Field
                                    label={t(`help.form.correct.${form.data.field}` as TranslationKey)}
                                    hint={t('help.form.asOnCertificate')}
                                    error={form.errors.requested_value}
                                >
                                    {(field) => (
                                        <TextInput
                                            id={field.id}
                                            aria-describedby={field.describedBy}
                                            invalid={field.invalid}
                                            type={form.data.field === 'date_of_birth' ? 'date' : 'text'}
                                            value={form.data.requested_value}
                                            onChange={(event) => form.setData('requested_value', event.target.value)}
                                        />
                                    )}
                                </Field>
                                <Field
                                    label={t('help.form.why')}
                                    aside={t('help.form.optional')}
                                    error={form.errors.body}
                                >
                                    {(field) => (
                                        <TextArea
                                            id={field.id}
                                            invalid={field.invalid}
                                            maxLength={2000}
                                            value={form.data.body}
                                            onChange={(event) => form.setData('body', event.target.value)}
                                        />
                                    )}
                                </Field>
                                <FileUpload
                                    label={t('help.form.evidence')}
                                    value={form.data.file}
                                    onChange={(file) => form.setData('file', file)}
                                    error={form.errors.file}
                                />
                            </>
                        ) : (
                            <>
                                <Field label={t('help.form.subject')} error={form.errors.subject}>
                                    {(field) => (
                                        <TextInput
                                            id={field.id}
                                            invalid={field.invalid}
                                            maxLength={120}
                                            placeholder={t(`help.form.subjectHint.${form.data.kind}` as TranslationKey)}
                                            value={form.data.subject}
                                            onChange={(event) => form.setData('subject', event.target.value)}
                                        />
                                    )}
                                </Field>
                                <Field label={t('help.form.message')} error={form.errors.body}>
                                    {(field) => (
                                        <TextArea
                                            id={field.id}
                                            invalid={field.invalid}
                                            maxLength={2000}
                                            value={form.data.body}
                                            onChange={(event) => form.setData('body', event.target.value)}
                                        />
                                    )}
                                </Field>
                                <FileUpload
                                    label={t('help.form.attach')}
                                    value={form.data.file}
                                    onChange={(file) => form.setData('file', file)}
                                    error={form.errors.file}
                                />
                            </>
                        )}
                        {form.errors.application && <p className="text-sm text-danger">{form.errors.application}</p>}
                        <hr className="border-border" />
                        <div className="flex flex-wrap items-center justify-end gap-3">
                            {phone && (
                                <span className="mr-auto text-sm text-text-muted">
                                    {t('help.form.textYou', { phone: formatPhone(phone) })}
                                </span>
                            )}
                            <Button href="/apply/requests">{t('common.cancel')}</Button>
                            <Button type="submit" variant="primary" loading={form.processing}>
                                {t('help.form.send')}
                            </Button>
                        </div>
                    </form>
                    <aside className="flex flex-col gap-4">
                        <Card title={t('help.next.title')}>
                            <ol className="flex flex-col gap-3">
                                {(['one', 'two', 'three'] as const).map((step, i) => (
                                    <li key={step} className="flex gap-3 text-base">
                                        <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-sand-100 text-xs font-semibold">
                                            {i + 1}
                                        </span>
                                        {t(`help.next.${step}` as TranslationKey, { days: replyDays })}
                                    </li>
                                ))}
                            </ol>
                        </Card>
                        <Card title={t('help.corrected.title')}>
                            <ul className="flex flex-col gap-2.5 text-base">
                                <li className="flex items-center gap-2">
                                    <Check className="size-4 text-leaf-700" aria-hidden />
                                    {t('help.corrected.name')}
                                </li>
                                <li className="flex items-center gap-2">
                                    <Check className="size-4 text-leaf-700" aria-hidden />
                                    {t('help.corrected.dateOfBirth')}
                                </li>
                                <li className="flex items-center gap-2 text-text-muted">
                                    <Lock className="size-4" aria-hidden />
                                    {t('help.corrected.choices')}
                                </li>
                            </ul>
                        </Card>
                    </aside>
                </div>
            </div>
        </>
    );
}

NewRequest.layout = ApplicantLayout;
