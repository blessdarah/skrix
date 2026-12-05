import { cn } from '@/lib/cn';

export interface LetterSegment {
    text: string;
    field: boolean;
}

export interface LetterContent {
    title: string;
    greeting: LetterSegment[];
    paragraphs: LetterSegment[][];
    signer: string;
    signer_role: string;
    reference: string;
    date: string;
}

export interface LetterVerification {
    code: string;
    site: string;
    qr: string;
    size: number;
}

/** A decision letter as the applicant reads it. With highlight, merged-in values show in the primary colour, as on the admissions preview. */
export function DecisionLetter({
    letter,
    institution,
    faculty,
    highlight = false,
    verification,
}: {
    letter: LetterContent;
    institution: string;
    faculty?: string;
    highlight?: boolean;
    verification?: LetterVerification;
}) {
    const segments = (parts: LetterSegment[]) =>
        parts.map((part, index) =>
            part.field ? (
                <span key={index} className={cn(highlight && 'font-medium text-primary')}>
                    {part.text}
                </span>
            ) : (
                <span key={index}>{part.text}</span>
            ),
        );

    return (
        <article className="flex min-w-0 flex-col gap-5 rounded-md border border-border bg-white px-5 py-6 text-base leading-[22px] text-text shadow-sm md:px-10 md:py-9 print:border-0 print:shadow-none">
            <header className="flex flex-col gap-3 border-b border-border pb-5 sm:flex-row sm:items-start sm:justify-between sm:gap-4">
                <div className="flex items-center gap-3">
                    <span className="flex size-9 items-center justify-center rounded-md bg-primary text-sm font-semibold text-white">
                        {institution
                            .split(/\s+/)
                            .map((word) => word[0])
                            .join('')
                            .slice(0, 2)
                            .toUpperCase()}
                    </span>
                    <span className="flex flex-col">
                        <span className="font-semibold">{institution}</span>
                        {faculty && <span className="text-sm text-text-muted">{faculty}</span>}
                    </span>
                </div>
                <span className="flex flex-col text-sm text-text-muted sm:items-end">
                    {letter.reference && <span className="font-mono">REF {letter.reference}</span>}
                    <span>{letter.date}</span>
                </span>
            </header>
            <h2 className="text-lg font-semibold">{letter.title}</h2>
            <p>{segments(letter.greeting)}</p>
            {letter.paragraphs.map((paragraph, index) => (
                <p key={index}>{segments(paragraph)}</p>
            ))}
            <div className="flex flex-col gap-5 sm:flex-row sm:items-end sm:justify-between">
                <p className="flex flex-col">
                    <span>{letter.signer}</span>
                    <span className="text-sm text-text-muted">{letter.signer_role}</span>
                </p>
                {verification && <VerificationStamp verification={verification} />}
            </div>
        </article>
    );
}

function VerificationStamp({ verification }: { verification: LetterVerification }) {
    return (
        <div className="flex shrink-0 items-center gap-4 self-start rounded-md border border-border px-3 py-3 sm:self-auto">
            <span className="flex flex-col gap-1">
                <span className="text-xs text-text-muted">{verification.site}</span>
                <span className="font-mono text-sm">{verification.code}</span>
            </span>
            <svg
                viewBox={`0 0 ${verification.size} ${verification.size}`}
                className="size-20 shrink-0"
                shapeRendering="crispEdges"
                aria-hidden
            >
                <rect width="100%" height="100%" fill="white" />
                <path d={verification.qr} fill="currentColor" />
            </svg>
        </div>
    );
}
