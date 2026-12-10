import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

const styles = {
    primary: 'bg-work-accent text-work-night hover:brightness-95',
    secondary: 'border border-work-line bg-work-paper text-work-forest hover:bg-work-mist',
};

export default function ActionLink({
    href,
    children,
    tone = 'secondary',
    icon,
}: {
    href: string;
    children: ReactNode;
    tone?: keyof typeof styles;
    icon?: 'plus' | 'edit';
}) {
    return (
        <Link
            href={href}
            className={`inline-flex min-h-10 items-center gap-2 rounded-lg px-3.5 text-sm font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-forest ${styles[tone]}`}
        >
            {icon && (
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
                    {icon === 'plus' ? <path d="M10 4v12M4 10h12" /> : <path d="m4 16 1-4 8-8 3 3-8 8-4 1Z" />}
                </svg>
            )}
            {children}
        </Link>
    );
}
