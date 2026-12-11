import BackLink from '../../components/BackLink';
import RoleForm from '../../components/roles/RoleForm';
import { roleDisplayName } from '../../lib/permissions';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { Grant, Permission, Role } from '../../types/roles';
import type { Workspace } from '../../types/workspace';

type Props = {
    role?: Role;
    permissions: Permission[];
    grants: Grant[];
    workspace: Workspace;
};

export default function RoleFormPage({ role, permissions, grants, workspace }: Props) {
    const title = role ? `Ubah peran ${roleDisplayName(role)}` : 'Tambah peran';
    return (
        <WorkspaceLayout workspace={workspace} active="roles" title={title}>
            <div className="mx-auto max-w-6xl space-y-6">
                <BackLink href="/roles">Kembali ke daftar peran</BackLink>
                <div>
                    <p className="text-[11px] font-bold tracking-[0.23em] text-work-forest uppercase">
                        Data master / Peran & izin
                    </p>
                    <h1 className="mt-2 font-[Georgia,serif] text-4xl tracking-tight">{title}</h1>
                </div>
                <RoleForm key={role?.id ?? 'new'} role={role} permissions={permissions} grants={grants} />
            </div>
        </WorkspaceLayout>
    );
}
