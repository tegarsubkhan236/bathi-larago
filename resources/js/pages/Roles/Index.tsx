import { Link } from '@inertiajs/react';
import FlashMessage from '../../components/FlashMessage';
import ManagementNavigation from '../../components/ManagementNavigation';
import RoleTable from '../../components/roles/RoleTable';
import ValidationErrors from '../../components/ValidationErrors';
import { primaryButtonClass } from '../../lib/dashboardStyles';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { Grant, Permission, Role } from '../../types/roles';
import type { Workspace } from '../../types/workspace';

type Props = {
    roles: Role[];
    permissions: Permission[];
    grants: Grant[];
    workspace: Workspace;
};

export default function RolesIndex({ roles, permissions, grants, workspace }: Props) {
    return (
        <WorkspaceLayout workspace={workspace} active="roles" title="Peran & izin">
            <div className="mx-auto max-w-6xl space-y-6">
                <div>
                    <p className="text-[11px] font-bold tracking-[0.23em] text-work-forest uppercase">
                        Data master / Master
                    </p>
                    <h1 className="mt-2 font-[Georgia,serif] text-4xl tracking-tight">Peran dan izin.</h1>
                    <p className="mt-2 text-sm text-work-muted">
                        Peran menentukan apa yang boleh dilakukan setiap pengguna.
                    </p>
                </div>
                <ManagementNavigation
                    can={workspace.can}
                    businessId={workspace.business?.id ?? workspace.businesses?.[0]?.id ?? 0}
                    active="roles"
                />
                <FlashMessage />
                <ValidationErrors />
                <section className="min-w-0 overflow-hidden rounded-2xl border border-work-line bg-work-paper">
                    <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-5 sm:px-6">
                        <div className="flex items-center gap-3">
                            <h2 className="font-[Georgia,serif] text-2xl tracking-tight">Daftar peran</h2>
                            <span className="rounded-full border border-work-line bg-work-mist px-3 py-1 text-xs font-semibold text-work-forest">
                                {roles.length} peran
                            </span>
                        </div>
                        <Link href="/roles/create" className={primaryButtonClass}>
                            + Tambah peran
                        </Link>
                    </div>
                    <RoleTable roles={roles} permissions={permissions} grants={grants} />
                </section>
            </div>
        </WorkspaceLayout>
    );
}
