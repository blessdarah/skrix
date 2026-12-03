import { useForm } from '@inertiajs/react';

export interface Band {
    letter: string;
    min_mark: number;
    max_mark: number;
    points: string;
    passing: boolean;
}

export interface Rules {
    ca_weight: number;
    exam_weight: number;
    pass_mark: number;
    compensation_enabled: boolean;
    compensation_min_mark: number;
    compensation_min_gpa: string;
    probation_cgpa: string;
    resit_cap_letter: string;
    attendance_threshold: number;
    min_credits: number;
    max_credits: number;
}

export interface RulesProps {
    rules: Rules;
    bands: Band[];
    canEdit: boolean;
}

/** Every save sends the whole rule set, as PUT /rules expects. */
export function useRulesForm(rules: Rules, bands: Band[]) {
    return useForm({
        ...rules,
        bands: bands.map(({ letter, min_mark, max_mark, points, passing }) => ({
            letter,
            min_mark,
            max_mark,
            points,
            passing,
        })),
    });
}

/** Passing grades read green or neutral, compensable ones amber and failing ones red. */
export function bandTone(band: Band, rules: Rules) {
    if (band.passing) return Number(band.points) >= 3 ? 'bg-leaf-50 text-leaf-700' : 'bg-sand-100 text-text';
    if (rules.compensation_enabled && band.min_mark >= rules.compensation_min_mark) return 'bg-amber-50 text-amber-700';

    return 'bg-red-50 text-red-700';
}

export function bandFor(bands: Band[], mark: number) {
    return bands.find((band) => mark >= band.min_mark && mark <= band.max_mark);
}

/** The same checks the server runs: every mark 0–100 gets exactly one letter. */
export function coverage(bands: Band[]) {
    const counts = Array.from({ length: 101 }, () => 0);
    for (const band of bands) {
        for (let mark = Math.max(0, band.min_mark); mark <= Math.min(100, band.max_mark); mark++) counts[mark]++;
    }

    return {
        gaps: counts.map((n, mark) => (n === 0 ? mark : -1)).filter((mark) => mark >= 0),
        overlaps: counts.map((n, mark) => (n > 1 ? mark : -1)).filter((mark) => mark >= 0),
        inverted: bands.some((band) => band.min_mark > band.max_mark),
    };
}
