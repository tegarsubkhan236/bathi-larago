import CreateRoleForm from '../../components/roles/CreateRoleForm';
import RoleSettings from '../../components/roles/RoleSettings';
import type { Role, Permission, Grant } from '../../types/roles';
import ValidationErrors from '../../components/ValidationErrors';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { Workspace } from '../../types/workspace';

type Props = {
    roles: Role[];
    permissions: Permission[];
    grants: Grant[];
    workspace: Workspace;
};

export default function RolesIndex({ roles, permissions, grants, workspace }: Props) {
    return (
        <WorkspaceLayout workspace={workspace} title="Peran & izin">
            <div className="mx-auto max-w-5xl space-y-6">
                <div>
                    <p className="text-[11px] font-bold tracking-[0.23em] text-work-forest uppercase">
                        Data master / Organisasi
                    </p>
                    <h1 className="mt-2 font-[Georgia,serif] text-4xl tracking-tight">Peran dan izin.</h1>
                </div>
                <ValidationErrors />
                <CreateRoleForm />
                {roles.map((role) => (
                    <RoleSettings key={role.id} role={role} permissions={permissions} grants={grants} />
                ))}
            </div>
        </WorkspaceLayout>
    );
}
