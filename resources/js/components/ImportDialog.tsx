import { CircleCheck, TriangleAlert } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { Drawer } from '@/components/Drawer';
import { FileUpload } from '@/components/FileUpload';
import { useTranslation } from '@/lib/i18n';

export interface ImportReport {
    ready: number;
    errors: Array<{ row: number; problem: string }>;
}

interface Props {
    open: boolean;
    onClose: () => void;
    title?: string;
    /** Validates every row without saving anything. */
    check: (file: File) => Promise<ImportReport>;
    commit: (file: File) => Promise<void>;
}

/** Two steps so nothing is written until the person has seen which rows will fail. */
export function ImportDialog({ open, onClose, title, check, commit }: Props) {
    const { t } = useTranslation();
    const [file, setFile] = useState<File | null>(null);
    const [report, setReport] = useState<ImportReport | null>(null);
    const [busy, setBusy] = useState(false);

    const close = () => {
        setFile(null);
        setReport(null);
        onClose();
    };

    const run = async (action: () => Promise<void>) => {
        setBusy(true);
        try {
            await action();
        } finally {
            setBusy(false);
        }
    };

    return (
        <Drawer
            open={open}
            onClose={close}
            title={title ?? t('import.title')}
            width={480}
            footer={
                <>
                    <Button onClick={close}>{t('common.cancel')}</Button>
                    {report && report.ready > 0 ? (
                        <Button
                            variant="primary"
                            loading={busy}
                            onClick={() =>
                                file &&
                                run(async () => {
                                    await commit(file);
                                    close();
                                })
                            }
                        >
                            {t('import.importReady', { count: report.ready })}
                        </Button>
                    ) : (
                        <Button
                            variant="primary"
                            loading={busy}
                            disabled={!file}
                            onClick={() => file && run(async () => setReport(await check(file)))}
                        >
                            {busy ? t('import.checking') : t('import.check')}
                        </Button>
                    )}
                </>
            }
        >
            <p className="text-base text-text-muted">{t('import.chooseFile')}</p>
            <FileUpload
                label={t('upload.choose')}
                value={file}
                accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
                maxBytes={10_000_000}
                onChange={(next) => {
                    setFile(next);
                    setReport(null);
                }}
            />

            {report && (
                <div className="flex flex-col gap-3">
                    <p className="flex items-center gap-2 text-base font-semibold text-success">
                        <CircleCheck className="size-4" aria-hidden />
                        {t('import.ready', { count: report.ready })}
                    </p>
                    {report.errors.length === 0 ? (
                        <p className="text-sm text-text-muted">{t('import.allGood')}</p>
                    ) : (
                        <>
                            <p className="flex items-center gap-2 text-base font-semibold text-danger">
                                <TriangleAlert className="size-4" aria-hidden />
                                {t('import.errors', { count: report.errors.length })}
                            </p>
                            <div className="overflow-hidden rounded-md border border-border">
                                <table className="w-full text-sm">
                                    <thead className="bg-sand-50 text-left text-xs tracking-caps text-text-muted uppercase">
                                        <tr className="h-8">
                                            <th className="w-16 px-3">{t('import.row')}</th>
                                            <th className="px-3">{t('import.problem')}</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {report.errors.map((error) => (
                                            <tr
                                                key={`${error.row}-${error.problem}`}
                                                className="h-9 border-t border-border"
                                            >
                                                <td className="px-3 font-mono tabular-nums">{error.row}</td>
                                                <td className="px-3 text-text">{error.problem}</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                            <p className="text-sm text-text-muted">{t('import.fixAndRetry')}</p>
                        </>
                    )}
                </div>
            )}
        </Drawer>
    );
}
