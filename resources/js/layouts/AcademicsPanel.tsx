import { usePage } from '@inertiajs/react';
import { BookMarked, CalendarDays, ClipboardCheck, Clock, Network, Shapes, Users } from 'lucide-react';

import { ModulePanel } from '@/layouts/ModulePanel';
import type { AcademicsPanelProps } from '@/types/inertia';

export function AcademicsPanel() {
    const panel = usePage().props.academics as AcademicsPanelProps | undefined;

    return (
        <ModulePanel
            title="staff.academicsPanel.title"
            find="staff.academicsPanel.find"
            add={{ href: '/staff/academics/courses?new=1', label: 'academics.addCourse' }}
            scope={panel?.scope ?? null}
            semester={panel?.semester}
            settings={{ label: 'staff.academicsPanel.settings', href: '/staff/academics/rules' }}
            sections={[
                {
                    label: 'staff.academicsPanel.structure',
                    items: [
                        {
                            label: 'staff.academicsPanel.facultiesDepts',
                            icon: Network,
                            href: '/staff/academics/structure',
                            count: panel?.counts.departments,
                        },
                        {
                            label: 'staff.academicsPanel.programmes',
                            icon: Shapes,
                            href: '/staff/academics/programmes',
                            match: ['/staff/academics/curricula'],
                            count: panel?.counts.programmes,
                        },
                        {
                            label: 'staff.academicsPanel.courses',
                            icon: BookMarked,
                            href: '/staff/academics/courses',
                            match: ['/staff/academics/course-imports'],
                            count: panel?.counts.courses,
                        },
                    ],
                },
                {
                    label: 'staff.academicsPanel.teaching',
                    items: [
                        { label: 'staff.academicsPanel.offerings', icon: Users },
                        { label: 'staff.academicsPanel.timetable', icon: Clock },
                        { label: 'staff.academicsPanel.results', icon: ClipboardCheck },
                    ],
                },
                {
                    label: 'staff.academicsPanel.calendarGroup',
                    dot: panel?.openWindows,
                    items: [
                        {
                            label: 'staff.academicsPanel.calendar',
                            icon: CalendarDays,
                            href: '/staff/academics/calendar',
                            count: panel?.openWindows || undefined,
                        },
                    ],
                },
            ]}
        />
    );
}
