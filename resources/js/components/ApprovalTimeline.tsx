import { Check } from 'lucide-react';

import { cn } from '@/lib/cn';

export interface ApprovalStep {
    title: string;
    meta?: string;
    state: 'done' | 'current' | 'upcoming';
}

export function ApprovalTimeline({ steps, title }: { steps: ApprovalStep[]; title?: string }) {
    return (
        <section className="flex flex-col gap-1">
            {title && <h3 className="pb-3.5 text-md font-semibold text-text">{title}</h3>}
            <ol>
                {steps.map((step, index) => {
                    const isLast = index === steps.length - 1;
                    const nextIsDone = steps[index + 1]?.state === 'done';

                    return (
                        <li
                            key={index}
                            className="flex gap-3"
                            aria-current={step.state === 'current' ? 'step' : undefined}
                        >
                            <div className="flex flex-col items-center">
                                <Marker state={step.state} />
                                {!isLast && (
                                    <span
                                        aria-hidden
                                        className={cn(
                                            'h-[30px] w-0.5',
                                            step.state === 'done' && nextIsDone ? 'bg-leaf-500' : 'bg-sand-300',
                                        )}
                                    />
                                )}
                            </div>
                            <div className="flex flex-col pb-1">
                                <span
                                    className={cn(
                                        'text-base',
                                        step.state === 'upcoming' ? 'text-text-muted' : 'font-semibold',
                                        step.state === 'current'
                                            ? 'text-primary'
                                            : step.state === 'done' && 'text-text',
                                    )}
                                >
                                    {step.title}
                                </span>
                                {step.meta && <span className="text-xs text-text-subtle">{step.meta}</span>}
                            </div>
                        </li>
                    );
                })}
            </ol>
        </section>
    );
}

function Marker({ state }: { state: ApprovalStep['state'] }) {
    if (state === 'done') {
        return (
            <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-leaf-700">
                <Check className="size-3 text-white" strokeWidth={3} aria-hidden />
            </span>
        );
    }

    if (state === 'current') {
        return <span className="size-6 shrink-0 rounded-full border-[2.5px] border-primary bg-cobalt-50" />;
    }

    return <span className="size-6 shrink-0 rounded-full border-2 border-dashed border-sand-400" />;
}
