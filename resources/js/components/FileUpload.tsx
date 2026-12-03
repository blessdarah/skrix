import { FileText, LoaderCircle, Upload } from 'lucide-react';
import { useId, useRef, useState } from 'react';

import { Button } from '@/components/Button';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

interface Props {
    label: string;
    value: File | null;
    onChange: (file: File | null) => void;
    accept?: string;
    maxBytes?: number;
    error?: string;
}

/**
 * Photos taken on a phone are often several megabytes, and many students
 * upload on mobile data, so images are shrunk in the browser before the
 * size limit is checked.
 */
export function FileUpload({
    label,
    value,
    onChange,
    accept = 'image/*,application/pdf',
    maxBytes = 2_000_000,
    error,
}: Props) {
    const { t } = useTranslation();
    const id = useId();
    const input = useRef<HTMLInputElement>(null);
    const [compressing, setCompressing] = useState(false);
    const [problem, setProblem] = useState<string | null>(null);
    const message = error ?? problem;

    const choose = async (file: File | undefined) => {
        if (!file) return;
        setProblem(null);

        let prepared = file;
        if (file.type.startsWith('image/') && file.size > maxBytes) {
            setCompressing(true);
            prepared = await compressImage(file).finally(() => setCompressing(false));
        }

        if (prepared.size > maxBytes) {
            setProblem(t('upload.tooLarge', { size: formatBytes(prepared.size), limit: formatBytes(maxBytes) }));
            return;
        }

        onChange(prepared);
    };

    return (
        <div className="flex flex-col gap-1.5">
            <label htmlFor={id} className="text-sm font-semibold text-text">
                {label}
            </label>
            <div
                className={cn(
                    'flex items-center gap-3 rounded-md border border-dashed bg-surface p-3',
                    message ? 'border-danger' : 'border-sand-400',
                )}
            >
                <span className="flex size-10 shrink-0 items-center justify-center rounded-md bg-bg text-sand-600 shadow-raised">
                    {compressing ? (
                        <LoaderCircle className="size-4 animate-spin" />
                    ) : value ? (
                        <FileText className="size-4" />
                    ) : (
                        <Upload className="size-4" />
                    )}
                </span>
                <div className="flex min-w-0 grow flex-col">
                    <span className="truncate text-base text-text">
                        {compressing ? t('upload.compressing') : (value?.name ?? t('upload.choose'))}
                    </span>
                    <span className="text-xs text-text-subtle">
                        {value ? formatBytes(value.size) : t('upload.hint', { size: formatBytes(maxBytes) })}
                    </span>
                </div>
                {value ? (
                    <div className="flex gap-1.5">
                        <Button size="sm" variant="ghost" onClick={() => input.current?.click()}>
                            {t('upload.replace')}
                        </Button>
                        <Button size="sm" variant="ghost" onClick={() => onChange(null)}>
                            {t('upload.remove')}
                        </Button>
                    </div>
                ) : (
                    <Button size="sm" onClick={() => input.current?.click()} disabled={compressing}>
                        {t('upload.choose')}
                    </Button>
                )}
                <input
                    ref={input}
                    id={id}
                    type="file"
                    accept={accept}
                    className="sr-only"
                    aria-invalid={Boolean(message) || undefined}
                    onChange={(event) => {
                        void choose(event.target.files?.[0]);
                        event.target.value = '';
                    }}
                />
            </div>
            {message && <p className="text-xs text-danger">{message}</p>}
        </div>
    );
}

export async function compressImage(file: File, maxEdge = 1600, quality = 0.8): Promise<File> {
    const bitmap = await createImageBitmap(file);
    const scale = Math.min(1, maxEdge / Math.max(bitmap.width, bitmap.height));
    const canvas = document.createElement('canvas');
    canvas.width = Math.round(bitmap.width * scale);
    canvas.height = Math.round(bitmap.height * scale);
    canvas.getContext('2d')?.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    bitmap.close();

    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality));
    if (!blob || blob.size >= file.size) return file;

    return new File([blob], file.name.replace(/\.\w+$/, '.jpg'), { type: 'image/jpeg' });
}

export function formatBytes(bytes: number) {
    if (bytes < 1000) return `${bytes} B`;
    if (bytes < 1_000_000) return `${Math.round(bytes / 1000)} KB`;

    return `${(bytes / 1_000_000).toFixed(1)} MB`;
}
