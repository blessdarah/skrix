import { StatusBadge, ToneBadge } from '@/components/StatusBadge';
import { useTranslation } from '@/lib/i18n';

export type FeeStatus = 'draft' | 'submitted' | 'returned' | 'approved';
export type Category = 'national' | 'cemac' | 'international';

export const categories: Category[] = ['national', 'cemac', 'international'];

export interface Totals {
    national: number;
    cemac: number;
    international: number;
}

export interface AcademicYear {
    id: number;
    name: string;
    starts_on: string;
    ends_on: string;
}

export interface FeeStructureSummary {
    id: number;
    academic_year_id: number;
    faculty_id: number | null;
    code: string;
    name: string;
    status: FeeStatus;
    invoices_on: string | null;
    faculty?: { id: number; name: string };
}

/** Whole francs, grouped the way the locale writes them. */
export function useAmount() {
    const { locale } = useTranslation();
    const format = new Intl.NumberFormat(locale === 'fr' ? 'fr-FR' : 'en-GB', { maximumFractionDigits: 0 });

    return (amount: number) => format.format(amount);
}

export function useDay() {
    const { locale } = useTranslation();

    return (day: string, withYear = true) =>
        new Date(`${day.slice(0, 10)}T00:00:00`).toLocaleDateString(locale === 'fr' ? 'fr-FR' : 'en-GB', {
            day: 'numeric',
            month: 'short',
            ...(withYear ? { year: 'numeric' } : {}),
        });
}

/** In force once approved and the invoices have gone out. */
export function FeeStatusBadge({ structure }: { structure: Pick<FeeStructureSummary, 'status' | 'invoices_on'> }) {
    const { t } = useTranslation();

    if (structure.status === 'submitted') {
        return <ToneBadge tone="warning">{t('money.pendingVC')}</ToneBadge>;
    }
    if (structure.status === 'approved' && structure.invoices_on && new Date(structure.invoices_on) <= new Date()) {
        return <ToneBadge tone="success">{t('money.inForce')}</ToneBadge>;
    }

    return <StatusBadge status={structure.status} />;
}
