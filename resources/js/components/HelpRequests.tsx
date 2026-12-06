import { CircleHelp, FileText, Paperclip, PencilLine, Receipt } from 'lucide-react';
import type { ReactNode } from 'react';

import { Avatar } from '@/components/Avatar';
import { formatBytes } from '@/components/FileUpload';
import { useWhen } from '@/components/Payments';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

export type HelpKind = 'correction' | 'payment' | 'document' | 'other';
export type HelpStatus = 'new' | 'in_review' | 'needs_info' | 'replied' | 'awaiting_approval' | 'resolved';
export type HelpEvent = HelpStatus | 'corrected' | 'sent_back';

export interface HelpRequest {
    id: number;
    number: string | null;
    application_id: number;
    kind: HelpKind;
    subject: string;
    field: 'name' | 'date_of_birth' | null;
    current_value: string | null;
    requested_value: string | null;
    status: HelpStatus;
    reply_by: string;
    info_due_on: string | null;
    resolved_at: string | null;
    corrected_at?: string | null;
    record_note?: string | null;
    created_at: string;
}

export interface Message {
    id: number;
    author: string;
    from_staff: boolean;
    internal: boolean;
    body: string | null;
    file: { name: string; size: number; url: string } | null;
    event: HelpEvent | null;
    created_at: string;
}

export const kindIcons: Record<HelpKind, typeof FileText> = {
    correction: PencilLine,
    payment: Receipt,
    document: FileText,
    other: CircleHelp,
};

const tones: Record<HelpStatus, string> = {
    new: 'bg-cobalt-50 text-cobalt-700',
    in_review: 'bg-sand-100 text-text-muted',
    needs_info: 'bg-amber-50 text-amber-700',
    replied: 'bg-violet-50 text-violet-700',
    awaiting_approval: 'bg-amber-50 text-amber-700',
    resolved: 'bg-leaf-50 text-leaf-700',
};

/** The status of a request; applicants and staff see "replied" from their own side. */
export function HelpStatusPill({ status, staff = false }: { status: HelpStatus; staff?: boolean }) {
    const { t } = useTranslation();
    const key =
        staff && (status === 'new' || status === 'replied') ? `help.status.${status}Staff` : `help.status.${status}`;

    return (
        <span
            className={cn(
                'flex w-fit items-center gap-1.5 rounded-full px-2.5 py-0.5 text-sm font-semibold whitespace-nowrap',
                tones[status],
            )}
        >
            <span className="size-1.5 rounded-full bg-current" aria-hidden />
            {t(key as TranslationKey)}
        </span>
    );
}

/** A request's title: what is being corrected, or the subject the applicant gave. */
export function useRequestTitle() {
    const { t } = useTranslation();

    return (request: Pick<HelpRequest, 'kind' | 'field' | 'subject'>) =>
        request.kind === 'correction' && request.field
            ? t(`help.fields.${request.field}Title` as TranslationKey)
            : request.subject;
}

/** "Name · Bi → Bih": the change a correction asks for. */
export function changeOf(request: Pick<HelpRequest, 'current_value' | 'requested_value'>) {
    if (request.requested_value === null) return null;

    return `${request.current_value || '—'} → ${request.requested_value}`;
}

export function Attachment({ file }: { file: NonNullable<Message['file']> }) {
    return (
        <a
            href={file.url}
            target="_blank"
            rel="noreferrer"
            className="mt-2 flex items-center gap-2 rounded-md border border-border bg-bg px-3 py-2 text-sm hover:border-border-strong"
        >
            <Paperclip className="size-4 shrink-0 text-text-subtle" aria-hidden />
            <span className="min-w-0 grow truncate font-medium">{file.name}</span>
            <span className="text-xs text-text-subtle">{formatBytes(file.size)}</span>
        </a>
    );
}

/**
 * The conversation: the applicant's messages on one side, admissions' on the
 * other, staff-only notes in amber, and status changes as dividers.
 */
export function Thread({
    messages,
    mine,
    notes,
}: {
    messages: Message[];
    mine: 'applicant' | 'staff';
    notes?: ReactNode;
}) {
    const { t } = useTranslation();
    const when = useWhen();

    return (
        <ol className="flex flex-col gap-5">
            {messages.map((message) => {
                const own = mine === 'staff' ? message.from_staff : !message.from_staff;
                const event = message.event && (
                    <li key={`${message.id}-event`} className="flex items-center gap-3 text-xs text-text-subtle">
                        <span className="h-px grow bg-border" aria-hidden />
                        <span
                            className={cn(
                                (message.event === 'needs_info' || message.event === 'awaiting_approval') &&
                                    'font-semibold text-amber-700',
                                message.event === 'corrected' && 'font-semibold text-leaf-700',
                            )}
                        >
                            {t(`help.events.${message.event}` as TranslationKey, { name: message.author })} ·{' '}
                            {when(message.created_at)}
                        </span>
                        <span className="h-px grow bg-border" aria-hidden />
                    </li>
                );
                if (!message.body && !message.file) return event;

                return [
                    event,
                    <li
                        key={message.id}
                        className={cn('flex gap-3', own && mine === 'applicant' && 'flex-row-reverse')}
                    >
                        {!(own && mine === 'applicant') && <Avatar name={message.author} size={30} />}
                        <div
                            className={cn(
                                'flex max-w-[85%] flex-col gap-1',
                                own && mine === 'applicant' && 'items-end',
                            )}
                        >
                            {!(own && mine === 'applicant') && (
                                <span className="flex flex-wrap items-center gap-2 text-sm">
                                    <span className="font-semibold">{message.author}</span>
                                    <span className="text-text-subtle">
                                        {message.from_staff ? t('help.admissionsOfficer') : t('help.applicant')}
                                    </span>
                                    {message.internal && (
                                        <span className="rounded-full bg-amber-50 px-2 py-0.5 text-xs font-semibold text-amber-700">
                                            {t('requests.internalNote')}
                                        </span>
                                    )}
                                </span>
                            )}
                            <div
                                className={cn(
                                    'rounded-xl px-4 py-3 text-base whitespace-pre-line',
                                    message.internal
                                        ? 'border border-dashed border-amber-500/50 bg-amber-50'
                                        : own && mine === 'applicant'
                                          ? 'bg-cobalt-50'
                                          : 'border border-border bg-surface',
                                )}
                            >
                                {message.body}
                                {message.file && <Attachment file={message.file} />}
                            </div>
                            <span className="text-xs text-text-subtle">
                                {own && mine === 'applicant' ? `${t('help.you')} · ` : ''}
                                {when(message.created_at)}
                                {message.internal ? ` · ${t('requests.notSent')}` : ''}
                            </span>
                        </div>
                    </li>,
                ];
            })}
            {notes}
        </ol>
    );
}
