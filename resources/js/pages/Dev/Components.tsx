import { Head } from '@inertiajs/react';
import { Plus, Upload } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { ApprovalTimeline } from '@/components/ApprovalTimeline';
import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { Drawer, Modal } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, TextInput } from '@/components/Field';
import { FileUpload } from '@/components/FileUpload';
import { ImportDialog } from '@/components/ImportDialog';
import { LanguageToggle } from '@/components/LanguageToggle';
import { Breadcrumb } from '@/components/PageHeader';
import { Money, RecordsTable } from '@/components/RecordsTable';
import { SegmentedTabs } from '@/components/SegmentedTabs';
import { MultiSelect, Select } from '@/components/Select';
import { StatusBadge, ToneBadge } from '@/components/StatusBadge';

interface Student {
    matricule: string;
    name: string;
    programme: string;
    balance: number;
    status: 'approved' | 'blocked' | 'submitted';
}

const students: Student[] = [
    { matricule: 'UB26A0142', name: 'Ngozi Tabe', programme: 'BSc Computer Science', balance: 0, status: 'approved' },
    { matricule: 'UB26A0157', name: 'Jean-Paul Mbarga', programme: 'BSc Nursing', balance: 185000, status: 'blocked' },
    { matricule: 'UB26A0163', name: 'Aïcha Bello', programme: 'BA English', balance: 50000, status: 'submitted' },
];

/** A living reference of the shared components, only routed in debug. */
const levelOptions = [100, 200, 300, 400, 500].map((level) => ({
    value: level,
    label: level === 500 ? 'Masters' : `Level ${level}`,
    hint: (4000 - level * 5).toLocaleString(),
}));

export default function Components() {
    const [tab, setTab] = useState('all');
    const [search, setSearch] = useState('');
    const [drawer, setDrawer] = useState(false);
    const [modal, setModal] = useState(false);
    const [importing, setImporting] = useState(false);
    const [file, setFile] = useState<File | null>(null);
    const [faculty, setFaculty] = useState(1);
    const [levels, setLevels] = useState([200, 300, 400]);
    const [levelFilter, setLevelFilter] = useState([200]);
    const rows = students.filter((s) => s.name.toLowerCase().includes(search.toLowerCase()));

    return (
        <div className="mx-auto flex max-w-page flex-col gap-10 px-6 py-10">
            <Head title="Components" />
            <div className="flex items-center justify-between">
                <h1 className="font-display text-xl font-semibold tracking-tight">Components</h1>
                <LanguageToggle />
            </div>

            <Section title="Buttons">
                <Button variant="primary" icon={<Plus className="size-4" />}>
                    Add student
                </Button>
                <Button>Secondary</Button>
                <Button variant="ghost">Ghost</Button>
                <Button variant="danger">Delete</Button>
                <Button variant="primary" loading>
                    Saving
                </Button>
                <Button size="sm">Small</Button>
            </Section>

            <Section title="Badges and avatars">
                {(['draft', 'submitted', 'returned', 'approved', 'published', 'blocked'] as const).map((status) => (
                    <StatusBadge key={status} status={status} />
                ))}
                <ToneBadge tone="warning">Due in 3 days</ToneBadge>
                <Avatar name="Ngozi Tabe" />
                <Avatar name="Jean-Paul Mbarga" />
            </Section>

            <Section title="Navigation">
                <SegmentedTabs
                    active={tab}
                    onChange={setTab}
                    segments={[
                        { key: 'all', label: 'All', count: 412 },
                        { key: 'owing', label: 'Owing', count: 37, tone: 'danger' },
                        { key: 'cleared', label: 'Cleared' },
                    ]}
                />
                <Breadcrumb
                    crumbs={[
                        { label: 'Academics', href: '#' },
                        { label: 'Faculties', href: '#' },
                        { label: 'Science', href: '#' },
                        { label: 'Computer Science', href: '#' },
                        { label: 'CSC 201' },
                    ]}
                />
            </Section>

            <Section title="Inputs">
                <div className="grid w-full max-w-form gap-4">
                    <Field label="Full name" hint="As on the birth certificate">
                        {(props) => (
                            <TextInput id={props.id} aria-describedby={props.describedBy} invalid={props.invalid} />
                        )}
                    </Field>
                    <Field label="Matricule" error="This matricule is already taken">
                        {(props) => (
                            <TextInput
                                id={props.id}
                                aria-describedby={props.describedBy}
                                invalid={props.invalid}
                                mono
                                defaultValue="UB26A0142"
                            />
                        )}
                    </Field>
                    <FileUpload label="Passport photo" value={file} onChange={setFile} />
                </div>
            </Section>

            <Section title="Dropdowns">
                <div className="grid w-full max-w-form grid-cols-2 gap-4">
                    <Field label="Faculty">
                        {(props) => (
                            <Select
                                id={props.id}
                                placeholder="Choose a faculty"
                                heading="Faculties"
                                searchPlaceholder="Search faculties"
                                searchable
                                value={faculty}
                                onChange={setFaculty}
                                options={[
                                    {
                                        value: 1,
                                        label: 'Faculty of Science',
                                        hint: '9 depts',
                                        swatch: 'var(--color-cat-blue-text)',
                                    },
                                    {
                                        value: 2,
                                        label: 'Faculty of Arts',
                                        hint: '7 depts',
                                        swatch: 'var(--color-cat-rose-text)',
                                    },
                                    {
                                        value: 3,
                                        label: 'College of Technology',
                                        hint: '6 depts',
                                        swatch: 'var(--color-cat-teal-text)',
                                    },
                                    {
                                        value: 4,
                                        label: 'Faculty of Law',
                                        description: 'Not set up yet',
                                        swatch: '',
                                        disabled: true,
                                    },
                                ]}
                            />
                        )}
                    </Field>
                    <Field label="Levels">
                        {(props) => (
                            <MultiSelect
                                id={props.id}
                                placeholder="Any level"
                                heading="Levels"
                                value={levels}
                                onChange={setLevels}
                                options={[100, 200, 300, 400].map((level) => ({
                                    value: level,
                                    label: `Level ${level}`,
                                    hint: (4000 - level * 3).toLocaleString(),
                                }))}
                            />
                        )}
                    </Field>
                    <Field label="Department" error="Pick a department to continue">
                        {(props) => (
                            <Select
                                id={props.id}
                                invalid={props.invalid}
                                aria-describedby={props.describedBy}
                                placeholder="Choose a department"
                                value={0}
                                onChange={() => undefined}
                                options={[]}
                            />
                        )}
                    </Field>
                    <Field label="Programme">
                        {(props) => (
                            <Select
                                id={props.id}
                                disabled
                                placeholder="Pick a department first"
                                value={0}
                                onChange={() => undefined}
                                options={[]}
                            />
                        )}
                    </Field>
                </div>
            </Section>

            <Section title="Records table">
                <div className="w-full">
                    <RecordsTable
                        rows={rows}
                        rowKey={(row) => row.matricule}
                        tabs={{
                            segments: [
                                { key: 'all', label: 'All', count: 412 },
                                { key: 'owing', label: 'Owing', count: 37, tone: 'danger' },
                            ],
                            active: tab,
                            onChange: setTab,
                        }}
                        search={{ value: search, onChange: setSearch }}
                        filters={
                            levelFilter.length > 0
                                ? [
                                      {
                                          key: 'level',
                                          label: 'Level',
                                          value: levelOptions
                                              .filter((o) => levelFilter.includes(o.value))
                                              .map((o) => o.label)
                                              .join(', '),
                                      },
                                  ]
                                : []
                        }
                        onRemoveFilter={() => setLevelFilter([])}
                        onClearFilters={() => {
                            setSearch('');
                            setLevelFilter([]);
                        }}
                        addFilter={
                            <MultiSelect
                                aria-label="Level"
                                heading="Levels"
                                value={levelFilter}
                                onChange={setLevelFilter}
                                options={levelOptions}
                                triggerClassName="flex h-7 items-center rounded-md border border-dashed border-sand-400 px-2.5 text-sm text-text hover:bg-white"
                            >
                                <Plus className="mr-1 size-3" aria-hidden />
                                Filter
                            </MultiSelect>
                        }
                        onExport={() => undefined}
                        bulkActions={() => (
                            <Button size="sm" variant="ghost" className="text-white hover:bg-white/10">
                                Send reminder
                            </Button>
                        )}
                        pagination={{ from: 1, to: 25, total: 412, perPage: 25 }}
                        columns={[
                            {
                                key: 'matricule',
                                header: 'Matricule',
                                cell: (row) => <span className="font-mono text-sm">{row.matricule}</span>,
                            },
                            {
                                key: 'name',
                                header: 'Name',
                                cell: (row) => (
                                    <span className="flex items-center gap-2.5">
                                        <Avatar name={row.name} size={28} />
                                        {row.name}
                                    </span>
                                ),
                            },
                            { key: 'programme', header: 'Programme', cell: (row) => row.programme },
                            { key: 'status', header: 'Status', cell: (row) => <StatusBadge status={row.status} /> },
                            {
                                key: 'balance',
                                header: 'Balance',
                                align: 'end',
                                cell: (row) => <Money amount={row.balance} />,
                            },
                        ]}
                    />
                </div>
            </Section>

            <Section title="Approval timeline and empty state">
                <div className="w-[320px]">
                    <ApprovalTimeline
                        title="Approvals"
                        steps={[
                            { title: 'Submitted by lecturer', meta: 'Dr. Fon · 2 Dec', state: 'done' },
                            { title: 'Head of department', meta: 'Waiting since 3 Dec', state: 'current' },
                            { title: 'Dean', state: 'upcoming' },
                            { title: 'Published to students', state: 'upcoming' },
                        ]}
                    />
                </div>
                <EmptyState title="No courses yet" action={<Button variant="primary">Add a course</Button>}>
                    Courses you add to this programme will show here.
                </EmptyState>
            </Section>

            <Section title="Overlays">
                <Button onClick={() => setDrawer(true)}>Open drawer</Button>
                <Button onClick={() => setModal(true)}>Open modal</Button>
                <Button icon={<Upload className="size-4" />} onClick={() => setImporting(true)}>
                    Import
                </Button>
            </Section>

            <Drawer
                open={drawer}
                onClose={() => setDrawer(false)}
                title="Edit student"
                footer={
                    <>
                        <Button onClick={() => setDrawer(false)}>Cancel</Button>
                        <Button variant="primary">Save</Button>
                    </>
                }
            >
                <Field label="Full name">{(props) => <TextInput id={props.id} defaultValue="Ngozi Tabe" />}</Field>
            </Drawer>
            <Modal
                open={modal}
                onClose={() => setModal(false)}
                title="Withdraw this student?"
                actions={
                    <>
                        <Button onClick={() => setModal(false)}>Cancel</Button>
                        <Button variant="danger">Withdraw</Button>
                    </>
                }
            >
                They lose access to courses today. Fees already paid stay on their account.
            </Modal>
            <ImportDialog
                open={importing}
                onClose={() => setImporting(false)}
                check={async () => ({
                    ready: 118,
                    errors: [
                        { row: 14, problem: 'Matricule UB26A0142 already exists' },
                        { row: 52, problem: 'Date of birth is missing' },
                    ],
                })}
                commit={async () => undefined}
            />
        </div>
    );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="flex flex-col gap-4">
            <h2 className="text-xs font-semibold tracking-caps text-text-muted uppercase">{title}</h2>
            <div className="flex flex-wrap items-center gap-3">{children}</div>
        </section>
    );
}
