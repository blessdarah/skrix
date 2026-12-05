import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { Check, ChevronLeft, CircleAlert, Paperclip, Smartphone, X } from 'lucide-react';
import { useRef } from 'react';

import { Card } from '@/components/ApplicationStatus';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useDay } from '@/components/Fees';
import { TextArea } from '@/components/Field';
import { formatBytes } from '@/components/FileUpload';
import {
    changeOf,
    type HelpRequest,
    HelpStatusPill,
    type HelpStatus,
    type Message,
    Thread,
    useRequestTitle,
} from '@/components/HelpRequests';
import { formatPhone, useWhen } from '@/components/Payments';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface Props {
    request: HelpRequest & { application?: { number: string | null } };
    handler: string | null;
    thread: Message[];
    phone: string | null;
}

/** The steps a request goes through, each with when it happened. */
function History({ request, thread }: { request: HelpRequest; thread: Message[] }) {
    const { t } = useTranslation();
    const when = useWhen();
    const first = (status: HelpStatus) => thread.find((m) => m.event === status)?.created_at ?? null;
    const steps: { key: string; at: string | null; current: boolean; note?: string }[] = [
        { key: 'sent', at: request.created_at, current: false },
        { key: 'in_review', at: first('in_review'), current: request.status === 'in_review' },
    ];
    if (first('needs_info') || request.status === 'needs_info') {
        steps.push({
            key: request.status === 'needs_info' ? 'needs_info' : 'needs_info_done',
            at: first('needs_info'),
            current: request.status === 'needs_info',
        });
    }
    steps.push({ key: 'resolved', at: request.resolved_at, current: false });

    return (
        <ol className="flex flex-col">
            {steps.map((step, i) => {
                const done = step.at !== null && !step.current;

                return (
                    <li key={step.key} className="relative flex gap-3 pb-4 last:pb-0">
                        {i < steps.length - 1 && (
                            <span
                                className="absolute top-6 left-[11px] h-[calc(100%-20px)] w-px bg-border"
                                aria-hidden
                            />
                        )}
                        <span
                            className={cn(
                                'z-10 flex size-6 shrink-0 items-center justify-center rounded-full border-2',
                                step.current
                                    ? 'border-amber-500 bg-amber-500 text-white'
                                    : done
                                      ? 'border-leaf-500 bg-leaf-500 text-white'
                                      : 'border-border bg-bg',
                            )}
                        >
                            {done && <Check className="size-3.5" aria-hidden />}
                            {step.current && <CircleAlert className="size-3.5" aria-hidden />}
                        </span>
                        <span className="flex flex-col">
                            <span
                                className={cn(
                                    'text-base font-semibold',
                                    step.current && 'text-amber-700',
                                    !done && !step.current && 'text-text-muted',
                                )}
                            >
                                {t(`help.history.${step.key}` as TranslationKey)}
                            </span>
                            {step.at && <span className="text-sm text-text-subtle">{when(step.at)}</span>}
                        </span>
                    </li>
                );
            })}
        </ol>
    );
}

export default function Request({ request, handler, thread, phone }: Props) {
    const { t } = useTranslation();
    const day = useDay();
    const title = useRequestTitle();
    const flash = usePage().flash as { status?: string };
    const picker = useRef<HTMLInputElement>(null);
    const form = useForm<{ body: string; file: File | null }>({ body: '', file: null });
    const path = `/apply/requests/${request.id}`;
    const change = changeOf(request);
    const resolved = request.status === 'resolved';
    const send = () =>
        form.post(`${path}/replies`, { forceFormData: true, preserveScroll: true, onSuccess: () => form.reset() });

    return (
        <>
            <Head title={title(request)} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <header className="flex flex-col gap-1.5">
                    <Link
                        href="/apply/requests"
                        className="flex items-center gap-1 text-sm text-text-muted hover:text-text"
                    >
                        <ChevronLeft className="size-4" aria-hidden />
                        {t('help.myRequests')}
                    </Link>
                    <div className="flex flex-wrap items-center gap-3">
                        <h1 className="font-display text-2xl font-semibold tracking-tight">{title(request)}</h1>
                        <HelpStatusPill status={request.status} />
                    </div>
                    <span className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                        {request.number && <CodePill>{request.number}</CodePill>}
                        {t(`help.kinds.${request.kind}` as TranslationKey)}
                        {change && <span>· {change}</span>}
                    </span>
                </header>

                {flash.status === 'requestSent' && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <Check className="size-4" aria-hidden />
                        {t('help.sent', { date: day(request.reply_by, false) })}
                    </p>
                )}
                {request.status === 'needs_info' && request.info_due_on && (
                    <section
                        role="status"
                        className="flex items-start gap-3 rounded-xl border border-amber-500/30 bg-amber-50 px-4 py-3.5"
                    >
                        <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-amber-500 text-white">
                            <CircleAlert className="size-4" aria-hidden />
                        </span>
                        <span className="flex flex-col gap-0.5 text-base">
                            <span className="font-semibold text-amber-700">
                                {t('help.needsInfo', { date: day(request.info_due_on, false) })}
                            </span>
                            <span>{t('help.needsInfoLead')}</span>
                        </span>
                    </section>
                )}

                <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                    <section className="flex flex-col gap-5 self-start rounded-xl border border-border bg-bg p-4 md:p-6">
                        <Thread messages={thread} mine="applicant" />
                        {resolved ? (
                            <p className="rounded-md bg-surface px-4 py-3 text-sm text-text-muted">
                                {t('help.closed')}{' '}
                                <Link href="/apply/requests/create" className="font-semibold text-primary">
                                    {t('help.newRequest')}
                                </Link>
                            </p>
                        ) : (
                            <form
                                className="flex flex-col gap-3 border-t border-border pt-5"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    send();
                                }}
                            >
                                <label htmlFor="reply" className="text-sm font-semibold">
                                    {t('help.replyTo')}
                                </label>
                                <TextArea
                                    id="reply"
                                    invalid={Boolean(form.errors.body)}
                                    maxLength={2000}
                                    value={form.data.body}
                                    onChange={(event) => form.setData('body', event.target.value)}
                                />
                                {form.errors.body && <p className="text-xs text-danger">{form.errors.body}</p>}
                                {form.data.file && (
                                    <span className="flex w-fit items-center gap-2 rounded-md border border-border px-3 py-2 text-sm">
                                        <Paperclip className="size-4 text-text-subtle" aria-hidden />
                                        {form.data.file.name}
                                        <span className="text-xs text-text-subtle">
                                            {formatBytes(form.data.file.size)}
                                        </span>
                                        <button
                                            type="button"
                                            aria-label={t('help.removeFile')}
                                            onClick={() => form.setData('file', null)}
                                            className="text-text-subtle hover:text-text"
                                        >
                                            <X className="size-4" />
                                        </button>
                                    </span>
                                )}
                                {form.errors.file && <p className="text-xs text-danger">{form.errors.file}</p>}
                                <div className="flex flex-wrap items-center gap-3">
                                    <input
                                        ref={picker}
                                        type="file"
                                        accept="image/*,application/pdf"
                                        className="hidden"
                                        onChange={(event) => form.setData('file', event.target.files?.[0] ?? null)}
                                    />
                                    <Button type="button" onClick={() => picker.current?.click()}>
                                        <Paperclip className="size-4" aria-hidden />
                                        {t('help.attach')}
                                    </Button>
                                    <span className="ml-auto text-xs text-text-subtle">{t('help.fileTypes')}</span>
                                    <Button type="submit" variant="primary" loading={form.processing}>
                                        {t('help.sendReply')}
                                    </Button>
                                </div>
                            </form>
                        )}
                    </section>
                    <aside className="flex flex-col gap-4">
                        <Card title={t('help.details')}>
                            <dl className="flex flex-col divide-y divide-border text-base">
                                {[
                                    [t('help.tracking'), request.number && <CodePill>{request.number}</CodePill>],
                                    [t('help.type'), t(`help.kinds.${request.kind}` as TranslationKey)],
                                    ...(change ? [[t('help.change'), change]] : []),
                                    [
                                        t('help.application'),
                                        request.application?.number && (
                                            <CodePill>{request.application.number}</CodePill>
                                        ),
                                    ],
                                    [t('help.handledBy'), handler ?? t('help.notYet')],
                                ].map(([label, value], i) => (
                                    <div key={i} className="flex items-center justify-between gap-3 py-2.5">
                                        <dt className="text-text-muted">{label}</dt>
                                        <dd className="text-right font-medium">{value}</dd>
                                    </div>
                                ))}
                            </dl>
                        </Card>
                        <Card title={t('help.status.title')}>
                            <History request={request} thread={thread} />
                        </Card>
                        {phone && (
                            <p className="flex items-start gap-2 rounded-lg bg-surface px-4 py-3 text-sm text-text-muted">
                                <Smartphone className="mt-0.5 size-4 shrink-0" aria-hidden />
                                {t('help.smsNote', { phone: formatPhone(phone) })}
                            </p>
                        )}
                    </aside>
                </div>
            </div>
        </>
    );
}

Request.layout = ApplicantLayout;
