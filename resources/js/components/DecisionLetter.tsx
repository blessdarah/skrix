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

/** A decision letter as the applicant reads it. With highlight, merged-in values show in the primary colour, as on the admissions preview. */
export function DecisionLetter({
    letter,
    institution,
    faculty,
    highlight = false,
}: {
    letter: LetterContent;
    institution: string;
    faculty?: string;
    highlight?: boolean;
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
            <p className="flex flex-col">
                <span>{letter.signer}</span>
                <span className="text-sm text-text-muted">{letter.signer_role}</span>
            </p>
        </article>
    );
}
