import { ChevronDown, CircleAlert } from 'lucide-react';
import {
    type InputHTMLAttributes,
    type ReactNode,
    type SelectHTMLAttributes,
    type TextareaHTMLAttributes,
    useId,
} from 'react';

import { cn } from '@/lib/cn';

interface FieldProps {
    label: string;
    /** Shown at the right of the label, such as "Optional" or a counter. */
    aside?: ReactNode;
    hint?: ReactNode;
    error?: string;
    children: (props: { id: string; describedBy?: string; invalid: boolean }) => ReactNode;
}

export function Field({ label, aside, hint, error, children }: FieldProps) {
    const id = useId();
    const describedBy = error || hint ? `${id}-description` : undefined;

    return (
        <div className="flex flex-col gap-1.5">
            <div className="flex items-baseline justify-between gap-2">
                <label htmlFor={id} className="text-sm font-semibold text-text">
                    {label}
                </label>
                {aside && <span className="text-xs text-text-subtle">{aside}</span>}
            </div>
            {children({ id, describedBy, invalid: Boolean(error) })}
            {(error || hint) && (
                <p id={describedBy} className={cn('text-xs', error ? 'text-danger' : 'text-text-subtle')}>
                    {error ?? hint}
                </p>
            )}
        </div>
    );
}

interface TextInputProps extends InputHTMLAttributes<HTMLInputElement> {
    invalid?: boolean;
    mono?: boolean;
    leading?: ReactNode;
}

export function TextInput({ invalid = false, mono = false, leading, className, ...rest }: TextInputProps) {
    return (
        <div
            className={cn(
                'surface-well flex h-10 items-center gap-2 rounded-md border px-3 shadow-well',
                'focus-within:border-primary focus-within:shadow-[0_0_0_3px_#3451D129]',
                invalid ? 'border-danger' : 'border-sand-300',
                className,
            )}
        >
            {leading && <span className="shrink-0 text-text-subtle">{leading}</span>}
            <input
                aria-invalid={invalid || undefined}
                className={cn(
                    'h-full w-full min-w-0 bg-transparent text-base text-text outline-none placeholder:text-text-subtle',
                    mono && 'font-mono',
                )}
                {...rest}
            />
            {invalid && <CircleAlert aria-hidden className="size-4 shrink-0 text-danger" />}
        </div>
    );
}

const wellClasses = (invalid: boolean) =>
    cn(
        'surface-well rounded-md border shadow-well text-base text-text outline-none',
        'focus:border-primary focus:shadow-[0_0_0_3px_#3451D129]',
        invalid ? 'border-danger' : 'border-sand-300',
    );

export function SelectInput({
    invalid = false,
    className,
    children,
    ...rest
}: SelectHTMLAttributes<HTMLSelectElement> & { invalid?: boolean }) {
    return (
        <span className={cn('relative block', className)}>
            <select
                aria-invalid={invalid || undefined}
                className={cn(wellClasses(invalid), 'h-10 w-full appearance-none pr-9 pl-3')}
                {...rest}
            >
                {children}
            </select>
            <ChevronDown aria-hidden className="pointer-events-none absolute top-3 right-3 size-4 text-text-subtle" />
        </span>
    );
}

export function TextArea({
    invalid = false,
    className,
    ...rest
}: TextareaHTMLAttributes<HTMLTextAreaElement> & { invalid?: boolean }) {
    return (
        <textarea
            aria-invalid={invalid || undefined}
            className={cn(wellClasses(invalid), 'min-h-24 w-full px-3 py-2 placeholder:text-text-subtle', className)}
            {...rest}
        />
    );
}
