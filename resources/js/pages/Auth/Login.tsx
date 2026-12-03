import { Form, Head } from '@inertiajs/react';
import { GraduationCap } from 'lucide-react';

import { Button } from '@/components/Button';
import { Field, TextInput } from '@/components/Field';
import { LanguageToggle } from '@/components/LanguageToggle';
import { useTranslation } from '@/lib/i18n';

export default function Login() {
    const { t } = useTranslation();

    return (
        <div className="flex min-h-dvh flex-col bg-surface">
            <Head title={t('auth.title')} />
            <header className="flex justify-end p-4">
                <LanguageToggle long />
            </header>
            <main className="flex grow items-start justify-center px-4 pt-[8vh]">
                <div className="w-full max-w-[400px] rounded-xl border border-border bg-bg p-8 shadow-raised">
                    <span className="flex size-10 items-center justify-center rounded-md bg-primary text-white">
                        <GraduationCap className="size-5" aria-hidden />
                    </span>
                    <h1 className="mt-5 font-display text-xl font-semibold tracking-tight text-text">
                        {t('auth.title')}
                    </h1>
                    <p className="mt-1.5 text-base text-text-muted">{t('auth.lead')}</p>

                    <Form
                        action="/login"
                        method="post"
                        resetOnError={['password']}
                        className="mt-6 flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field label={t('auth.login')} hint={t('auth.loginHint')} error={errors.login}>
                                    {(field) => (
                                        <TextInput
                                            id={field.id}
                                            name="login"
                                            autoComplete="username"
                                            autoFocus
                                            required
                                            aria-describedby={field.describedBy}
                                            invalid={field.invalid}
                                        />
                                    )}
                                </Field>
                                <Field label={t('auth.password')} error={errors.password}>
                                    {(field) => (
                                        <TextInput
                                            id={field.id}
                                            name="password"
                                            type="password"
                                            autoComplete="current-password"
                                            required
                                            aria-describedby={field.describedBy}
                                            invalid={field.invalid}
                                        />
                                    )}
                                </Field>
                                <label className="flex items-center gap-2 text-sm text-text">
                                    <input
                                        type="checkbox"
                                        name="remember"
                                        value="true"
                                        className="size-4 accent-primary"
                                    />
                                    {t('auth.remember')}
                                </label>
                                <Button
                                    type="submit"
                                    variant="primary"
                                    size="lg"
                                    loading={processing}
                                    className="mt-2 w-full"
                                >
                                    {t('auth.submit')}
                                </Button>
                            </>
                        )}
                    </Form>
                </div>
            </main>
        </div>
    );
}
