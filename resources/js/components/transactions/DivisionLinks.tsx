import { Link } from '@inertiajs/react';
import type { Workspace } from '../../types/workspace';

export default function DivisionLinks({ workspace, href }: { workspace: Workspace; href: (id: number) => string }) {
    if (!workspace.businesses?.length) return null;
    return (
        <nav aria-label="Divisi transaksi" className="flex flex-wrap gap-2">
            {workspace.businesses.map((division) => (
                <Link
                    key={division.id}
                    href={href(division.id)}
                    aria-current={division.id === workspace.business?.id ? 'page' : undefined}
                    className={`rounded-lg border border-work-line px-4 py-2 text-sm font-semibold ${division.id === workspace.business?.id ? 'bg-work-accent text-work-night' : 'bg-work-paper text-work-forest'}`}
                >
                    {division.name}
                </Link>
            ))}
        </nav>
    );
}
