import { usePage } from '@inertiajs/react';
import { ArrowLeftRight, Award, CircleArrowDown, FileText, ReceiptText, Smartphone } from 'lucide-react';

import { ModulePanel } from '@/layouts/ModulePanel';
import type { MoneyPanelProps } from '@/types/inertia';

export function MoneyPanel() {
    const panel = usePage().props.money as MoneyPanelProps | undefined;

    return (
        <ModulePanel
            title="staff.moneyPanel.title"
            find="staff.moneyPanel.find"
            add={
                panel?.canEdit
                    ? { href: '/staff/money/fee-structures?new=1', label: 'money.newFeeStructure' }
                    : undefined
            }
            scope={panel?.scope ?? null}
            semester={panel?.semester}
            settings={{ label: 'staff.moneyPanel.settings' }}
            sections={[
                {
                    label: 'staff.moneyPanel.setup',
                    items: [
                        {
                            label: 'staff.moneyPanel.feeStructures',
                            icon: ReceiptText,
                            href: '/staff/money/fee-structures',
                            count: panel?.counts.feeStructures,
                        },
                        { label: 'staff.moneyPanel.paymentChannels', icon: Smartphone },
                        {
                            label: 'staff.moneyPanel.scholarships',
                            icon: Award,
                            href: '/staff/money/scholarships',
                            count: panel?.counts.scholarships,
                        },
                    ],
                },
                {
                    label: 'staff.moneyPanel.daily',
                    items: [
                        { label: 'staff.moneyPanel.invoices', icon: FileText },
                        {
                            label: 'staff.moneyPanel.payments',
                            icon: CircleArrowDown,
                            href: '/staff/money/payments',
                            count: panel?.counts.slips,
                        },
                        { label: 'staff.moneyPanel.reconciliation', icon: ArrowLeftRight },
                    ],
                },
            ]}
        />
    );
}
