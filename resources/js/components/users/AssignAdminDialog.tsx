import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import Modal from '../Modal';
import { FormField } from './UserFormDialog';
import { fieldClass, primaryButtonClass, secondaryButtonClass } from '../../lib/dashboardStyles';
import type { Choice, UserEntry } from '../../types/users';

export default function AssignAdminDialog({
    open,
    onClose,
    businessId,
    businessName,
    admins,
    outlets,
}: {
    open: boolean;
    onClose: () => void;
    businessId: number;
    businessName: string;
    admins: UserEntry[];
    outlets: Choice[];
}) {
    const division = useForm({ email: '' });
    const outlet = useForm({ email: admins[0]?.email ?? '', outlet_id: '' });

    const close = () => {
        division.reset();
        division.clearErrors();
        outlet.clearErrors();
        onClose();
    };
    const assignDivision = (event: FormEvent) => {
        event.preventDefault();
        division.transform((data) => ({ ...data, business_id: businessId }));
        division.post('/admin-businesses', { preserveScroll: true, onSuccess: close });
    };
    const assignOutlet = (event: FormEvent) => {
        event.preventDefault();
        outlet.transform((data) => ({ ...data, business_id: businessId }));
        outlet.post('/admin-outlets', { preserveScroll: true, onSuccess: close });
    };

    return (
        <Modal
            open={open}
            onClose={close}
            title="Atur akses admin"
            description="Admin hanya bisa bekerja di divisi dan outlet yang ditugaskan kepadanya."
        >
            <form
                onSubmit={assignDivision}
                className="space-y-3 rounded-xl border border-work-line bg-white p-4"
                noValidate
            >
                <h3 className="text-sm font-semibold">Tambahkan admin yang sudah terdaftar ke {businessName}</h3>
                <FormField label="Email admin" error={division.errors.email}>
                    <input
                        type="email"
                        value={division.data.email}
                        onChange={(event) => division.setData('email', event.target.value)}
                        placeholder="admin@divisi.com"
                        className={fieldClass}
                    />
                </FormField>
                <div className="flex justify-end">
                    <button disabled={division.processing} className={secondaryButtonClass}>
                        Tugaskan ke divisi
                    </button>
                </div>
            </form>
            {admins.length > 0 && outlets.length > 0 && (
                <form
                    onSubmit={assignOutlet}
                    className="mt-4 space-y-3 rounded-xl border border-work-line bg-white p-4"
                    noValidate
                >
                    <h3 className="text-sm font-semibold">Beri akses outlet</h3>
                    <FormField label="Admin" error={outlet.errors.email}>
                        <select
                            value={outlet.data.email}
                            onChange={(event) => outlet.setData('email', event.target.value)}
                            className={fieldClass}
                        >
                            {admins.map((admin) => (
                                <option key={admin.id} value={admin.email}>
                                    {admin.name}
                                </option>
                            ))}
                        </select>
                    </FormField>
                    <FormField label="Outlet" error={outlet.errors.outlet_id}>
                        <select
                            value={outlet.data.outlet_id}
                            onChange={(event) => outlet.setData('outlet_id', event.target.value)}
                            className={fieldClass}
                        >
                            <option value="" disabled>
                                Pilih outlet
                            </option>
                            {outlets.map((item) => (
                                <option key={item.id} value={item.id}>
                                    {item.name}
                                </option>
                            ))}
                        </select>
                    </FormField>
                    <div className="flex justify-end">
                        <button disabled={outlet.processing} className={primaryButtonClass}>
                            Beri akses outlet
                        </button>
                    </div>
                </form>
            )}
        </Modal>
    );
}
