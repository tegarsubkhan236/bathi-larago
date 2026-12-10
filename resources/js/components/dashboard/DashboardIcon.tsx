export type IconName =
    | 'grid'
    | 'building'
    | 'pin'
    | 'users'
    | 'shield'
    | 'receipt'
    | 'box'
    | 'chart'
    | 'arrow'
    | 'plus';

export default function DashboardIcon({ name }: { name: IconName }) {
    const paths: Record<IconName, React.ReactNode> = {
        grid: (
            <>
                <rect x="3" y="3" width="7" height="7" rx="1" />
                <rect x="14" y="3" width="7" height="7" rx="1" />
                <rect x="3" y="14" width="7" height="7" rx="1" />
                <rect x="14" y="14" width="7" height="7" rx="1" />
            </>
        ),
        building: (
            <>
                <path d="M4 21V5a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v16" />
                <path d="M2 21h20M8 7h2m4 0h2M8 11h2m4 0h2M9 21v-5h6v5" />
            </>
        ),
        pin: (
            <>
                <path d="M20 10c0 5-8 11-8 11S4 15 4 10a8 8 0 1 1 16 0Z" />
                <circle cx="12" cy="10" r="2.5" />
            </>
        ),
        users: (
            <>
                <circle cx="9" cy="8" r="3" />
                <path d="M3 20v-2a6 6 0 0 1 12 0v2M17 5a3 3 0 0 1 0 6m1 3a5 5 0 0 1 3 5v1" />
            </>
        ),
        shield: (
            <>
                <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z" />
                <path d="m9 12 2 2 4-4" />
            </>
        ),
        receipt: (
            <>
                <path d="M4 3h16v18l-3-2-3 2-2-2-3 2-2-2-3 2V3Z" />
                <path d="M8 8h8M8 12h8" />
            </>
        ),
        box: (
            <>
                <path d="m3 7 9-4 9 4v10l-9 4-9-4V7Z" />
                <path d="m3 7 9 4 9-4m-9 4v10" />
            </>
        ),
        chart: (
            <>
                <path d="M4 20V4m0 16h16M8 16v-5m5 5V7m5 9v-8" />
            </>
        ),
        arrow: (
            <>
                <path d="M4 12h16m-6-6 6 6-6 6" />
            </>
        ),
        plus: (
            <>
                <path d="M12 4v16M4 12h16" />
            </>
        ),
    };
    return (
        <svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-4 shrink-0"
        >
            {paths[name]}
        </svg>
    );
}
