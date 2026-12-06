import { useForm } from '@inertiajs/react';
import { ArrowRight, Ban, CircleCheck, FileText, Paperclip, UserCheck } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { Drawer } from '@/components/Drawer';
import { useDay } from '@/components/Fees';
import { Field, TextArea } from '@/components/Field';
import { formatBytes } from '@/components/FileUpload';
import type { HelpRequest, Message } from '@/components/HelpRequests';
import { useWhen } from '@/components/Payments';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

export interface Correction {
    sources: {
        key: string;
        label: string;
        label_fr: string;
        status: string;
        file: { name: string; size: number; url: string } | null;
    }[];
    checked_by: string | null;
    approved_by: string | null;
    record_note: string | null;
    sent_at: string | null;
    approvers: string[];
    can_send: boolean;
    can_decide: boolean;
    own_correction: boolean;
}

/** A corrected value as people read it: a date of birth is shown as a day. */
export function useCorrectedValue() {
    const day = useDay();

    return (field: HelpRequest['field'], value: string | null) =>
        !value ? '—' : field === 'date_of_birth' ? day(value) : value;
}

function Callout({
    tone,
    icon,
    title,
    children,
}: {
    tone: 'cobalt' | 'danger' | 'muted';
    icon: React.ReactNode;
    title: string;
    children: React.ReactNode;
}) {
    return (
        <div
            className={cn(
                'flex gap-3 rounded-xl border p-4',
                tone === 'cobalt' && 'border-cobalt-100 bg-cobalt-50/60',
                tone === 'danger' && 'border-red-200 bg-red-50',
                tone === 'muted' && 'border-border bg-surface',
            )}
        >
            <span
                className={cn(
                    'flex size-8 shrink-0 items-center justify-center rounded-full text-white',
                    tone === 'cobalt' && 'bg-primary',
                    tone === 'danger' && 'bg-red-600',
                    tone === 'muted' && 'bg-sand-500',
                )}
            >
                {icon}
            </span>
            <div className="flex min-w-0 flex-col gap-1 text-sm">
                <span
                    className={cn(
                        'text-base font-semibold',
                        tone === 'cobalt' && 'text-cobalt-700',
                        tone === 'danger' && 'text-red-700',
                    )}
                >
                    {title}
                </span>
                {children}
            </div>
        </div>
    );
}

/**
 * Reviews a name or date-of-birth correction: the officer checks it against
 * the applicant's documents and sends it for approval, and a second officer
 * approves it, which changes the record, or sends it back.
 */
export function CorrectionDrawer({
    open,
    onClose,
    request,
    correction,
    thread,
}: {
    open: boolean;
    onClose: () => void;
    request: HelpRequest;
    correction: Correction;
    thread: Message[];
}) {
    const { t, locale } = useTranslation();
    const when = useWhen();
    const shown = useCorrectedValue();
    const path = `/staff/students/requests/${request.id}`;
    const deciding = request.status === 'awaiting_approval';
    const field = t(`requests.correction.fields.${request.field}` as TranslationKey);
    const [sendingBack, setSendingBack] = useState(false);
    const sending = useForm({ checked: false, record_note: '' });
    const decision = useForm({ comment: '' });
    const done = { preserveScroll: true, onSuccess: () => onClose() };
    const uploads = thread.filter((message) => !message.from_staff && message.file);

    const footer = deciding ? (
        correction.can_decide ? (
            sendingBack ? (
                <>
                    <Button onClick={() => setSendingBack(false)}>{t('common.cancel')}</Button>
                    <Button
                        variant="primary"
                        loading={decision.processing}
                        onClick={() => decision.post(`${path}/correction-returns`, done)}
                    >
                        {t('requests.correction.sendBackButton')}
                    </Button>
                </>
            ) : (
                <>
                    <Button onClick={() => setSendingBack(true)}>{t('requests.correction.sendBack')}</Button>
                    <Button
                        variant="primary"
                        loading={decision.processing}
                        onClick={() => decision.post(`${path}/correction-approvals`, done)}
                    >
                        {t('requests.correction.approveButton')}
                    </Button>
                </>
            )
        ) : (
            <>
                <Button onClick={onClose}>{t('common.cancel')}</Button>
                <Button variant="primary" disabled>
                    {t('requests.correction.approveButton')}
                </Button>
            </>
        )
    ) : (
        <>
            <Button onClick={onClose}>{t('common.cancel')}</Button>
            <Button
                variant="primary"
                loading={sending.processing}
                onClick={() => sending.post(`${path}/corrections`, done)}
            >
                {t('requests.correction.send')}
            </Button>
        </>
    );

    return (
        <Drawer
            open={open}
            onClose={onClose}
            width={480}
            title={t(deciding ? 'requests.correction.approveTitle' : 'requests.correction.reviewTitle', { field })}
            subtitle={
                <span className="flex flex-wrap items-center gap-2">
                    <span className="rounded bg-sand-100 px-1.5 py-0.5 font-mono text-xs text-text">
                        {request.number}
                    </span>
                    {request.subject}
                </span>
            }
            footerNote={
                deciding
                    ? correction.can_decide
                        ? t('requests.correction.changesOnApproval')
                        : t('requests.correction.nothingChanged')
                    : t('requests.correction.applicantSeesReview')
            }
            footer={footer}
        >
            <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-2">
                <div className="flex flex-col gap-1 rounded-lg border border-border bg-bg px-3.5 py-3">
                    <span className="text-xs font-semibold tracking-wide text-text-muted uppercase">
                        {t('requests.correction.onRecord')}
                    </span>
                    <span className="text-lg font-semibold break-words">
                        {shown(request.field, request.current_value)}
                    </span>
                </div>
                <ArrowRight className="size-4 text-text-subtle" aria-hidden />
                <div className="flex flex-col gap-1 rounded-lg border-2 border-leaf-500/60 bg-bg px-3.5 py-3">
                    <span className="text-xs font-semibold tracking-wide text-leaf-700 uppercase">
                        {t('requests.correction.correctTo')}
                    </span>
                    <span className="text-lg font-semibold break-words">
                        {shown(request.field, request.requested_value)}
                    </span>
                </div>
            </div>

            <section className="flex flex-col gap-2">
                <h3 className="text-sm font-semibold">{t('requests.correction.sources')}</h3>
                {uploads.length + correction.sources.length === 0 ? (
                    <p className="text-sm text-text-muted">{t('requests.correction.noSources')}</p>
                ) : (
                    <ul className="flex flex-col divide-y divide-border rounded-lg border border-border bg-bg">
                        {uploads.map((message) => (
                            <li key={`m${message.id}`} className="flex items-center gap-3 px-3.5 py-2.5">
                                <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-amber-50 text-amber-700">
                                    <Paperclip className="size-4" aria-hidden />
                                </span>
                                <span className="flex min-w-0 grow flex-col">
                                    <span className="truncate text-sm font-semibold">{message.file!.name}</span>
                                    <span className="text-xs text-text-muted">
                                        {t('requests.correction.withRequest')} · {when(message.created_at)} ·{' '}
                                        {formatBytes(message.file!.size)}
                                    </span>
                                </span>
                                <a
                                    href={message.file!.url}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-sm font-semibold text-primary"
                                >
                                    {t('requests.correction.open')}
                                </a>
                            </li>
                        ))}
                        {correction.sources.map((source) => (
                            <li key={source.key} className="flex items-center gap-3 px-3.5 py-2.5">
                                <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-cobalt-50 text-cobalt-700">
                                    <FileText className="size-4" aria-hidden />
                                </span>
                                <span className="flex min-w-0 grow flex-col">
                                    <span className="truncate text-sm font-semibold">
                                        {locale === 'fr' && source.label_fr ? source.label_fr : source.label}
                                    </span>
                                    <span className="text-xs text-text-muted">
                                        {t('requests.correction.applicationDocument')} ·{' '}
                                        {t(`admissionRecords.states.${source.status}` as TranslationKey)}
                                    </span>
                                </span>
                                {source.file && (
                                    <a
                                        href={source.file.url}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="text-sm font-semibold text-primary"
                                    >
                                        {t('requests.correction.open')}
                                    </a>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            {deciding ? (
                <>
                    {correction.checked_by && correction.sent_at && (
                        <p className="flex items-center gap-2 text-sm">
                            <CircleCheck className="size-4 text-leaf-700" aria-hidden />
                            {t('requests.correction.checkedBy', {
                                name: correction.checked_by,
                                date: when(correction.sent_at),
                            })}
                        </p>
                    )}
                    <section className="flex flex-col gap-1.5">
                        <h3 className="text-sm font-semibold">{t('requests.correction.recordNote')}</h3>
                        <p className="rounded-lg border border-border bg-bg px-3.5 py-3 text-base whitespace-pre-line">
                            {correction.record_note}
                        </p>
                        {correction.checked_by && (
                            <span className="text-xs text-text-subtle">
                                {t('requests.correction.writtenBy', { name: correction.checked_by })}
                            </span>
                        )}
                    </section>
                    {correction.own_correction ? (
                        <Callout
                            tone="danger"
                            icon={<Ban className="size-4" aria-hidden />}
                            title={t('requests.correction.ownTitle')}
                        >
                            {t('requests.correction.ownLead')}
                        </Callout>
                    ) : correction.can_decide ? (
                        <Callout
                            tone="cobalt"
                            icon={<UserCheck className="size-4" aria-hidden />}
                            title={t('requests.correction.dutiesTitle')}
                        >
                            {t('requests.correction.dutiesLead', { name: correction.checked_by ?? '' })}
                        </Callout>
                    ) : (
                        <Callout
                            tone="muted"
                            icon={<UserCheck className="size-4" aria-hidden />}
                            title={t('requests.correction.waitingTitle')}
                        >
                            {t('requests.correction.waitingLead')}
                        </Callout>
                    )}
                    {sendingBack && (
                        <Field label={t('requests.correction.sendBackReason')} error={decision.errors.comment}>
                            {(f) => (
                                <TextArea
                                    id={f.id}
                                    invalid={f.invalid}
                                    maxLength={2000}
                                    value={decision.data.comment}
                                    onChange={(event) => decision.setData('comment', event.target.value)}
                                />
                            )}
                        </Field>
                    )}
                </>
            ) : (
                <>
                    <label className="flex items-start gap-2.5 text-sm">
                        <input
                            type="checkbox"
                            checked={sending.data.checked}
                            onChange={(event) => sending.setData('checked', event.target.checked)}
                            className="mt-0.5 size-4 accent-primary"
                        />
                        {t('requests.correction.checked')}
                    </label>
                    {sending.errors.checked && <p className="-mt-2 text-xs text-danger">{sending.errors.checked}</p>}
                    <Field
                        label={t('requests.correction.recordNote')}
                        hint={t('requests.correction.recordNoteHint')}
                        error={sending.errors.record_note}
                    >
                        {(f) => (
                            <TextArea
                                id={f.id}
                                aria-describedby={f.describedBy}
                                invalid={f.invalid}
                                maxLength={1000}
                                value={sending.data.record_note}
                                onChange={(event) => sending.setData('record_note', event.target.value)}
                            />
                        )}
                    </Field>
                    <Callout
                        tone="cobalt"
                        icon={<UserCheck className="size-4" aria-hidden />}
                        title={t('requests.correction.secondTitle')}
                    >
                        <span>{t('requests.correction.secondLead')}</span>
                        <span className="font-semibold">
                            {correction.approvers.length > 0
                                ? t('requests.correction.goesTo', { names: correction.approvers.join(', ') })
                                : t('requests.correction.noApprover')}
                        </span>
                    </Callout>
                </>
            )}
        </Drawer>
    );
}
