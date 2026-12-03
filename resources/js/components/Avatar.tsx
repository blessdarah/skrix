import { cn } from '@/lib/cn';

const palettes = [
    'bg-cat-peach-bg text-cat-peach-text',
    'bg-cat-sage-bg text-cat-sage-text',
    'bg-cat-lilac-bg text-cat-lilac-text',
    'bg-cat-blue-bg text-cat-blue-text',
    'bg-cat-sun-bg text-cat-sun-text',
    'bg-cat-teal-bg text-cat-teal-text',
    'bg-cat-rose-bg text-cat-rose-text',
    'bg-cat-stone-bg text-cat-stone-text',
];

export function initials(name: string) {
    return name
        .split(/\s+/)
        .filter(Boolean)
        .slice(0, 2)
        .map((word) => word[0]?.toUpperCase())
        .join('');
}

export function Avatar({ name, size = 34, className }: { name: string; size?: number; className?: string }) {
    const palette =
        palettes[Array.from(name, (char) => char.charCodeAt(0)).reduce((sum, code) => sum + code, 0) % palettes.length];

    return (
        <span
            aria-hidden
            style={{ width: size, height: size }}
            className={cn(
                'inline-flex shrink-0 items-center justify-center rounded-full text-xs font-semibold',
                palette,
                className,
            )}
        >
            {initials(name)}
        </span>
    );
}
