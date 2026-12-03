import { X } from 'lucide-react';
import { type ReactNode, useEffect, useRef } from 'react';

import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

interface Props {
    open: boolean;
    onClose: () => void;
    title: string;
    subtitle?: ReactNode;
    children: ReactNode;
    footer?: ReactNode;
    /** Shown at the left of the footer, such as what still blocks saving. */
    footerNote?: ReactNode;
    width?: number;
}

/**
 * Slides in from the right over the page and never pushes it. On phones it
 * becomes a bottom sheet. Uses <dialog> so focus, Escape and the top layer
 * come from the browser.
 */
export function Drawer({ open, onClose, title, subtitle, children, footer, footerNote, width = 400 }: Props) {
    const dialog = useDialog(open);
    const { t } = useTranslation();

    return (
        <dialog
            ref={dialog}
            data-kind="drawer"
            aria-label={title}
            onClose={onClose}
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
            onClick={(event) => event.target === event.currentTarget && onClose()}
            style={{ '--drawer-width': `${width}px` } as React.CSSProperties}
            className={cn(
                'frost m-0 flex-col border-white/75 p-0 text-text shadow-drawer open:flex',
                'ml-auto h-dvh max-h-none w-[var(--drawer-width)] max-w-full border-l',
                'max-md:mt-auto max-md:h-auto max-md:max-h-[90dvh] max-md:w-full max-md:rounded-t-xl max-md:border-t max-md:border-l-0',
            )}
        >
            <div className="flex items-start justify-between gap-4 px-6 py-5 shadow-[inset_0_-1px_0_#18181B14]">
                <div className="min-w-0">
                    <h2 className="text-lg font-semibold">{title}</h2>
                    {subtitle && <p className="mt-0.5 text-sm text-text-muted">{subtitle}</p>}
                </div>
                <button
                    type="button"
                    onClick={onClose}
                    aria-label={t('common.close')}
                    className="flex size-8 items-center justify-center rounded-[8px] text-sand-600 hover:bg-sand-100"
                >
                    <X className="size-4" />
                </button>
            </div>
            <div className="flex grow flex-col gap-4 overflow-y-auto p-6">{children}</div>
            {footer && (
                <div className="flex items-center justify-end gap-2.5 bg-white/45 px-6 py-4 shadow-[inset_0_1px_0_#18181B14]">
                    {footerNote && <span className="mr-auto text-sm text-text-subtle">{footerNote}</span>}
                    {footer}
                </div>
            )}
        </dialog>
    );
}

interface ModalProps {
    open: boolean;
    onClose: () => void;
    title: string;
    subtitle?: ReactNode;
    children: ReactNode;
    actions: ReactNode;
    /** Shown at the left of the actions. */
    actionsNote?: ReactNode;
    width?: number;
}

/** A short confirmation that names the consequence; the scrim is darker than a drawer's. */
export function Modal({ open, onClose, title, subtitle, children, actions, actionsNote, width = 420 }: ModalProps) {
    const dialog = useDialog(open);

    return (
        <dialog
            ref={dialog}
            data-kind="modal"
            aria-label={title}
            onClose={onClose}
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
            style={{ width }}
            className="frost m-auto max-w-[calc(100vw-32px)] rounded-xl p-6 text-text shadow-modal"
        >
            <h2 className="text-lg font-semibold">{title}</h2>
            {subtitle && <p className="mt-0.5 text-sm text-text-muted">{subtitle}</p>}
            <div className="mt-3 text-base leading-[20px] text-text-muted">{children}</div>
            <div className="mt-5 flex items-center justify-end gap-2.5">
                {actionsNote && <span className="mr-auto text-sm text-text-subtle">{actionsNote}</span>}
                {actions}
            </div>
        </dialog>
    );
}

function useDialog(open: boolean) {
    const ref = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        const dialog = ref.current;
        if (!dialog) return;

        if (open && !dialog.open) dialog.showModal();
        if (!open && dialog.open) dialog.close();
    }, [open]);

    return ref;
}
