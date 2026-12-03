import { ChevronDown, ChevronLeft, ChevronRight, Columns3, Download, Search, SearchX, X } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { Button } from '@/components/Button';
import { EmptyState } from '@/components/EmptyState';
import { type Segment, SegmentedTabs } from '@/components/SegmentedTabs';
import { Select } from '@/components/Select';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

export interface Column<Row> {
    key: string;
    header: string;
    cell: (row: Row) => ReactNode;
    align?: 'start' | 'end';
    width?: string;
}

export interface FilterChip {
    key: string;
    label: string;
    value: string;
}

export interface Pagination {
    from: number;
    to: number;
    total: number;
    perPage: number;
    onPrevious?: () => void;
    onNext?: () => void;
    onPerPage?: (perPage: number) => void;
}

interface Props<Row> {
    rows: Row[];
    columns: Column<Row>[];
    rowKey: (row: Row) => string | number;
    tabs?: { segments: Segment[]; active: string; onChange?: (key: string) => void };
    search?: { value: string; onChange: (value: string) => void; placeholder?: string };
    filters?: FilterChip[];
    onRemoveFilter?: (key: string) => void;
    onClearFilters?: () => void;
    /** Control that adds a filter, shown after the chips. */
    addFilter?: ReactNode;
    /** Shown at the right of the filter row, such as the matching count. */
    summary?: ReactNode;
    /** Shown at the left of the pagination footer. */
    footerNote?: ReactNode;
    onExport?: () => void;
    bulkActions?: (selected: Array<string | number>, clear: () => void) => ReactNode;
    /** Rows ticked when the table first shows. */
    defaultSelected?: Array<string | number>;
    pagination?: Pagination;
    onRowClick?: (row: Row) => void;
    empty?: ReactNode;
}

/**
 * The one list surface every module uses: toolbar, filter chips, table,
 * floating bulk bar once rows are selected, and pagination.
 */
export function RecordsTable<Row>({
    rows,
    columns,
    rowKey,
    tabs,
    search,
    filters = [],
    onRemoveFilter,
    onClearFilters,
    addFilter,
    summary,
    footerNote,
    onExport,
    bulkActions,
    defaultSelected = [],
    pagination,
    onRowClick,
    empty,
}: Props<Row>) {
    const { t } = useTranslation();
    const [selected, setSelected] = useState<Array<string | number>>(defaultSelected);
    const selectable = Boolean(bulkActions);
    const keys = rows.map(rowKey);
    const allSelected = keys.length > 0 && keys.every((key) => selected.includes(key));
    const filtering = filters.length > 0 || Boolean(search?.value);

    const toggle = (key: string | number) =>
        setSelected((current) => (current.includes(key) ? current.filter((k) => k !== key) : [...current, key]));
    const toggleAll = () => setSelected(allSelected ? [] : keys);
    const clear = () => setSelected([]);

    return (
        <div
            className={cn(
                'relative flex flex-col overflow-hidden rounded-lg border border-border bg-bg shadow-raised',
                selectable && selected.length > 0 && 'pb-16',
            )}
        >
            <div className="flex flex-wrap items-center gap-3 border-b border-border px-4 py-3">
                {tabs && <SegmentedTabs {...tabs} size="sm" />}
                <div className="ml-auto flex items-center gap-2">
                    {search && (
                        <label className="surface-well flex h-8 w-[240px] items-center gap-2 rounded-md border border-sand-300 px-2.5 shadow-well focus-within:border-primary">
                            <Search aria-hidden className="size-3.5 text-text-subtle" />
                            <input
                                type="search"
                                value={search.value}
                                onChange={(event) => search.onChange(event.target.value)}
                                placeholder={search.placeholder ?? t('common.search')}
                                aria-label={t('common.search')}
                                className="w-full bg-transparent text-sm outline-none placeholder:text-text-subtle"
                            />
                        </label>
                    )}
                    <Button size="sm" icon={<Columns3 className="size-3.5" />}>
                        {t('common.columns')}
                    </Button>
                    {onExport && (
                        <Button size="sm" icon={<Download className="size-3.5" />} onClick={onExport}>
                            {t('common.export')}
                        </Button>
                    )}
                </div>
            </div>

            {(filters.length > 0 || addFilter || summary) && (
                <div className="flex flex-wrap items-center gap-2 border-b border-border bg-sand-25 px-4 py-2.5">
                    {filters.map((filter) => (
                        <span
                            key={filter.key}
                            className="flex h-7 items-center gap-1.5 rounded-md bg-cobalt-50 pr-1 pl-2.5 text-sm text-cobalt-700"
                        >
                            <span>
                                {filter.label} {t('table.is')} <span className="font-semibold">{filter.value}</span>
                            </span>
                            {onRemoveFilter && (
                                <button
                                    type="button"
                                    onClick={() => onRemoveFilter(filter.key)}
                                    aria-label={`${t('common.clear')} ${filter.label}`}
                                    className="flex size-5 items-center justify-center rounded-sm hover:bg-cobalt-100"
                                >
                                    <X className="size-3" />
                                </button>
                            )}
                        </span>
                    ))}
                    {addFilter}
                    {filters.length > 1 && onClearFilters && (
                        <button type="button" onClick={onClearFilters} className="text-sm font-semibold text-primary">
                            {t('table.clearFilters')}
                        </button>
                    )}
                    {summary && <div className="ml-auto text-sm text-text-muted">{summary}</div>}
                </div>
            )}

            <div className="overflow-x-auto">
                <table className="w-full border-collapse text-base">
                    <thead>
                        <tr className="h-10 border-b border-border bg-sand-25 text-left text-xs font-semibold tracking-caps text-text-muted uppercase">
                            {selectable && (
                                <th className="w-11 pl-4">
                                    <Checkbox
                                        checked={allSelected}
                                        onChange={toggleAll}
                                        label={t('common.selected', { count: keys.length })}
                                    />
                                </th>
                            )}
                            {columns.map((column) => (
                                <th
                                    key={column.key}
                                    scope="col"
                                    style={{ width: column.width }}
                                    className={cn('px-4 font-semibold', column.align === 'end' && 'text-right')}
                                >
                                    {column.header}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((row) => {
                            const key = rowKey(row);
                            const isSelected = selected.includes(key);

                            return (
                                <tr
                                    key={key}
                                    onClick={onRowClick ? () => onRowClick(row) : undefined}
                                    aria-selected={selectable ? isSelected : undefined}
                                    className={cn(
                                        'h-14 border-t border-sand-100 first:border-t-0',
                                        isSelected ? 'bg-cobalt-50' : 'hover:bg-row-alt',
                                        onRowClick && 'cursor-pointer',
                                    )}
                                >
                                    {selectable && (
                                        <td className="pl-4" onClick={(event) => event.stopPropagation()}>
                                            <Checkbox
                                                checked={isSelected}
                                                onChange={() => toggle(key)}
                                                label={String(key)}
                                            />
                                        </td>
                                    )}
                                    {columns.map((column) => (
                                        <td
                                            key={column.key}
                                            className={cn(
                                                'px-4 text-text',
                                                column.align === 'end' && 'text-right tabular-nums',
                                            )}
                                        >
                                            {column.cell(row)}
                                        </td>
                                    ))}
                                </tr>
                            );
                        })}
                    </tbody>
                </table>

                {rows.length === 0 &&
                    (filtering ? (
                        <EmptyState
                            icon={<SearchX className="size-6" />}
                            title={t('table.noMatches')}
                            action={
                                onClearFilters && (
                                    <Button size="sm" onClick={onClearFilters}>
                                        {t('table.clearFilters')}
                                    </Button>
                                )
                            }
                        />
                    ) : (
                        (empty ?? <EmptyState title={t('table.empty')} />)
                    ))}
            </div>

            {pagination && rows.length > 0 && <PaginationFooter {...pagination} note={footerNote} />}

            {selectable && selected.length > 0 && (
                <div className="frost-dark absolute bottom-3 left-1/2 flex -translate-x-1/2 items-center gap-3 rounded-lg py-2 pr-2 pl-4 text-sm text-white shadow-dark-float">
                    <span className="font-semibold whitespace-nowrap">
                        {t('common.selected', { count: selected.length })}
                    </span>
                    <span aria-hidden className="h-5 w-px bg-white/20" />
                    {bulkActions?.(selected, clear)}
                    <button
                        type="button"
                        onClick={clear}
                        aria-label={t('common.clear')}
                        className="flex size-7 items-center justify-center rounded-md text-white/70 hover:bg-white/10"
                    >
                        <X className="size-4" />
                    </button>
                </div>
            )}
        </div>
    );
}

function PaginationFooter({
    from,
    to,
    total,
    perPage,
    onPrevious,
    onNext,
    onPerPage,
    note,
}: Pagination & { note?: ReactNode }) {
    const { t } = useTranslation();

    return (
        <div className="flex items-center gap-4 border-t border-border px-4 py-3 text-sm text-text-muted">
            <span className="grow">{note}</span>
            <span className="flex items-center gap-2">
                {t('common.rows')}
                <Select
                    aria-label={t('common.rows')}
                    value={perPage}
                    onChange={(size) => onPerPage?.(size)}
                    options={[25, 50, 100].map((size) => ({ value: size, label: String(size) }))}
                    triggerClassName="flex h-7 items-center gap-1 rounded-sm border border-sand-300 bg-bg pr-1.5 pl-2 font-semibold text-text"
                >
                    {perPage}
                    <ChevronDown aria-hidden className="size-3.5" />
                </Select>
            </span>
            <div className="flex items-center gap-3">
                <span className="tabular-nums">{t('common.rangeOf', { from, to, total: total.toLocaleString() })}</span>
                <div className="flex gap-1">
                    <PageButton label={t('common.previous')} onClick={onPrevious} disabled={from <= 1}>
                        <ChevronLeft className="size-4" />
                    </PageButton>
                    <PageButton label={t('common.next')} onClick={onNext} disabled={to >= total}>
                        <ChevronRight className="size-4" />
                    </PageButton>
                </div>
            </div>
        </div>
    );
}

function PageButton({
    label,
    onClick,
    disabled,
    children,
}: {
    label: string;
    onClick?: () => void;
    disabled: boolean;
    children: ReactNode;
}) {
    return (
        <button
            type="button"
            aria-label={label}
            onClick={onClick}
            disabled={disabled}
            className="flex size-8 items-center justify-center rounded-md border border-border text-text hover:bg-sand-50 disabled:opacity-40"
        >
            {children}
        </button>
    );
}

function Checkbox({ checked, onChange, label }: { checked: boolean; onChange: () => void; label: string }) {
    return (
        <input
            type="checkbox"
            checked={checked}
            onChange={onChange}
            aria-label={label}
            className="size-4 rounded-[4px] accent-primary"
        />
    );
}

/** Money owed reads in red and right-aligned; a zero balance stays neutral. */
export function Money({ amount, currency = 'XAF' }: { amount: number; currency?: string }) {
    return (
        <span className={cn('font-mono tabular-nums', amount > 0 && 'text-red-700')}>
            {amount.toLocaleString()} {currency}
        </span>
    );
}
