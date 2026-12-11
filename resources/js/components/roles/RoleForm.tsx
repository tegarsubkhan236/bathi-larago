import { Link, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import PermissionPicker from './PermissionPicker';
import { FormField } from '../users/UserFormDialog';
import { fieldClass, primaryButtonClass, secondaryButtonClass } from '../../lib/dashboardStyles';
import { roleDisplayName } from '../../lib/permissions';
import type { Grant, Permission, Role } from '../../types/roles';

export function slugify(value: string) {
    return value
        .toLowerCase()
        .normalize('NFD')
        .replace(/[̀-ͯ]/g, '')
        .replace(/[^a-z0-9]+/g, '_')
        .replace(/^_+|_+$/g, '');
}

export default function RoleForm({
    role,
    permissions,
    grants,
}: {
    role?: Role;
    permissions: Permission[];
    grants: Grant[];
}) {
    const system = Boolean(role?.is_system);
    const [slugTouched, setSlugTouched] = useState(false);
    const form = useForm({
        name: role ? roleDisplayName(role) : '',
        slug: role?.slug ?? '',
        is_active: role?.is_active ?? true,
        permission_ids: role
            ? grants.filter((grant) => grant.role_id === role.id).map((grant) => grant.permission_id)
            : [],
    });
    const errors = form.errors as Record<string, string | undefined>;

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((data) => (role && system ? { ...data, name: role.name } : data));
        if (role) form.put(`/roles/${role.id}`, { preserveScroll: true });
        else form.post('/roles', { preserveScroll: true });
    };
    const rename = (name: string) => {
        form.setData((data) => ({ ...data, name, slug: role || slugTouched ? data.slug : slugify(name) }));
    };

    return (
        <form onSubmit={submit} noValidate className="space-y-6">
            <section className="rounded-2xl border border-work-line bg-work-paper p-5 sm:p-6">
                <h2 className="font-[Georgia,serif] text-2xl tracking-tight">Identitas peran</h2>
                {system && (
                    <p className="mt-2 rounded-lg bg-work-mist px-3 py-2 text-sm text-work-forest">
                        Ini peran bawaan sistem. Nama dan statusnya tetap, tetapi izinnya bisa Anda atur.
                    </p>
                )}
                <div className="mt-4 grid gap-4 sm:grid-cols-2">
                    <FormField label="Nama peran" error={errors.name}>
                        <input
                            value={form.data.name}
                            onChange={(event) => rename(event.target.value)}
                            readOnly={system}
                            required
                            autoFocus={!role}
                            placeholder="Contoh: Supervisor outlet"
                            className={`${fieldClass} read-only:bg-work-mist`}
                        />
                    </FormField>
                    <FormField label="Kode peran" error={errors.slug}>
                        <input
                            value={form.data.slug}
                            onChange={(event) => {
                                setSlugTouched(true);
                                form.setData('slug', event.target.value);
                            }}
                            readOnly={Boolean(role)}
                            required
                            placeholder="supervisor_outlet"
                            aria-describedby="role-code-help"
                            className={`${fieldClass} font-mono read-only:bg-work-mist`}
                        />
                        <span id="role-code-help" className="mt-1 block font-normal text-work-muted">
                            {role
                                ? 'Kode tidak bisa diubah setelah peran dibuat.'
                                : 'Terisi otomatis dari nama. Huruf kecil, angka, dan garis bawah.'}
                        </span>
                    </FormField>
                </div>
                {role && !system && (
                    <label className="mt-4 flex max-w-md items-center justify-between gap-4 rounded-lg border border-work-line bg-white px-3.5 py-3 text-sm">
                        <span>
                            <span className="font-semibold">Peran aktif</span>
                            <span className="block text-xs text-work-muted">
                                Pengguna dengan peran nonaktif kehilangan semua izinnya.
                            </span>
                        </span>
                        <input
                            type="checkbox"
                            checked={form.data.is_active}
                            onChange={(event) => form.setData('is_active', event.target.checked)}
                            className="size-5 accent-work-forest"
                        />
                    </label>
                )}
            </section>
            <section className="rounded-2xl border border-work-line bg-work-paper p-5 sm:p-6">
                <h2 className="font-[Georgia,serif] text-2xl tracking-tight">Izin</h2>
                <p className="mt-1 mb-4 text-sm text-work-muted">
                    Centang apa saja yang boleh dilakukan pengguna dengan peran ini.
                </p>
                {errors.permission_ids && <p className="mb-3 text-sm text-work-error">{errors.permission_ids}</p>}
                <PermissionPicker
                    permissions={permissions}
                    selected={form.data.permission_ids}
                    onChange={(ids) => form.setData('permission_ids', ids)}
                />
            </section>
            <div className="sticky bottom-0 flex flex-wrap justify-end gap-2 rounded-xl border border-work-line bg-work-paper/95 p-3 backdrop-blur">
                <Link href="/roles" className={secondaryButtonClass}>
                    Batal
                </Link>
                <button disabled={form.processing} className={primaryButtonClass}>
                    {form.processing ? 'Menyimpan…' : role ? 'Simpan perubahan' : 'Buat peran'}
                </button>
            </div>
        </form>
    );
}
