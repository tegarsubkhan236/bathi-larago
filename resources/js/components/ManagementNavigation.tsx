import { Link } from '@inertiajs/react';
import type { Workspace } from '../types/workspace';

type ManagementSection = 'master' | 'businesses' | 'outlets' | 'team' | 'roles';

export default function ManagementNavigation({
    can,
    businessId,
    active,
}: {
    can: Workspace['can'];
    businessId: number;
    active: ManagementSection;
}) {
    const entries: { id: ManagementSection; label: string; visible: boolean }[] = [
        { id: 'master', label: 'Master', visible: true },
        { id: 'businesses', label: 'Divisi', visible: true },
        { id: 'outlets', label: 'Outlet', visible: true },
        {
            id: 'team',
            label: 'Pengguna',
            visible: Boolean(can['admin.create'] || can['admin.assign'] || can['staff.create']),
        },
        {
            id: 'roles',
            label: 'Peran & izin',
            visible: Boolean(can['role.manage']),
        },
    ];

    return (
        <nav
            aria-label="Master administrasi"
            className="flex flex-wrap gap-2 rounded-xl border border-work-line bg-work-paper p-4"
        >
            {entries
                .filter((entry) => entry.visible)
                .map((entry) => (
                    <Link
                        key={entry.id}
                        href={
                            entry.id === 'roles'
                                ? '/roles'
                                : entry.id === 'team'
                                  ? `/users?business_id=${businessId}`
                                  : `/dashboard?section=${entry.id}&business_id=${businessId}`
                        }
                        aria-current={entry.id === active ? 'page' : undefined}
                        className={`rounded-lg px-3 py-2 text-sm ${entry.id === active ? 'bg-work-accent font-semibold text-work-night' : 'bg-work-mist text-work-forest hover:bg-work-line'}`}
                    >
                        {entry.label}
                    </Link>
                ))}
        </nav>
    );
}
