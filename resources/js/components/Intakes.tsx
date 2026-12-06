import { StatusBadge } from '@/components/StatusBadge';
import { useDay } from '@/components/Fees';
import { useTranslation } from '@/lib/i18n';

export type IntakeStatus = 'draft' | 'open' | 'closed' | 'archived';
export type Route = 'on_file' | 'concours' | 'on_file_interview';

export type IntakeDocument = {
    key: string;
    label: string;
    label_fr: string;
    required: boolean;
};

export interface CatalogueProgramme {
    id: number;
    code: string;
    name: string;
    entry_requirements: string | null;
    approved_cap: number | null;
    department?: { id: number; name: string; faculty_id: number; faculty?: { id: number; name: string; code: string } };
}

export interface IntakeProgramme {
    id: number;
    programme_id: number;
    places: number;
    route: Route;
    exam_on: string | null;
    programme?: CatalogueProgramme;
}

export interface Intake {
    id: number;
    code: string;
    name: string;
    name_fr: string | null;
    status: IntakeStatus;
    opens_on: string | null;
    closes_on: string | null;
    list_due_on: string | null;
    letters_by: string | null;
    accept_by: string | null;
    max_choices: number;
    form_fee: number;
    acceptance_fee: number;
    documents: IntakeDocument[];
    opened_at: string | null;
    academic_year?: { id: number; name: string };
    programmes?: IntakeProgramme[];
    opened_by?: { id: number; name: string };
}

export const intakesPath = '/staff/students/admissions';

/** Draft, scheduled to open, open with its closing day, or closed. */
export function IntakeStatusBadge({ intake, today }: { intake: Intake; today: string }) {
    const { t } = useTranslation();
    const day = useDay();

    if (intake.status === 'draft') return <StatusBadge status="draft" label={t('intakes.state.draft')} />;
    if (intake.status === 'open' && intake.opens_on && intake.opens_on.slice(0, 10) > today.slice(0, 10)) {
        return <StatusBadge status="submitted" label={t('intakes.state.scheduled', { date: day(intake.opens_on) })} />;
    }
    if (intake.status === 'open') {
        return (
            <StatusBadge
                status="approved"
                label={t('intakes.state.open', { date: intake.closes_on ? day(intake.closes_on) : '—' })}
            />
        );
    }

    return <StatusBadge status="blocked" label={t(`intakes.state.${intake.status}`)} />;
}

export function intakeTitle(intake: Intake, locale: string) {
    const name = locale === 'fr' && intake.name_fr ? intake.name_fr : intake.name;

    return intake.academic_year ? `${intake.academic_year.name} · ${name}` : name;
}
