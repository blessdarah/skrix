import { Check, ChevronDown, Lock, Search, X } from 'lucide-react';
import {
    type KeyboardEvent,
    type ReactNode,
    type RefObject,
    useEffect,
    useId,
    useLayoutEffect,
    useRef,
    useState,
} from 'react';

import { Button } from '@/components/Button';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

type Value = string | number | null;

export interface SelectOption<V extends Value> {
    value: V;
    label: string;
    /** Right-aligned detail, such as a count. */
    hint?: ReactNode;
    /** A colour for the small square before the label, such as a department tone. */
    swatch?: string;
    /** A second line under the label, such as why the option is disabled. */
    description?: string;
    disabled?: boolean;
    /** Extra text the search matches, such as a code. */
    keywords?: string;
}

interface CommonProps<V extends Value> {
    options: SelectOption<V>[];
    id?: string;
    placeholder?: string;
    /** The small caps label over the options. */
    heading?: string;
    searchPlaceholder?: string;
    /** Search shows from 8 options up unless this says otherwise. */
    searchable?: boolean;
    invalid?: boolean;
    disabled?: boolean;
    className?: string;
    'aria-label'?: string;
    'aria-describedby'?: string;
    /** A trigger of the page's own, such as a filter chip, in place of the input-like one. */
    children?: ReactNode;
    triggerClassName?: string;
}

/** Picks one value. Include an option whose value is null for "None". */
export function Select<V extends Value>({
    value,
    onChange,
    ...props
}: CommonProps<V> & { value: V; onChange: (value: V) => void }) {
    const selected = props.options.find((o) => o.value === value);

    return (
        <Dropdown
            {...props}
            multiple={false}
            chosen={value === null && !selected ? [] : [value]}
            onPick={(next) => onChange(next[0])}
            display={
                selected && (
                    <span className="flex min-w-0 items-center gap-2">
                        {selected.swatch && <Swatch color={selected.swatch} />}
                        <span className="truncate">{selected.label}</span>
                    </span>
                )
            }
        />
    );
}

/** Picks many values. Changes apply together when the person presses Apply. */
export function MultiSelect<V extends Exclude<Value, null>>({
    value,
    onChange,
    ...props
}: CommonProps<V> & { value: V[]; onChange: (value: V[]) => void }) {
    const { t } = useTranslation();
    const selected = props.options.filter((o) => value.includes(o.value));
    const shown = selected.slice(0, 2);

    return (
        <Dropdown
            {...props}
            multiple
            chosen={value}
            onPick={onChange}
            display={
                selected.length > 0 && (
                    <span className="pointer-events-none relative z-10 flex min-w-0 items-center gap-1.5">
                        {shown.map((option) => (
                            <span
                                key={String(option.value)}
                                className="flex h-[26px] shrink-0 items-center gap-1 rounded-[7px] bg-sand-100 pr-1.5 pl-2 text-xs font-medium text-text"
                            >
                                {option.label}
                                {!props.disabled && (
                                    <button
                                        type="button"
                                        aria-label={t('common.remove', { label: option.label })}
                                        onClick={() => onChange(value.filter((v) => v !== option.value))}
                                        className="pointer-events-auto flex size-4 items-center justify-center rounded-sm text-sand-600 hover:bg-sand-200"
                                    >
                                        <X className="size-[11px]" strokeWidth={2.5} aria-hidden />
                                    </button>
                                )}
                            </span>
                        ))}
                        {selected.length > shown.length && (
                            <span className="text-xs font-semibold text-text-muted">
                                +{selected.length - shown.length}
                            </span>
                        )}
                    </span>
                )
            }
        />
    );
}

function Dropdown<V extends Value>({
    options,
    id,
    placeholder,
    heading,
    searchPlaceholder,
    searchable,
    invalid = false,
    disabled = false,
    className,
    children,
    triggerClassName,
    multiple,
    chosen,
    onPick,
    display,
    ...aria
}: CommonProps<V> & {
    multiple: boolean;
    chosen: V[];
    onPick: (value: V[]) => void;
    display: ReactNode;
}) {
    const { t } = useTranslation();
    const listId = useId();
    const trigger = useRef<HTMLButtonElement>(null);
    const panel = useRef<HTMLDivElement>(null);
    const search = useRef<HTMLInputElement>(null);
    const list = useRef<HTMLDivElement>(null);
    const [open, setOpen] = useState(false);
    const [query, setQuery] = useState('');
    const [draft, setDraft] = useState<V[]>(chosen);
    const [active, setActive] = useState(0);

    const withSearch = searchable ?? options.length >= 8;
    const needle = query.trim().toLowerCase();
    const visible = needle
        ? options.filter((o) =>
              [o.label, o.description, o.keywords].some((text) => text?.toLowerCase().includes(needle)),
          )
        : options;
    const picked = multiple ? draft : chosen;

    usePlacement(open, trigger, panel);

    useEffect(() => {
        if (!open) return;
        const outside = (event: MouseEvent) => {
            const target = event.target as Node;
            if (!panel.current?.contains(target) && !trigger.current?.parentElement?.contains(target)) setOpen(false);
        };
        document.addEventListener('mousedown', outside);

        return () => document.removeEventListener('mousedown', outside);
    }, [open]);

    useEffect(() => {
        if (open) (withSearch ? search.current : list.current)?.focus();
    }, [open, withSearch]);

    useEffect(() => {
        if (open) document.getElementById(`${listId}-${active}`)?.scrollIntoView({ block: 'nearest' });
    }, [open, active, listId]);

    const show = () => {
        if (disabled) return;
        const first = options.findIndex((o) => chosen.includes(o.value));
        setQuery('');
        setDraft(chosen);
        setActive(Math.max(0, first));
        setOpen(true);
    };

    const close = () => {
        setOpen(false);
        trigger.current?.focus();
    };

    const pick = (option: SelectOption<V> | undefined) => {
        if (!option || option.disabled) return;
        if (!multiple) {
            onPick([option.value]);
            close();
            return;
        }
        setDraft((current) =>
            current.includes(option.value) ? current.filter((v) => v !== option.value) : [...current, option.value],
        );
    };

    const move = (step: number) => {
        if (visible.length === 0) return;
        let next = active;
        for (let i = 0; i < visible.length; i++) {
            next = (next + step + visible.length) % visible.length;
            if (!visible[next].disabled) break;
        }
        setActive(next);
    };

    const onPanelKey = (event: KeyboardEvent) => {
        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
            event.preventDefault();
            move(event.key === 'ArrowDown' ? 1 : -1);
        } else if (event.key === 'Enter') {
            event.preventDefault();
            if (multiple && (event.metaKey || event.ctrlKey)) apply();
            else pick(visible[active]);
        } else if (event.key === ' ' && multiple && !query) {
            event.preventDefault();
            pick(visible[active]);
        } else if (event.key === 'Escape') {
            // Keep the Escape from also closing the drawer the field sits in.
            event.preventDefault();
            event.stopPropagation();
            close();
        } else if (event.key === 'Tab') {
            setOpen(false);
        }
    };

    const apply = () => {
        onPick(draft);
        close();
    };

    const enabled = visible.filter((o) => !o.disabled).map((o) => o.value);
    const allPicked = enabled.length > 0 && enabled.every((v) => draft.includes(v));

    return (
        <div className={cn('relative', !children && 'w-full', className)}>
            <button
                ref={trigger}
                id={id}
                type="button"
                disabled={disabled}
                aria-haspopup="listbox"
                aria-expanded={open}
                aria-controls={open ? listId : undefined}
                aria-invalid={invalid || undefined}
                aria-label={aria['aria-label']}
                aria-describedby={aria['aria-describedby']}
                onClick={() => (open ? setOpen(false) : show())}
                onKeyDown={(event) => {
                    if (open) onPanelKey(event);
                    else if (['ArrowDown', 'ArrowUp'].includes(event.key)) {
                        event.preventDefault();
                        show();
                    }
                }}
                className={cn(
                    children
                        ? triggerClassName
                        : cn(
                              'flex min-h-10 w-full items-center justify-between gap-2 rounded-md border pr-3 text-left text-base text-text outline-none',
                              multiple && display ? 'pl-2' : 'pl-3.5',
                              disabled
                                  ? 'cursor-not-allowed border-sand-200 bg-sand-100 text-sand-400'
                                  : open
                                    ? 'border-primary bg-bg shadow-[0_0_0_3px_#3451D129,0_2px_6px_-2px_#3451D14D]'
                                    : invalid
                                      ? 'border-red-500 bg-bg shadow-[0_0_0_3px_#D63A331F]'
                                      : 'surface-well border-sand-300 shadow-well focus-visible:border-primary focus-visible:shadow-[0_0_0_3px_#3451D129]',
                          ),
                )}
            >
                {children ?? (
                    <>
                        {multiple
                            ? !display && <Placeholder text={placeholder ?? t('common.choose')} disabled={disabled} />
                            : (display ?? <Placeholder text={placeholder ?? t('common.choose')} disabled={disabled} />)}
                        {disabled ? (
                            <Lock className="ml-auto size-3.5 shrink-0 text-sand-400" strokeWidth={2.5} aria-hidden />
                        ) : (
                            <ChevronDown
                                aria-hidden
                                className={cn(
                                    'ml-auto size-4 shrink-0 transition-transform',
                                    open ? 'rotate-180 text-primary' : invalid ? 'text-red-600' : 'text-sand-700',
                                )}
                            />
                        )}
                    </>
                )}
            </button>
            {multiple && display && !children && (
                <span className="pointer-events-none absolute inset-y-0 left-2 flex items-center pr-9">{display}</span>
            )}

            {open && (
                <div
                    ref={panel}
                    popover="manual"
                    onKeyDown={onPanelKey}
                    className="frost-popover m-0 flex flex-col overflow-visible rounded-lg border border-white/80 p-1.5 text-text shadow-[inset_0_1px_0_#FFFFFFE6,0_0_0_1px_#18181B12,0_12px_32px_#18181B24,0_2px_6px_#18181B0F] [inset:auto]"
                >
                    {withSearch && (
                        <label className="mb-1 flex h-9 shrink-0 items-center gap-2 rounded-[9px] border border-border bg-bg px-2.5">
                            <Search className="size-3.5 shrink-0 text-sand-600" aria-hidden />
                            <input
                                ref={search}
                                value={query}
                                onChange={(event) => {
                                    setQuery(event.target.value);
                                    setActive(0);
                                }}
                                placeholder={searchPlaceholder ?? t('common.search')}
                                aria-controls={listId}
                                aria-activedescendant={visible.length ? `${listId}-${active}` : undefined}
                                className="h-full w-full min-w-0 bg-transparent text-sm outline-none placeholder:text-text-subtle"
                            />
                        </label>
                    )}
                    {(heading || multiple) && (
                        <div className="flex items-center justify-between px-2.5 pt-2 pb-1">
                            <span className="text-[11px] leading-[14px] font-semibold tracking-[0.04em] text-text-subtle uppercase">
                                {heading}
                            </span>
                            {multiple && enabled.length > 0 && (
                                <button
                                    type="button"
                                    tabIndex={-1}
                                    onClick={() =>
                                        setDraft((current) =>
                                            allPicked
                                                ? current.filter((v) => !enabled.includes(v))
                                                : [...new Set([...current, ...enabled])],
                                        )
                                    }
                                    className="text-xs font-semibold text-cobalt-700 hover:underline"
                                >
                                    {allPicked ? t('common.clear') : t('common.selectAll')}
                                </button>
                            )}
                        </div>
                    )}
                    <div
                        ref={list}
                        id={listId}
                        role="listbox"
                        tabIndex={-1}
                        aria-multiselectable={multiple || undefined}
                        aria-activedescendant={visible.length ? `${listId}-${active}` : undefined}
                        className="flex max-h-80 flex-col overflow-y-auto outline-none"
                    >
                        {visible.length === 0 && (
                            <p className="px-2.5 py-3 text-sm text-text-muted">{t('common.noMatches', { query })}</p>
                        )}
                        {visible.map((option, index) => {
                            const isPicked = picked.includes(option.value);

                            return (
                                <div
                                    key={String(option.value)}
                                    id={`${listId}-${index}`}
                                    role="option"
                                    aria-selected={isPicked}
                                    aria-disabled={option.disabled || undefined}
                                    onMouseEnter={() => !option.disabled && setActive(index)}
                                    onMouseDown={(event) => event.preventDefault()}
                                    onClick={() => pick(option)}
                                    className={cn(
                                        'flex min-h-10 shrink-0 items-center gap-2.5 rounded-[9px] px-2.5 py-1',
                                        option.disabled ? 'cursor-not-allowed' : 'cursor-pointer',
                                        !multiple && isPicked
                                            ? 'bg-cobalt-50'
                                            : index === active && !option.disabled && 'bg-sand-100',
                                    )}
                                >
                                    {multiple && <Checkbox checked={isPicked} />}
                                    {option.swatch !== undefined && (
                                        <Swatch color={option.disabled ? 'var(--color-sand-300)' : option.swatch} />
                                    )}
                                    <span className="flex min-w-0 grow flex-col">
                                        <span
                                            className={cn(
                                                'truncate text-base leading-[18px]',
                                                option.disabled ? 'text-sand-400' : 'text-text',
                                                !multiple && isPicked && 'font-semibold',
                                            )}
                                        >
                                            {option.label}
                                        </span>
                                        {option.description && (
                                            <span className="text-[11px] leading-[14px] text-text-subtle">
                                                {option.description}
                                            </span>
                                        )}
                                    </span>
                                    {option.hint !== undefined && (
                                        <span
                                            className={cn(
                                                'shrink-0 text-xs text-text-subtle tabular-nums',
                                                multiple && 'font-medium',
                                            )}
                                        >
                                            {option.hint}
                                        </span>
                                    )}
                                    {!multiple && (
                                        <span className="w-[15px] shrink-0">
                                            {isPicked && (
                                                <Check
                                                    className="size-[15px] text-primary"
                                                    strokeWidth={2.5}
                                                    aria-hidden
                                                />
                                            )}
                                        </span>
                                    )}
                                </div>
                            );
                        })}
                    </div>
                    {multiple && (
                        <div className="mt-1 flex items-center justify-between border-t border-border px-1.5 pt-2 pb-0.5">
                            <button
                                type="button"
                                onClick={() => setDraft([])}
                                className="pl-1 text-sm font-medium text-text-muted hover:text-text"
                            >
                                {t('common.clear')}
                            </button>
                            <Button size="sm" variant="primary" onClick={apply}>
                                {t('common.apply', { count: draft.length })}
                            </Button>
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}

/**
 * Puts the panel in the top layer, so drawers' scrolling bodies can't clip
 * it, under the trigger at least as wide as it; it flips above near the
 * bottom edge and becomes a sheet on phones.
 */
function usePlacement(open: boolean, trigger: RefObject<HTMLElement | null>, panel: RefObject<HTMLElement | null>) {
    useLayoutEffect(() => {
        const el = panel.current;
        if (!open || !el || !trigger.current) return;
        el.showPopover();

        const place = () => {
            const anchor = trigger.current?.getBoundingClientRect();
            if (!anchor) return;
            if (window.innerWidth < 768) {
                Object.assign(el.style, { left: '8px', right: '8px', top: 'auto', bottom: '8px', width: 'auto' });
                return;
            }
            const width = Math.max(anchor.width, 240);
            const below = window.innerHeight - anchor.bottom;
            const up = below < el.offsetHeight + 12 && anchor.top > below;
            Object.assign(el.style, {
                width: `${width}px`,
                left: `${Math.max(8, Math.min(anchor.left, window.innerWidth - width - 8))}px`,
                right: 'auto',
                top: up ? 'auto' : `${anchor.bottom + 6}px`,
                bottom: up ? `${window.innerHeight - anchor.top + 6}px` : 'auto',
            });
        };
        place();
        window.addEventListener('resize', place);
        window.addEventListener('scroll', place, true);

        return () => {
            window.removeEventListener('resize', place);
            window.removeEventListener('scroll', place, true);
        };
    }, [open, trigger, panel]);
}

function Placeholder({ text, disabled }: { text: string; disabled: boolean }) {
    return <span className={cn('truncate', disabled ? 'text-sand-400' : 'text-text-subtle')}>{text}</span>;
}

function Swatch({ color }: { color: string }) {
    return <span aria-hidden className="size-2.5 shrink-0 rounded-[3px]" style={{ backgroundColor: color }} />;
}

function Checkbox({ checked }: { checked: boolean }) {
    return (
        <span
            aria-hidden
            className={cn(
                'flex size-[18px] shrink-0 items-center justify-center rounded-[5px]',
                checked ? 'bg-cobalt-600' : 'border-[1.5px] border-sand-500 bg-bg',
            )}
        >
            {checked && <Check className="size-3 text-white" strokeWidth={3} />}
        </span>
    );
}
