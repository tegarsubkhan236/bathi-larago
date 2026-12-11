export default function StatusBadge({
    active,
    activeLabel = 'Aktif',
    inactiveLabel = 'Nonaktif',
}: {
    active: boolean;
    activeLabel?: string;
    inactiveLabel?: string;
}) {
    return (
        <span
            className={`inline-flex items-center rounded-full px-2.5 py-1 text-xs font-semibold ${active ? 'bg-work-positive-bg text-work-positive' : 'bg-work-error-bg text-work-error'}`}
        >
            {active ? activeLabel : inactiveLabel}
        </span>
    );
}
