import { Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import FlashMessage from '../../components/FlashMessage';
import ManagementNavigation from '../../components/ManagementNavigation';
import ValidationErrors from '../../components/ValidationErrors';
import AssignAdminDialog from '../../components/users/AssignAdminDialog';
import UserFormDialog from '../../components/users/UserFormDialog';
import UserTable from '../../components/users/UserTable';
import { primaryButtonClass, secondaryButtonClass, fieldClass } from '../../lib/dashboardStyles';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { Choice, UserEntry } from '../../types/users';
import type { Workspace } from '../../types/workspace';

type Props = {
    workspace: Workspace;
    users: UserEntry[];
    outlets: Choice[];
    adminRoles: Choice[];
    staffRoles: Choice[];
};

type Dialog = { mode: 'create' } | { mode: 'edit'; user: UserEntry } | { mode: 'assign' } | null;

export default function UsersIndex({ workspace, users, outlets, adminRoles, staffRoles }: Props) {
    const { can, business } = workspace;
    const businesses = workspace.businesses ?? [];
    const [dialog, setDialog] = useState<Dialog>(null);
    const [search, setSearch] = useState('');
    const allowedKinds = [
        ...(can['admin.create'] ? ['admin' as const] : []),
        ...(can['staff.create'] ? ['staff' as const] : []),
    ];
    const divisionStaffRoles = staffRoles.filter((role) =>
        business?.kind === 'retail' ? role.slug !== 'service' && role.slug !== 'kitchen' : role.slug !== 'sales',
    );
    const visible = useMemo(() => {
        const term = search.trim().toLowerCase();
        if (!term) return users;
        return users.filter((user) =>
            [user.name, user.email, user.role_id_label, user.outlet_id_label, ...user.outlets].some((value) =>
                value.toLowerCase().includes(term),
            ),
        );
    }, [users, search]);
    const canEdit = (user: UserEntry) =>
        !user.is_self && (user.is_admin ? Boolean(can['admin.create']) : Boolean(can['staff.create']));
    const close = () => setDialog(null);

    return (
        <WorkspaceLayout workspace={workspace} active="master" title="Pengguna">
            <div className="flex flex-wrap items-end justify-between gap-5">
                <div>
                    <p className="mb-2 text-[11px] font-bold tracking-[0.23em] text-work-forest uppercase">
                        Data master / Master
                    </p>
                    <h1 className="font-[Georgia,serif] text-4xl leading-tight tracking-[-0.045em] text-work-ink sm:text-5xl">
                        Pengguna
                    </h1>
                    <p className="mt-2 text-sm text-work-muted">
                        {business
                            ? `Kelola akun, peran, dan outlet anggota ${business.name}.`
                            : 'Pilih unit divisi untuk melihat penggunanya.'}
                    </p>
                </div>
                {businesses.length > 0 && (
                    <div className="flex max-w-full items-center gap-2 overflow-x-auto rounded-xl border border-work-line bg-work-paper p-1.5">
                        {businesses.map((item) => (
                            <Link
                                key={item.id}
                                href={`/users?business_id=${item.id}`}
                                aria-current={business?.id === item.id ? 'page' : undefined}
                                className={`whitespace-nowrap rounded-lg px-3 py-2 text-xs font-semibold transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-forest ${business?.id === item.id ? 'bg-work-night-soft text-white' : 'text-work-forest hover:bg-work-mist'}`}
                            >
                                {item.name}
                            </Link>
                        ))}
                    </div>
                )}
            </div>

            <ManagementNavigation can={can} businessId={business?.id ?? businesses[0]?.id ?? 0} active="team" />
            <FlashMessage />
            {!dialog && <ValidationErrors dashboard />}

            {business ? (
                <section className="min-w-0 overflow-hidden rounded-2xl border border-work-line bg-work-paper">
                    <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-5 sm:px-6">
                        <div className="flex items-center gap-3">
                            <h2 className="font-[Georgia,serif] text-2xl tracking-tight text-work-ink">
                                Daftar pengguna
                            </h2>
                            <span className="rounded-full border border-work-line bg-work-mist px-3 py-1 text-xs font-semibold text-work-forest">
                                {users.length} terdaftar
                            </span>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            <input
                                type="search"
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                                placeholder="Cari nama, email, peran…"
                                aria-label="Cari pengguna"
                                className={`${fieldClass} w-56`}
                            />
                            {can['admin.assign'] && (
                                <button
                                    type="button"
                                    onClick={() => setDialog({ mode: 'assign' })}
                                    className={secondaryButtonClass}
                                >
                                    Atur akses admin
                                </button>
                            )}
                            {allowedKinds.length > 0 && (
                                <button
                                    type="button"
                                    onClick={() => setDialog({ mode: 'create' })}
                                    className={primaryButtonClass}
                                >
                                    + Tambah pengguna
                                </button>
                            )}
                        </div>
                    </div>
                    <UserTable users={visible} canEdit={canEdit} onEdit={(user) => setDialog({ mode: 'edit', user })} />
                </section>
            ) : (
                <p className="rounded-2xl border border-dashed border-work-line bg-work-paper px-6 py-10 text-sm text-work-muted">
                    Pilih unit divisi di atas untuk mengelola penggunanya.
                </p>
            )}

            {business && dialog?.mode === 'create' && (
                <UserFormDialog
                    open
                    onClose={close}
                    businessId={business.id}
                    allowedKinds={allowedKinds}
                    adminRoles={adminRoles}
                    staffRoles={divisionStaffRoles}
                    outlets={outlets}
                />
            )}
            {business && dialog?.mode === 'edit' && (
                <UserFormDialog
                    key={dialog.user.id}
                    open
                    onClose={close}
                    businessId={business.id}
                    user={dialog.user}
                    allowedKinds={allowedKinds}
                    adminRoles={adminRoles}
                    staffRoles={divisionStaffRoles}
                    outlets={outlets}
                />
            )}
            {business && dialog?.mode === 'assign' && (
                <AssignAdminDialog
                    open
                    onClose={close}
                    businessId={business.id}
                    businessName={business.name}
                    admins={users.filter((user) => user.is_admin)}
                    outlets={outlets}
                />
            )}
        </WorkspaceLayout>
    );
}
