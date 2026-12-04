import { Head, Link, useForm } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';

import { Button } from '@/components/Button';
import { useAmount } from '@/components/Fees';
import { Field, TextInput } from '@/components/Field';
import { FileUpload } from '@/components/FileUpload';
import type { Statement } from '@/components/Payments';
import { Select } from '@/components/Select';
import { StudentLayout } from '@/layouts/StudentLayout';
import { useTranslation } from '@/lib/i18n';

interface Props {
    statement: Statement;
    banks: string[];
    minimum: number;
}

export default function BankSlip({ statement, banks, minimum }: Props) {
    const { t } = useTranslation();
    const amount = useAmount();
    const due = statement.rows.filter((row) => row.state === 'overdue' || row.state === 'due');
    const form = useForm<{
        slip: File | null;
        bank: string | null;
        slip_number: string;
        paid_on: string;
        amount: string;
        purpose: string;
    }>({
        slip: null,
        bank: null,
        slip_number: '',
        paid_on: new Date().toISOString().slice(0, 10),
        amount: statement.due_now > 0 ? String(statement.due_now) : '',
        purpose: due
            .map((row) => row.label)
            .join(', ')
            .slice(0, 120),
    });
    const floor = Math.min(minimum, statement.left);

    return (
        <>
            <Head title={t('payments.slipTitle')} />
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.transform((data) => ({ ...data, amount: Number(data.amount.replace(/\D/g, '')) || 0 }));
                    form.post('/student/fees/slips', { forceFormData: true });
                }}
                className="flex flex-col gap-6"
            >
                <header className="flex flex-col gap-1">
                    <Link
                        href="/student/fees"
                        className="flex items-center gap-1 text-sm font-semibold text-cobalt-700 hover:underline"
                    >
                        <ArrowLeft className="size-3.5" aria-hidden />
                        {t('payments.backToFees')}
                    </Link>
                    <h1 className="font-display text-xl font-semibold tracking-tight">{t('payments.slipTitle')}</h1>
                    <p className="max-w-2xl text-base text-text-muted">{t('payments.slipLead')}</p>
                </header>

                <section className="flex max-w-2xl flex-col gap-5 rounded-xl border border-border bg-bg p-5">
                    <FileUpload
                        label={t('payments.slipFile')}
                        value={form.data.slip}
                        onChange={(file) => form.setData('slip', file)}
                        accept="image/jpeg,image/png,image/webp,application/pdf"
                        maxBytes={5_000_000}
                        error={form.errors.slip}
                    />
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label={t('payments.bank')} error={form.errors.bank}>
                            {(field) => (
                                <Select
                                    id={field.id}
                                    value={form.data.bank}
                                    onChange={(bank) => form.setData('bank', bank)}
                                    placeholder={t('payments.chooseBank')}
                                    options={banks.map((bank) => ({ value: bank, label: bank }))}
                                />
                            )}
                        </Field>
                        <Field
                            label={t('payments.slipNumber')}
                            hint={t('payments.slipNumberHint')}
                            error={form.errors.slip_number}
                        >
                            {(field) => (
                                <TextInput
                                    id={field.id}
                                    aria-describedby={field.describedBy}
                                    invalid={field.invalid}
                                    mono
                                    value={form.data.slip_number}
                                    onChange={(event) => form.setData('slip_number', event.target.value)}
                                />
                            )}
                        </Field>
                        <Field label={t('payments.paidOn')} error={form.errors.paid_on}>
                            {(field) => (
                                <TextInput
                                    id={field.id}
                                    invalid={field.invalid}
                                    type="date"
                                    max={new Date().toISOString().slice(0, 10)}
                                    value={form.data.paid_on}
                                    onChange={(event) => form.setData('paid_on', event.target.value)}
                                />
                            )}
                        </Field>
                        <Field
                            label={t('payments.amountLabel')}
                            hint={t('payments.amountHint', { min: amount(floor), max: amount(statement.left) })}
                            error={form.errors.amount}
                        >
                            {(field) => (
                                <TextInput
                                    id={field.id}
                                    aria-describedby={field.describedBy}
                                    invalid={field.invalid}
                                    inputMode="numeric"
                                    value={form.data.amount}
                                    onChange={(event) => form.setData('amount', event.target.value)}
                                />
                            )}
                        </Field>
                    </div>
                    <Field label={t('payments.for')} error={form.errors.purpose}>
                        {(field) => (
                            <TextInput
                                id={field.id}
                                invalid={field.invalid}
                                maxLength={120}
                                value={form.data.purpose}
                                onChange={(event) => form.setData('purpose', event.target.value)}
                            />
                        )}
                    </Field>
                    <div className="flex justify-end">
                        <Button
                            type="submit"
                            variant="primary"
                            size="lg"
                            loading={form.processing}
                            disabled={!form.data.slip || !form.data.bank || !form.data.slip_number.trim()}
                        >
                            {t('payments.sendSlip')}
                        </Button>
                    </div>
                </section>
            </form>
        </>
    );
}

BankSlip.layout = StudentLayout;
