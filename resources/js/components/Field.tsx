import { CircleAlert } from 'lucide-react';
import { type InputHTMLAttributes, type ReactNode, useId } from 'react';

import { cn } from '@/lib/cn';

interface FieldProps {
    label: string;
    hint?: ReactNode;
    error?: string;
    children: (props: { id: string; describedBy?: string; invalid: boolean }) => ReactNode;
}

export function Field({ label, hint, error, children }: FieldProps) {
    const id = useId();
    const describedBy = error || hint ? `${id}-description` : undefined;

    return (
        <div className="flex flex-col gap-1.5">
            <label htmlFor={id} className="text-sm font-semibold text-text">
                {label}
            </label>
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
