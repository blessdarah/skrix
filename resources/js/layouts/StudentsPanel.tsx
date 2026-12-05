import { usePage } from '@inertiajs/react';
import { ArrowLeftRight, FileText, FileUser, Handshake, IdCard, Inbox, Lock, MessageSquare, Users } from 'lucide-react';

import { ModulePanel } from '@/layouts/ModulePanel';
import type { StudentsPanelProps } from '@/types/inertia';

export function StudentsPanel() {
    const panel = usePage().props.students as StudentsPanelProps | undefined;

    return (
        <ModulePanel
            title="staff.studentsPanel.title"
            find="staff.studentsPanel.find"
            add={panel?.canManage ? { href: '/staff/students/admissions?new=1', label: 'intakes.open' } : undefined}
            scope={panel?.scope ?? null}
            semester={panel?.semester}
            settings={{ label: 'staff.studentsPanel.settings' }}
            sections={[
                {
                    label: 'staff.studentsPanel.intake',
                    items: [
                        {
                            label: 'staff.studentsPanel.admissions',
                            icon: FileUser,
                            href: '/staff/students/admissions',
                            match: ['/staff/students/intakes'],
                            count: panel?.counts.intakes,
                        },
                        {
                            label: 'staff.studentsPanel.applications',
                            icon: FileText,
                            href: '/staff/students/applications',
                        },
                        {
                            label: 'staff.studentsPanel.reviewQueue',
                            icon: Inbox,
                            href: '/staff/students/reviews',
                            count: panel?.counts.reviews,
                        },
                        {
                            label: 'staff.studentsPanel.requests',
                            icon: MessageSquare,
                            href: '/staff/students/requests',
                            count: panel?.counts.requests,
                        },
                        {
                            label: 'staff.studentsPanel.offers',
                            icon: Handshake,
                            href: '/staff/students/offers',
                            count: panel?.counts.offers,
                        },
                        { label: 'staff.studentsPanel.matriculation', icon: IdCard },
                    ],
                },
                {
                    label: 'staff.studentsPanel.records',
                    items: [
                        { label: 'staff.studentsPanel.allStudents', icon: Users },
                        { label: 'staff.studentsPanel.statusChanges', icon: ArrowLeftRight },
                        { label: 'staff.studentsPanel.holds', icon: Lock },
                    ],
                },
            ]}
        />
    );
}
