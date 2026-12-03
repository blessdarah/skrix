import { Head, router, useForm, usePage } from '@inertiajs/react';
import { Check, ImageUp, MapPin, Pencil, Plus } from 'lucide-react';
import { type ReactNode, useRef, useState } from 'react';

import { Button } from '@/components/Button';
import { Drawer, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, SelectInput, TextInput } from '@/components/Field';
import { PageHeader } from '@/components/PageHeader';
import { Panel } from '@/components/RecordPage';
import { StaffLayout } from '@/layouts/StaffLayout';
import { cn } from '@/lib/cn';
import { type Locale, type TranslationKey, useTranslation } from '@/lib/i18n';

interface Institution {
    name: string;
    short_name: string;
    languages: Locale[];
    default_locale: Locale;
    matricule_format: string;
    modules: string[];
    setup_completed_at: string | null;
}

interface Campus {
    id: number;
    code: string;
    name: string;
    city: string | null;
}

interface Props {
    institution: Institution;
    campuses: Campus[];
    modules: string[];
}

type SettingsForm = ReturnType<typeof useSettings>;

const steps: TranslationKey[] = [
    'setup.steps.details',
    'setup.steps.campuses',
    'setup.steps.languages',
    'setup.steps.modules',
];

function useSettings(institution: Institution) {
    return useForm({
        name: institution.name,
        short_name: institution.short_name,
        languages: institution.languages,
        default_locale: institution.default_locale,
        matricule_format: institution.matricule_format,
        modules: institution.modules,
        complete: false,
    });
}

export default function Institution({ institution, campuses, modules }: Props) {
    const { t } = useTranslation();
    const form = useSettings(institution);
    const wizard = institution.setup_completed_at === null;
    const [step, setStep] = useState(0);
    const last = step === steps.length - 1;

    const save = (complete: boolean, onSuccess?: () => void) => {
        form.transform((data) => ({ ...data, complete }));
        form.put('/staff/setup', { preserveScroll: true, onSuccess });
    };

    const sections: ReactNode[] = [
        <Details key="details" form={form} />,
        <Campuses key="campuses" campuses={campuses} />,
        <Languages key="languages" form={form} />,
        <Modules key="modules" form={form} modules={modules} />,
    ];

    if (!wizard) {
        return (
            <>
                <Head title={t('setup.settingsTitle')} />
                <div className="mx-auto flex max-w-[760px] flex-col gap-6">
                    <PageHeader title={t('setup.settingsTitle')} />
                    {sections}
                    <div className="flex justify-end">
                        <Button variant="primary" loading={form.processing} onClick={() => save(false)}>
                            {t('common.save')}
                        </Button>
                    </div>
                </div>
            </>
        );
    }

    return (
        <>
            <Head title={t('setup.title')} />
            <div className="mx-auto flex max-w-[760px] flex-col gap-6">
                <PageHeader title={t('setup.title')} lead={t('setup.lead')} />
                <ol
                    className="flex flex-wrap gap-2"
                    aria-label={t('setup.step', { current: step + 1, total: steps.length })}
                >
                    {steps.map((label, index) => (
                        <li key={label}>
                            <button
                                type="button"
                                onClick={() => setStep(index)}
                                aria-current={index === step ? 'step' : undefined}
                                className={cn(
                                    'flex h-8 items-center gap-2 rounded-full border px-3 text-sm font-semibold',
                                    index === step
                                        ? 'border-primary bg-primary-tint text-primary'
                                        : 'border-border bg-bg text-text-muted hover:text-text',
                                )}
                            >
                                <span
                                    className={cn(
                                        'flex size-5 items-center justify-center rounded-full text-xs',
                                        index < step ? 'bg-leaf-700 text-white' : 'bg-sand-100',
                                    )}
                                >
                                    {index < step ? <Check className="size-3" aria-hidden /> : index + 1}
                                </span>
                                {t(label)}
                            </button>
                        </li>
                    ))}
                </ol>

                {sections[step]}

                <div className="flex justify-between">
                    <Button disabled={step === 0} onClick={() => setStep(step - 1)}>
                        {t('setup.back')}
                    </Button>
                    <Button
                        variant="primary"
                        loading={form.processing}
                        onClick={() => save(last, last ? undefined : () => setStep(step + 1))}
                    >
                        {last ? t('setup.finish') : t('setup.next')}
                    </Button>
                </div>
            </div>
        </>
    );
}

function Details({ form }: { form: SettingsForm }) {
    const { t } = useTranslation();
    const { institution } = usePage().props;
    const input = useRef<HTMLInputElement>(null);
    const [uploading, setUploading] = useState(false);
    const [logoError, setLogoError] = useState<string>();

    const upload = (file: File | undefined) => {
        if (!file) return;
        router.post(
            '/staff/setup/logo',
            { logo: file },
            {
                preserveScroll: true,
                onStart: () => setUploading(true),
                onFinish: () => setUploading(false),
                onError: (errors) => setLogoError(errors.logo),
                onSuccess: () => setLogoError(undefined),
            },
        );
    };

    return (
        <Panel title={t('setup.steps.details')}>
            <div className="flex flex-col gap-4">
                <Field label={t('setup.name')} error={form.errors.name}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                        />
                    )}
                </Field>
                <Field label={t('setup.shortName')} hint={t('setup.shortNameHint')} error={form.errors.short_name}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            aria-describedby={field.describedBy}
                            invalid={field.invalid}
                            mono
                            className="max-w-48"
                            value={form.data.short_name}
                            onChange={(event) => form.setData('short_name', event.target.value.toUpperCase())}
                        />
                    )}
                </Field>
                <div className="flex flex-col gap-1.5">
                    <span className="text-sm font-semibold text-text">{t('setup.logo')}</span>
                    <div className="flex items-center gap-3">
                        <span className="flex size-16 items-center justify-center overflow-hidden rounded-md border border-border bg-surface">
                            {institution.logoUrl ? (
                                <img src={institution.logoUrl} alt="" className="size-full object-contain" />
                            ) : (
                                <ImageUp className="size-5 text-text-subtle" aria-hidden />
                            )}
                        </span>
                        <Button size="sm" loading={uploading} onClick={() => input.current?.click()}>
                            {t('setup.uploadLogo')}
                        </Button>
                        <input
                            ref={input}
                            type="file"
                            accept="image/png,image/jpeg,image/webp"
                            className="sr-only"
                            aria-label={t('setup.uploadLogo')}
                            onChange={(event) => {
                                upload(event.target.files?.[0]);
                                event.target.value = '';
                            }}
                        />
                    </div>
                    {logoError && <p className="text-xs text-danger">{logoError}</p>}
                </div>
            </div>
        </Panel>
    );
}

function Campuses({ campuses }: { campuses: Campus[] }) {
    const { t } = useTranslation();
    const [editing, setEditing] = useState<Campus | 'new' | null>(null);

    return (
        <Panel
            title={t('setup.campuses')}
            actions={
                <Button size="sm" icon={<Plus className="size-3.5" />} onClick={() => setEditing('new')}>
                    {t('setup.addCampus')}
                </Button>
            }
        >
            {campuses.length === 0 ? (
                <EmptyState icon={<MapPin className="size-6" />} title={t('setup.noCampuses')} />
            ) : (
                <ul className="divide-y divide-border">
                    {campuses.map((campus) => (
                        <li key={campus.id} className="flex items-center gap-3 py-3">
                            <span className="w-12 font-mono text-sm font-semibold text-text-muted">{campus.code}</span>
                            <span className="grow text-base text-text">
                                {campus.name}
                                {campus.city && <span className="text-text-muted"> · {campus.city}</span>}
                            </span>
                            <Button
                                size="sm"
                                variant="ghost"
                                icon={<Pencil className="size-3.5" />}
                                onClick={() => setEditing(campus)}
                            >
                                {t('setup.editCampus')}
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            <Presence when={editing}>
                {(campus) => (
                    <CampusDrawer campus={campus === 'new' ? null : campus} onClose={() => setEditing(null)} />
                )}
            </Presence>
        </Panel>
    );
}

function CampusDrawer({ campus, onClose }: { campus: Campus | null; onClose: () => void }) {
    const { t } = useTranslation();
    const form = useForm({ code: campus?.code ?? '', name: campus?.name ?? '', city: campus?.city ?? '' });
    const submit = () => {
        const options = { preserveScroll: true, onSuccess: onClose };
        if (campus) form.put(`/staff/setup/campuses/${campus.id}`, options);
        else form.post('/staff/setup/campuses', options);
    };

    return (
        <Drawer
            open
            onClose={onClose}
            title={campus ? t('setup.editCampus') : t('setup.addCampus')}
            footer={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" loading={form.processing} onClick={submit}>
                        {t('common.save')}
                    </Button>
                </>
            }
        >
            <Field label={t('setup.code')} error={form.errors.code}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        mono
                        value={form.data.code}
                        onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                    />
                )}
            </Field>
            <Field label={t('setup.campusName')} error={form.errors.name}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                    />
                )}
            </Field>
            <Field label={t('setup.city')} error={form.errors.city}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.city}
                        onChange={(event) => form.setData('city', event.target.value)}
                    />
                )}
            </Field>
        </Drawer>
    );
}

function Languages({ form }: { form: SettingsForm }) {
    const { t } = useTranslation();
    const all: Locale[] = ['en', 'fr'];
    const toggle = (language: Locale) => {
        const languages = form.data.languages.includes(language)
            ? form.data.languages.filter((l) => l !== language)
            : all.filter((l) => l === language || form.data.languages.includes(l));
        form.setData((data) => ({
            ...data,
            languages,
            default_locale: languages.includes(data.default_locale) ? data.default_locale : (languages[0] ?? 'en'),
        }));
    };
    const languageName = (language: Locale) => t(language === 'en' ? 'common.english' : 'common.french');

    return (
        <Panel title={t('setup.steps.languages')}>
            <div className="flex flex-col gap-5">
                <fieldset className="flex flex-col gap-2">
                    <legend className="mb-1.5 text-sm font-semibold text-text">{t('setup.languages')}</legend>
                    <div className="flex gap-4">
                        {all.map((language) => (
                            <label key={language} className="flex items-center gap-2 text-base">
                                <input
                                    type="checkbox"
                                    className="size-4 accent-primary"
                                    checked={form.data.languages.includes(language)}
                                    onChange={() => toggle(language)}
                                />
                                {languageName(language)}
                            </label>
                        ))}
                    </div>
                    {form.errors.languages && <p className="text-xs text-danger">{form.errors.languages}</p>}
                </fieldset>
                <Field label={t('setup.defaultLocale')} error={form.errors.default_locale}>
                    {(field) => (
                        <SelectInput
                            id={field.id}
                            invalid={field.invalid}
                            className="max-w-60"
                            value={form.data.default_locale}
                            onChange={(event) => form.setData('default_locale', event.target.value as Locale)}
                        >
                            {form.data.languages.map((language) => (
                                <option key={language} value={language}>
                                    {languageName(language)}
                                </option>
                            ))}
                        </SelectInput>
                    )}
                </Field>
                <Field
                    label={t('setup.matricule')}
                    hint={t('setup.matriculeHint')}
                    error={form.errors.matricule_format}
                >
                    {(field) => (
                        <TextInput
                            id={field.id}
                            aria-describedby={field.describedBy}
                            invalid={field.invalid}
                            mono
                            value={form.data.matricule_format}
                            onChange={(event) => form.setData('matricule_format', event.target.value)}
                        />
                    )}
                </Field>
                <p className="text-sm text-text-muted">
                    {t('setup.preview')}:{' '}
                    <span className="font-mono font-semibold text-text">
                        {previewMatricule(form.data.matricule_format, form.data.short_name)}
                    </span>
                </p>
            </div>
        </Panel>
    );
}

/** Mirrors support/matricule.Format with sample values, so the person sees what they're choosing. */
export function previewMatricule(pattern: string, prefix: string) {
    const year = new Date().getFullYear();

    return pattern.replace(/\{(\w+)(?::(\d+))?\}/g, (token, name: string, width?: string) => {
        switch (name) {
            case 'prefix':
                return prefix || 'DU';
            case 'campus':
                return 'A';
            case 'faculty':
                return 'SCI';
            case 'yy':
                return String(year).slice(-2);
            case 'yyyy':
                return String(year);
            case 'seq':
                return '1'.padStart(Number(width ?? 4), '0');
            default:
                return token;
        }
    });
}

function Modules({ form, modules }: { form: SettingsForm; modules: string[] }) {
    const { t } = useTranslation();
    const toggle = (module: string) =>
        form.setData(
            'modules',
            form.data.modules.includes(module)
                ? form.data.modules.filter((m) => m !== module)
                : [...form.data.modules, module],
        );

    return (
        <Panel title={t('setup.modules')}>
            <p className="mb-4 text-sm text-text-muted">{t('setup.modulesHint')}</p>
            <div className="grid gap-2 sm:grid-cols-2">
                {modules.map((module) => (
                    <label
                        key={module}
                        className="flex items-center gap-3 rounded-md border border-border px-3 py-2.5 text-base hover:bg-sand-50"
                    >
                        <input
                            type="checkbox"
                            className="size-4 accent-primary"
                            checked={form.data.modules.includes(module)}
                            onChange={() => toggle(module)}
                        />
                        {t(`setup.module.${module}` as TranslationKey)}
                    </label>
                ))}
            </div>
        </Panel>
    );
}

Institution.layout = StaffLayout;
