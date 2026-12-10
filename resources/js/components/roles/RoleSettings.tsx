import { Form } from '@inertiajs/react';
import type { Role, Permission, Grant } from '../../types/roles';

export default function RoleSettings({
    role,
    permissions,
    grants,
}: {
    role: Role;
    permissions: Permission[];
    grants: Grant[];
}) {
    return (
        <section className="rounded-2xl border border-work-line bg-work-paper p-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h2 className="font-[Georgia,serif] text-2xl">{role.name}</h2>
                    <p className="text-sm text-work-muted">
                        {role.slug}
                        {!role.is_active && ' · Nonaktif'}
                    </p>
                </div>
                {!role.is_system && (
                    <Form
                        action={`/roles/${role.id}`}
                        method="put"
                        disableWhileProcessing
                        className="flex flex-wrap gap-2"
                    >
                        <input
                            name="name"
                            defaultValue={role.name}
                            required
                            aria-label={`Nama ${role.name}`}
                            className="min-h-10 rounded-lg border border-work-line bg-white p-2 focus-visible:outline-2 focus-visible:outline-work-forest"
                        />
                        <select
                            name="is_active"
                            defaultValue={role.is_active ? 'true' : 'false'}
                            aria-label={`Status ${role.name}`}
                            className="min-h-10 rounded-lg border border-work-line bg-white p-2 focus-visible:outline-2 focus-visible:outline-work-forest"
                        >
                            <option value="true">Aktif</option>
                            <option value="false">Nonaktif</option>
                        </select>
                        <button className="rounded-lg border border-work-forest px-3 py-2 font-semibold text-work-forest hover:bg-work-mist focus-visible:outline-2 focus-visible:outline-work-forest">
                            Simpan
                        </button>
                    </Form>
                )}
            </div>
            {role.slug !== 'super_admin' && (
                <div className="mt-4 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                    {permissions.map((permission) => {
                        const enabled = grants.some(
                            (grant) => grant.role_id === role.id && grant.permission_id === permission.id,
                        );
                        return (
                            <Form
                                key={permission.id}
                                action={`/roles/${role.id}/permissions`}
                                method="post"
                                disableWhileProcessing
                            >
                                <input type="hidden" name="permission_id" value={permission.id} />
                                <input type="hidden" name="enabled" value={enabled ? 'false' : 'true'} />
                                <button
                                    className={`w-full rounded-lg border p-2 text-left text-sm focus-visible:outline-2 focus-visible:outline-work-forest ${enabled ? 'border-work-forest bg-work-mist text-work-ink' : 'border-work-line bg-white text-work-muted'}`}
                                    aria-label={`${enabled ? 'Cabut' : 'Berikan'} izin ${permission.slug} untuk ${role.name}`}
                                >
                                    {enabled ? '✓ ' : '+ '}
                                    {permission.slug}
                                </button>
                            </Form>
                        );
                    })}
                </div>
            )}
        </section>
    );
}
