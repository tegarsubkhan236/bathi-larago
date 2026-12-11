import { useEffect, useRef, type ReactNode } from 'react';

export default function Modal({
    open,
    title,
    description,
    onClose,
    children,
}: {
    open: boolean;
    title: string;
    description?: string;
    onClose: () => void;
    children: ReactNode;
}) {
    const dialog = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        const element = dialog.current;
        if (!element) return;
        if (open && !element.open) element.showModal();
        if (!open && element.open) element.close();
    }, [open]);

    return (
        <dialog
            ref={dialog}
            onClose={onClose}
            onCancel={onClose}
            aria-labelledby="modal-title"
            className="m-auto w-[min(560px,calc(100vw-2rem))] rounded-2xl border border-work-line bg-work-paper p-0 text-work-ink shadow-2xl backdrop:bg-work-night/50"
        >
            {open && (
                <div className="max-h-[85vh] overflow-y-auto p-6">
                    <div className="flex items-start justify-between gap-4">
                        <div>
                            <h2 id="modal-title" className="font-[Georgia,serif] text-2xl tracking-tight">
                                {title}
                            </h2>
                            {description && <p className="mt-1 text-sm text-work-muted">{description}</p>}
                        </div>
                        <button
                            type="button"
                            onClick={onClose}
                            aria-label="Tutup"
                            className="grid size-9 shrink-0 place-items-center rounded-lg text-work-muted hover:bg-work-mist focus-visible:outline-2 focus-visible:outline-work-forest"
                        >
                            <svg
                                aria-hidden="true"
                                viewBox="0 0 20 20"
                                className="size-4"
                                fill="none"
                                stroke="currentColor"
                                strokeWidth="2"
                                strokeLinecap="round"
                            >
                                <path d="M5 5l10 10M15 5 5 15" />
                            </svg>
                        </button>
                    </div>
                    <div className="mt-5">{children}</div>
                </div>
            )}
        </dialog>
    );
}
