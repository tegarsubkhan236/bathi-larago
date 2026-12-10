import { Link } from '@inertiajs/react';

export default function BackLink({ href, children }: { href: string; children?: string }) {
    return (
        <Link
            href={href}
            className="inline-flex min-h-10 items-center gap-2 rounded-lg border border-work-line bg-work-paper px-3.5 text-sm font-semibold text-work-forest transition-colors hover:bg-work-mist focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-forest"
        >
            <svg
                aria-hidden="true"
                viewBox="0 0 20 20"
                className="size-4"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
            >
                <path d="M12 4 6 10l6 6" />
            </svg>
            {children ?? 'Kembali ke daftar'}
        </Link>
    );
}
