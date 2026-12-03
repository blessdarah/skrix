import { router, usePage } from '@inertiajs/react';
import { Check, LogOut, UserRound } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Avatar } from '@/components/Avatar';
import { LanguageToggle } from '@/components/LanguageToggle';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';
import { roleLabel } from '@/lib/roles';

/** The one place to see who you are acting as, switch role, and sign out. */
export function ProfileMenu({
    placement = 'bottom-end',
    dark = false,
    language = false,
}: {
    placement?: 'bottom-end' | 'right-end';
    dark?: boolean;
    /** Staff pages have no language switch of their own, so it lives here. */
    language?: boolean;
}) {
    const { t } = useTranslation();
    const { auth } = usePage().props;
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!open) return;
        const close = (event: MouseEvent | KeyboardEvent) => {
            if (
                event instanceof KeyboardEvent ? event.key === 'Escape' : !root.current?.contains(event.target as Node)
            ) {
                setOpen(false);
            }
        };
        document.addEventListener('mousedown', close);
        document.addEventListener('keydown', close);

        return () => {
            document.removeEventListener('mousedown', close);
            document.removeEventListener('keydown', close);
        };
    }, [open]);

    if (!auth.user) {
        return (
            <span
                className={cn(
                    'flex size-9 items-center justify-center rounded-full',
                    dark ? 'bg-sand-800 text-sand-300' : 'bg-sand-100 text-sand-600',
                )}
            >
                <UserRound className="size-4" aria-hidden />
            </span>
        );
    }

    const switchTo = (id: number) => {
        setOpen(false);
        if (id !== auth.activeRoleId) {
            router.put('/active-role', { assignment_id: id }, { preserveScroll: true });
        }
    };

    return (
        <div ref={root} className="relative">
            <button
                type="button"
                aria-haspopup="menu"
                aria-expanded={open}
                aria-label={auth.user.name}
                onClick={() => setOpen(!open)}
                className="rounded-full"
            >
                <Avatar name={auth.user.name} />
            </button>
            {open && (
                <div
                    role="menu"
                    className={cn(
                        'frost-popover z-30 w-72 rounded-lg p-1.5 text-text shadow-popover',
                        // The staff rail scrolls, which would clip an absolutely placed menu.
                        placement === 'bottom-end' ? 'absolute top-11 right-0' : 'fixed bottom-4 left-[92px]',
                    )}
                >
                    <div className="px-3 pt-2 pb-3">
                        <p className="text-base font-semibold">{auth.user.name}</p>
                        <p className="truncate text-sm text-text-muted">{auth.user.email}</p>
                    </div>
                    <div className="border-t border-border py-1.5">
                        <p className="px-3 py-1 text-xs font-semibold tracking-caps text-text-subtle uppercase">
                            {t('auth.switchRole')}
                        </p>
                        {auth.roles.length === 0 && (
                            <p className="px-3 py-1.5 text-sm text-text-muted">{t('auth.noRoles')}</p>
                        )}
                        {auth.roles.map((role) => {
                            const label = roleLabel(role, t);
                            const active = role.id === auth.activeRoleId;

                            return (
                                <button
                                    key={role.id}
                                    type="button"
                                    role="menuitemradio"
                                    aria-checked={active}
                                    onClick={() => switchTo(role.id)}
                                    className="flex w-full items-center gap-2.5 rounded-md px-3 py-2 text-left hover:bg-sand-100"
                                >
                                    <span className="flex min-w-0 grow flex-col">
                                        <span className={cn('text-base', active && 'font-semibold')}>{label.name}</span>
                                        <span className="text-xs text-text-subtle">
                                            {label.scope}
                                            {role.acting_for_id && ` · ${t('auth.actingFor')}`}
                                        </span>
                                    </span>
                                    {active && <Check className="size-4 shrink-0 text-primary" aria-hidden />}
                                </button>
                            );
                        })}
                    </div>
                    {language && (
                        <div className="flex items-center justify-between border-t border-border px-3 py-2.5">
                            <span className="text-base">{t('common.language')}</span>
                            <LanguageToggle />
                        </div>
                    )}
                    <div className="border-t border-border pt-1.5">
                        <button
                            type="button"
                            role="menuitem"
                            onClick={() => router.post('/logout')}
                            className="flex w-full items-center gap-2.5 rounded-md px-3 py-2 text-base text-text hover:bg-sand-100"
                        >
                            <LogOut className="size-4 text-text-muted" aria-hidden />
                            {t('auth.signOut')}
                        </button>
                    </div>
                </div>
            )}
        </div>
    );
}
