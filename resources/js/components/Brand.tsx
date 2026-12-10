export default function Brand({ inverse = false }: { inverse?: boolean }) {
    return (
        <div className="flex items-center gap-3">
            <span
                aria-hidden="true"
                className={`grid size-9 shrink-0 place-items-center rounded-lg border text-lg font-bold ${inverse ? 'border-work-accent/70 text-work-accent' : 'border-work-night bg-work-night text-work-accent'}`}
            >
                b.
            </span>
            <div>
                <p
                    className={`text-lg font-semibold tracking-[-0.04em] ${inverse ? 'text-work-paper' : 'text-work-ink'}`}
                >
                    Bathi
                </p>
                <p
                    className={`text-[10px] font-medium tracking-[0.23em] uppercase ${inverse ? 'text-work-sage' : 'text-work-muted'}`}
                >
                    Ruang operasional
                </p>
            </div>
        </div>
    );
}
