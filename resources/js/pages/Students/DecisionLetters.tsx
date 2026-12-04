import { Head, router, usePage } from '@inertiajs/react';
import { Check, Inbox, Lock, TriangleAlert } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { DecisionLetter, type LetterContent } from '@/components/DecisionLetter';
import { Modal, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { type Intake, intakeTitle } from '@/components/Intakes';
import { PageHeader } from '@/components/PageHeader';
import { Select } from '@/components/Select';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { cn } from '@/lib/cn';

import { ListStatus } from './AdmissionList';

type Kind = 'offer' | 'waitlist' | 'not_admitted';
type Locale = 'en' | 'fr';

interface Props {
    list: {
        id: number;
        code: string;
        version: number;
        status: 'pending' | 'returned' | 'approved';
        admission_intake_id: number;
        intake?: Intake;
        faculty?: { name: string; name_fr: string | null };
    };
    filter: { kind: Kind; application: number; locale: Locale };
    counts: Record<Kind, number>;
    applicants: { id: number; name: string; number: string | null; locale: string }[];
    preview: LetterContent | null;
    reach: { portal: number; email: number; sms: number; no_email: number };
    sent: { letters: number; emailed: number; texted: number; sent_at: string | null };
    waiting: number;
}

const kinds: Kind[] = ['offer', 'waitlist', 'not_admitted'];

export default function DecisionLetters({ list, filter, counts, applicants, preview, reach, sent, waiting }: Props) {
    const { t, locale } = useTranslation();
    const { flash, props } = usePage();
    const status = (flash as { status?: string }).status;
    const [email, setEmail] = useState(true);
    const [sms, setSms] = useState(true);
    const [confirming, setConfirming] = useState(false);
    const [testing, setTesting] = useState(false);
    const path = `/staff/students/admission-lists/${list.id}`;
    const visit = (params: Partial<Props['filter']>) =>
        router.get(`${path}/letters`, { ...filter, ...params }, { preserveState: true, preserveScroll: true });
    const faculty = locale === 'fr' && list.faculty?.name_fr ? list.faculty.name_fr : (list.faculty?.name ?? '');
    const letterFaculty =
        filter.locale === 'fr' && list.faculty?.name_fr ? list.faculty.name_fr : (list.faculty?.name ?? '');
    const sendTest = () => {
        setTesting(true);
        router.post(
            `${path}/letter-tests`,
            { application: filter.application, locale: filter.locale },
            { preserveScroll: true, onFinish: () => setTesting(false) },
        );
    };
    const crumbs = [
        { label: t('staff.studentsPanel.title') },
        ...(list.intake
            ? [
                  {
                      label: intakeTitle(list.intake, locale),
                      href: `/staff/students/reviews?intake=${list.admission_intake_id}`,
                  },
              ]
            : []),
        { label: t('admissionList.title', { faculty }), href: path },
        { label: t('letters.crumb') },
    ];

    return (
        <>
            <Head title={t('letters.title')} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={crumbs}
                    moduleIcon={<Inbox className="size-3.5" />}
                    title={t('letters.title')}
                    meta={
                        <span className="order-last mt-1 flex items-center gap-2">
                            <CodePill>
                                {list.code} v{list.version}
                            </CodePill>
                            <ListStatus status={list.status} />
                        </span>
                    }
                    actions={
                        <>
                            <Button disabled={testing || !preview} onClick={sendTest}>
                                {t('letters.test')}
                            </Button>
                            <Button variant="primary" disabled={waiting === 0} onClick={() => setConfirming(true)}>
                                {waiting === 0
                                    ? t('letters.allSent')
                                    : waiting === 1
                                      ? t('letters.sendOne')
                                      : t('letters.send', { count: waiting })}
                            </Button>
                        </>
                    }
                />

                {status?.startsWith('letters.') && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <Check className="size-4" aria-hidden />
                        {t(`letters.flash.${status.replace('letters.', '')}` as TranslationKey)}
                    </p>
                )}
                {sent.letters > 0 && sent.sent_at && (
                    <p className="rounded-md border border-leaf-200 bg-leaf-50 px-4 py-3 text-base text-leaf-800">
                        {t('letters.sentSummary', {
                            count: sent.letters,
                            when: new Date(sent.sent_at).toLocaleString(locale, {
                                day: 'numeric',
                                month: 'short',
                                hour: '2-digit',
                                minute: '2-digit',
                            }),
                            emailed: sent.emailed,
                            texted: sent.texted,
                        })}
                    </p>
                )}

                <div className="grid gap-6 lg:grid-cols-[320px_1fr]">
                    <aside className="flex flex-col gap-5">
                        <fieldset className="flex flex-col gap-2">
                            <legend className="mb-2 text-xs font-semibold tracking-wide text-text-subtle uppercase">
                                {t('letters.letter')}
                            </legend>
                            {kinds.map((kind) => (
                                <label
                                    key={kind}
                                    className={cn(
                                        'flex cursor-pointer items-center gap-3 rounded-md border px-4 py-3',
                                        filter.kind === kind
                                            ? 'border-cobalt-600 bg-cobalt-50 shadow-[0_0_0_3px_#3451D11A]'
                                            : 'border-border bg-bg',
                                    )}
                                >
                                    <input
                                        type="radio"
                                        name="kind"
                                        className="size-4 accent-primary"
                                        checked={filter.kind === kind}
                                        onChange={() => visit({ kind, application: 0 })}
                                    />
                                    <span className="flex-1 font-semibold text-text">
                                        {t(`letters.kinds.${kind}` as TranslationKey)}
                                    </span>
                                    <span className="text-sm text-text-muted tabular-nums">{counts[kind] ?? 0}</span>
                                </label>
                            ))}
                        </fieldset>

                        {applicants.length > 0 && (
                            <div className="flex flex-col gap-2">
                                <span className="text-sm font-semibold text-text">{t('letters.previewAs')}</span>
                                <Select
                                    value={filter.application}
                                    onChange={(id) => visit({ application: id, locale: undefined })}
                                    options={applicants.map((a) => ({
                                        value: a.id,
                                        label: a.number ? `${a.name} · ${a.number}` : a.name,
                                    }))}
                                />
                            </div>
                        )}

                        <div className="flex flex-col gap-2">
                            <span className="text-sm font-semibold text-text">{t('letters.language')}</span>
                            <div className="grid grid-cols-2 rounded-md bg-sand-100 p-1" role="radiogroup">
                                {(['en', 'fr'] as const).map((option) => (
                                    <button
                                        key={option}
                                        type="button"
                                        role="radio"
                                        aria-checked={filter.locale === option}
                                        onClick={() => visit({ locale: option })}
                                        className={cn(
                                            'rounded-sm py-1.5 text-sm',
                                            filter.locale === option
                                                ? 'bg-bg font-semibold text-text shadow-sm'
                                                : 'text-text-muted',
                                        )}
                                    >
                                        {option === 'en' ? 'English' : 'Français'}
                                    </button>
                                ))}
                            </div>
                            <span className="text-xs text-text-subtle">{t('letters.languageHint')}</span>
                        </div>

                        <fieldset className="flex flex-col gap-2">
                            <legend className="mb-2 text-sm font-semibold text-text">{t('letters.sendBy')}</legend>
                            <Channel label={t('letters.channels.portal')} count={reach.portal} checked disabled />
                            <Channel
                                label={t('letters.channels.email')}
                                count={reach.email}
                                checked={email}
                                onChange={setEmail}
                            />
                            <Channel
                                label={t('letters.channels.sms')}
                                count={reach.sms}
                                checked={sms}
                                onChange={setSms}
                            />
                        </fieldset>

                        {email && reach.no_email > 0 && (
                            <div className="flex gap-3 rounded-md border border-amber-200 bg-amber-50 px-4 py-3 text-sm">
                                <TriangleAlert className="mt-0.5 size-4 shrink-0 text-amber-600" aria-hidden />
                                <span className="flex flex-col">
                                    <span className="font-semibold text-amber-800">
                                        {t('letters.noEmail', { count: reach.no_email })}
                                    </span>
                                    <span className="text-text">{t('letters.noEmailLead')}</span>
                                </span>
                            </div>
                        )}

                        <p className="flex gap-2 text-xs text-text-subtle">
                            <Lock className="mt-0.5 size-3.5 shrink-0" aria-hidden />
                            {t('letters.logged')}
                        </p>
                    </aside>

                    <section className="flex flex-col gap-3 rounded-xl bg-sand-100 p-4">
                        <span className="text-sm text-text-muted">{t('letters.previewNote')}</span>
                        {preview ? (
                            <DecisionLetter
                                letter={preview}
                                institution={props.institution.name}
                                faculty={letterFaculty}
                                highlight
                            />
                        ) : (
                            <EmptyState title={t('letters.nobody')} />
                        )}
                    </section>
                </div>
            </div>

            <Presence when={confirming ? waiting : null}>
                {(count) => (
                    <SendModal path={path} count={count} email={email} sms={sms} onClose={() => setConfirming(false)} />
                )}
            </Presence>
        </>
    );
}

DecisionLetters.layout = StudentsLayout;

function Channel({
    label,
    count,
    checked,
    disabled = false,
    onChange,
}: {
    label: string;
    count: number;
    checked: boolean;
    disabled?: boolean;
    onChange?: (checked: boolean) => void;
}) {
    return (
        <label className={cn('flex items-center gap-3 text-base text-text', !disabled && 'cursor-pointer')}>
            <input
                type="checkbox"
                className="size-4 accent-primary"
                checked={checked}
                disabled={disabled}
                onChange={(event) => onChange?.(event.target.checked)}
            />
            <span className="flex-1">{label}</span>
            <span className="text-sm text-text-muted tabular-nums">{count}</span>
        </label>
    );
}

function SendModal({
    path,
    count,
    email,
    sms,
    onClose,
}: {
    path: string;
    count: number;
    email: boolean;
    sms: boolean;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const [sending, setSending] = useState(false);
    const channels = [
        t('letters.channels.portal'),
        ...(email ? [t('letters.channels.email')] : []),
        ...(sms ? [t('letters.channels.sms')] : []),
    ];
    const submit = () => {
        setSending(true);
        router.post(
            `${path}/letters`,
            { email, sms },
            { preserveScroll: true, onSuccess: onClose, onFinish: () => setSending(false) },
        );
    };

    return (
        <Modal
            open
            width={440}
            onClose={onClose}
            title={count === 1 ? t('letters.confirmTitleOne') : t('letters.confirmTitle', { count })}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" disabled={sending} onClick={submit}>
                        {t('letters.confirm')}
                    </Button>
                </>
            }
        >
            <p>{t('letters.confirmLead', { channels: channels.join(', ') })}</p>
        </Modal>
    );
}
