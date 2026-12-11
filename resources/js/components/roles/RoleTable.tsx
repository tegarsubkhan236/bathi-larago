import { Link } from '@inertiajs/react';
import StatusBadge from '../StatusBadge';
import { roleDisplayName } from '../../lib/permissions';
import type { Grant, Permission, Role } from '../../types/roles';

export default function RoleTable({
    roles,
    permissions,
    grants,
}: {
    roles: Role[];
    permissions: Permission[];
    grants: Grant[];
}) {
    const counts = new Map<number, number>();
    grants.forEach((grant) => counts.set(grant.role_id, (counts.get(grant.role_id) ?? 0) + 1));
    return (
        <div
            role="region"
            aria-label="Daftar peran"
            tabIndex={0}
            className="overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-work-forest"
        >
            <table className="w-full min-w-[640px] border-collapse text-left text-sm">
                <thead className="bg-work-mist text-[11px] font-semibold tracking-[0.12em] text-work-muted uppercase">
                    <tr>
                        <th scope="col" className="px-5 py-3.5">
                            Peran
                        </th>
                        <th scope="col" className="px-5 py-3.5">
                            Jenis
                        </th>
                        <th scope="col" className="px-5 py-3.5 text-right">
                            Izin
                        </th>
                        <th scope="col" className="px-5 py-3.5">
                            Status
                        </th>
                        <th scope="col" className="px-5 py-3.5 text-right">
                            <span className="sr-only">Aksi</span>
                        </th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-work-line-light">
                    {roles.map((role) => {
                        const superAdmin = role.slug === 'super_admin';
                        return (
                            <tr key={role.id} className="transition hover:bg-work-mist">
                                <td className="px-5 py-3.5">
                                    <span className="block font-semibold text-work-ink">{roleDisplayName(role)}</span>
                                    <code className="text-xs text-work-muted">{role.slug}</code>
                                </td>
                                <td className="px-5 py-3.5 text-work-muted">
                                    {role.is_system ? 'Bawaan sistem' : 'Kustom'}
                                </td>
                                <td className="px-5 py-3.5 text-right tabular-nums">
                                    {superAdmin ? 'Semua' : `${counts.get(role.id) ?? 0} / ${permissions.length}`}
                                </td>
                                <td className="px-5 py-3.5">
                                    <StatusBadge active={role.is_active} />
                                </td>
                                <td className="px-5 py-3.5 text-right">
                                    {superAdmin ? (
                                        <span className="text-xs text-work-muted">Tidak dapat diubah</span>
                                    ) : (
                                        <Link
                                            href={`/roles/${role.id}/edit`}
                                            aria-label={`Ubah ${roleDisplayName(role)}`}
                                            className="rounded-lg border border-work-line bg-white px-3 py-1.5 text-xs font-semibold text-work-forest hover:bg-work-mist focus-visible:outline-2 focus-visible:outline-work-forest"
                                        >
                                            Ubah
                                        </Link>
                                    )}
                                </td>
                            </tr>
                        );
                    })}
                </tbody>
            </table>
        </div>
    );
}
