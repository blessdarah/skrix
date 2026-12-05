import type { Locale } from '@/lib/i18n';

export interface RoleSummary {
    id: number;
    key: string;
    name: string;
    scope_type: string;
    scope_id: number | null;
    acting_for_id: number | null;
}

export interface AuthProps {
    user: { id: number; name: string; email: string; phone: string | null } | null;
    roles: RoleSummary[];
    activeRoleId: number | null;
}

export interface InstitutionProps {
    name: string;
    shortName: string;
    logoUrl: string | null;
    modules: string[];
    setupComplete: boolean;
    canSetUp: boolean;
}

export interface AcademicsPanelProps {
    counts: { departments: number; programmes: number; courses: number };
    scope: string | null;
    semester: { name: string; week: number; weeks: number } | null;
    openWindows: number;
}

export interface MoneyPanelProps {
    counts: { feeStructures: number; scholarships: number; slips: number };
    scope: string | null;
    semester: { name: string; week: number; weeks: number } | null;
    canEdit: boolean;
}

export interface StudentsPanelProps {
    counts: { intakes: number; reviews: number; offers: number; requests: number };
    scope: string | null;
    semester: { name: string; week: number; weeks: number } | null;
    canManage: boolean;
}

export interface SharedProps {
    name: string;
    status: string | null;
    locale: Locale;
    locales: Locale[];
    auth: AuthProps;
    institution: InstitutionProps;
    academics?: AcademicsPanelProps;
    money?: MoneyPanelProps;
    students?: StudentsPanelProps;
    [key: string]: unknown;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: SharedProps;
    }
}
