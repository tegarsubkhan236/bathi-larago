import StatusBadge from '../StatusBadge';
import { roleDisplayName } from '../../lib/permissions';
import type { UserEntry } from '../../types/users';

export default function UserTable({
    users,
    canEdit,
    onEdit,
}: {
    users: UserEntry[];
    canEdit: (user: UserEntry) => boolean;
    onEdit: (user: UserEntry) => void;
}) {
    if (users.length === 0) {
        return <p className="px-5 py-12 text-center text-sm text-work-muted">Tidak ada pengguna yang cocok.</p>;
    }
    return (
        <div
            role="region"
            aria-label="Daftar pengguna"
            tabIndex={0}
            className="overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-work-forest"
        >
            <table className="w-full min-w-[760px] border-collapse text-left text-sm">
                <thead className="bg-work-mist text-[11px] font-semibold tracking-[0.12em] text-work-muted uppercase">
                    <tr>
                        <th scope="col" className="px-5 py-3.5">
                            Nama
                        </th>
                        <th scope="col" className="px-5 py-3.5">
                            Peran
                        </th>
                        <th scope="col" className="px-5 py-3.5">
                            Jenis
                        </th>
                        <th scope="col" className="px-5 py-3.5">
                            Outlet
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
                    {users.map((user) => (
                        <tr key={user.id} className="transition hover:bg-work-mist">
                            <td className="px-5 py-3.5">
                                <span className="block font-semibold text-work-ink">
                                    {user.name}
                                    {user.is_self && (
                                        <span className="ml-1 text-xs font-normal text-work-muted">(Anda)</span>
                                    )}
                                </span>
                                <span className="block text-xs text-work-muted">{user.email}</span>
                            </td>
                            <td className="px-5 py-3.5">
                                {roleDisplayName({ name: user.role_id_label, slug: user.role_slug })}
                            </td>
                            <td className="px-5 py-3.5 text-work-muted">
                                {user.is_admin ? 'Admin divisi' : 'Staff outlet'}
                            </td>
                            <td className="px-5 py-3.5 text-work-muted">
                                {user.is_admin
                                    ? user.outlets.length > 0
                                        ? user.outlets.join(', ')
                                        : 'Belum ada akses outlet'
                                    : user.outlet_id_label}
                            </td>
                            <td className="px-5 py-3.5">
                                <StatusBadge active={user.is_active} />
                            </td>
                            <td className="px-5 py-3.5 text-right">
                                {canEdit(user) && (
                                    <button
                                        type="button"
                                        onClick={() => onEdit(user)}
                                        aria-label={`Ubah ${user.name}`}
                                        className="rounded-lg border border-work-line bg-white px-3 py-1.5 text-xs font-semibold text-work-forest hover:bg-work-mist focus-visible:outline-2 focus-visible:outline-work-forest"
                                    >
                                        Ubah
                                    </button>
                                )}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
