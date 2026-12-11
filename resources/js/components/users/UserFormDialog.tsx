import { useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import Modal from '../Modal';
import { fieldClass, primaryButtonClass, secondaryButtonClass } from '../../lib/dashboardStyles';
import { roleDisplayName } from '../../lib/permissions';
import type { Choice, UserEntry } from '../../types/users';

type Kind = 'admin' | 'staff';

export default function UserFormDialog({
    open,
    onClose,
    businessId,
    user,
    allowedKinds,
    adminRoles,
    staffRoles,
    outlets,
}: {
    open: boolean;
    onClose: () => void;
    businessId: number;
    user?: UserEntry;
    allowedKinds: Kind[];
    adminRoles: Choice[];
    staffRoles: Choice[];
    outlets: Choice[];
}) {
    const editing = Boolean(user);
    const form = useForm({
        kind: (user ? (user.is_admin ? 'admin' : 'staff') : (allowedKinds[0] ?? 'staff')) as Kind,
        name: user?.name ?? '',
        email: user?.email ?? '',
        role_id: user ? String(user.role_id) : '',
        outlet_id: user?.outlet_id ? String(user.outlet_id) : outlets.length === 1 ? String(outlets[0].id) : '',
        is_active: user?.is_active ?? true,
    });
    const kind = form.data.kind;
    const roles = kind === 'admin' ? adminRoles : staffRoles;

    const close = () => {
        form.clearErrors();
        onClose();
    };
    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((data) => ({ ...data, business_id: businessId }));
        const options = { preserveScroll: true, onSuccess: close };
        if (user) form.put(`/users/${user.id}`, options);
        else form.post(kind === 'admin' ? '/admins' : '/staff', options);
    };
    const chooseKind = (next: Kind) => {
        form.setData((data) => ({ ...data, kind: next, role_id: '' }));
    };

    return (
        <Modal
            open={open}
            onClose={close}
            title={editing ? `Ubah ${user?.name}` : 'Tambah pengguna'}
            description={
                editing
                    ? 'Perubahan peran dan status berlaku pada permintaan berikutnya pengguna ini.'
                    : 'Pengguna baru masuk memakai kode sekali pakai yang dikirim ke emailnya.'
            }
        >
            <form onSubmit={submit} className="space-y-4" noValidate>
                {!editing && allowedKinds.length > 1 && (
                    <fieldset>
                        <legend className="text-xs font-semibold text-work-forest">Jenis akun</legend>
                        <div className="mt-1.5 grid grid-cols-2 gap-2">
                            {allowedKinds.map((option) => (
                                <label
                                    key={option}
                                    className={`cursor-pointer rounded-lg border px-3 py-2.5 text-sm has-focus-visible:outline-2 has-focus-visible:outline-work-forest ${kind === option ? 'border-work-forest bg-work-mist font-semibold' : 'border-work-line bg-white'}`}
                                >
                                    <input
                                        type="radio"
                                        name="kind"
                                        value={option}
                                        checked={kind === option}
                                        onChange={() => chooseKind(option)}
                                        className="sr-only"
                                    />
                                    {option === 'admin' ? 'Admin divisi' : 'Staff outlet'}
                                    <span className="block text-xs font-normal text-work-muted">
                                        {option === 'admin' ? 'Mengelola data divisi ini' : 'Bekerja di satu outlet'}
                                    </span>
                                </label>
                            ))}
                        </div>
                    </fieldset>
                )}
                <FormField label="Nama lengkap" error={form.errors.name}>
                    <input
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                        required
                        autoFocus
                        placeholder="Contoh: Siti Rahma"
                        className={fieldClass}
                    />
                </FormField>
                <FormField label="Email" error={form.errors.email}>
                    <input
                        type="email"
                        value={form.data.email}
                        onChange={(event) => form.setData('email', event.target.value)}
                        required
                        placeholder="nama@divisi.com"
                        className={fieldClass}
                    />
                </FormField>
                {kind === 'staff' && (
                    <FormField label="Outlet" error={form.errors.outlet_id}>
                        <select
                            value={form.data.outlet_id}
                            onChange={(event) => form.setData('outlet_id', event.target.value)}
                            required
                            className={fieldClass}
                        >
                            <option value="" disabled>
                                Pilih outlet
                            </option>
                            {outlets.map((outlet) => (
                                <option key={outlet.id} value={outlet.id}>
                                    {outlet.name}
                                </option>
                            ))}
                        </select>
                    </FormField>
                )}
                <FormField label="Peran" error={form.errors.role_id}>
                    <select
                        value={form.data.role_id}
                        onChange={(event) => form.setData('role_id', event.target.value)}
                        required
                        className={fieldClass}
                    >
                        <option value="" disabled>
                            Pilih peran
                        </option>
                        {roles.map((role) => (
                            <option key={role.id} value={role.id}>
                                {roleDisplayName(role)}
                            </option>
                        ))}
                    </select>
                </FormField>
                {editing && (
                    <label className="flex items-center justify-between gap-4 rounded-lg border border-work-line bg-white px-3.5 py-3 text-sm">
                        <span>
                            <span className="font-semibold">Akun aktif</span>
                            <span className="block text-xs text-work-muted">
                                Akun nonaktif tidak bisa masuk ke Bathi.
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
                <div className="flex flex-wrap justify-end gap-2 pt-2">
                    <button type="button" onClick={close} className={secondaryButtonClass}>
                        Batal
                    </button>
                    <button disabled={form.processing} className={primaryButtonClass}>
                        {form.processing ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Tambah pengguna'}
                    </button>
                </div>
            </form>
        </Modal>
    );
}

export function FormField({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="block text-xs font-semibold text-work-forest">
            {label}
            <span className="mt-1.5 block">{children}</span>
            {error && <span className="mt-1 block text-xs font-medium text-work-error">{error}</span>}
        </label>
    );
}
