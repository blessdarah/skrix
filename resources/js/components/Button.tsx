import { Link } from '@inertiajs/react';
import { LoaderCircle } from 'lucide-react';
import type { ButtonHTMLAttributes, ReactNode } from 'react';

import { cn } from '@/lib/cn';

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger';
type Size = 'sm' | 'md' | 'lg';

const variants: Record<Variant, string> = {
    primary: 'surface-primary shadow-primary text-white hover:brightness-105',
    secondary: 'surface-raised shadow-raised border border-sand-300 text-text hover:bg-sand-50',
    ghost: 'text-primary hover:bg-primary-tint',
    danger: 'surface-danger shadow-danger text-white hover:brightness-105',
};

const sizes: Record<Size, string> = {
    sm: 'h-8 px-3 text-sm',
    md: 'h-10 px-4 text-base',
    lg: 'h-12 px-5 text-md',
};

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: Variant;
    size?: Size;
    href?: string;
    icon?: ReactNode;
    loading?: boolean;
}

export function Button({
    variant = 'secondary',
    size = 'md',
    href,
    icon,
    loading = false,
    className,
    children,
    disabled,
    type = 'button',
    ...rest
}: Props) {
    const classes = cn(
        'inline-flex shrink-0 items-center justify-center gap-2 rounded-md font-semibold whitespace-nowrap transition',
        'disabled:pointer-events-none disabled:opacity-40',
        variants[variant],
        sizes[size],
        className,
    );

    const content = (
        <>
            {loading ? <LoaderCircle className="size-4 animate-spin" aria-hidden /> : icon}
            {children}
        </>
    );

    if (href && !disabled) {
        return (
            <Link href={href} className={classes} aria-label={rest['aria-label']} title={rest.title}>
                {content}
            </Link>
        );
    }

    return (
        <button type={type} className={classes} disabled={disabled || loading} aria-busy={loading} {...rest}>
            {content}
        </button>
    );
}

export function IconButton({ label, className, children, ...rest }: Props & { label: string }) {
    return (
        <button
            type="button"
            aria-label={label}
            title={label}
            className={cn(
                'inline-flex size-8 shrink-0 items-center justify-center rounded-[8px] border border-border bg-bg text-sand-700 transition hover:bg-sand-50',
                className,
            )}
            {...rest}
        >
            {children}
        </button>
    );
}
