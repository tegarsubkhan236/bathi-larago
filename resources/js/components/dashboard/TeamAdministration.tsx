import { Form } from '@inertiajs/react';
import type { Business, Outlet, Role } from '../../types/dashboard';
import { Field, Panel, EmptyContext, SelectRole, SelectOutlet } from './AdministrationFields';
import { primaryButtonClass, secondaryButtonClass } from '../../lib/dashboardStyles';
import DashboardIcon from './DashboardIcon';

export default function TeamAdministration({
    business,
    visibleBusinesses,
    visibleOutlets,
    can,
    adminRoles,
    staffRoles,
}: {
    business?: Business;
    visibleBusinesses: Business[];
    visibleOutlets: Outlet[];
    can: Record<string, boolean>;
    adminRoles: Role[];
    staffRoles: Role[];
}) {
    return business ? (
        <div className="grid gap-5 xl:grid-cols-2">
            {can['admin.create'] && (
                <Panel
                    eyebrow="Akses pengelola"
                    title="Tambah admin"
                    description="Buat akun admin baru untuk unit divisi ini."
                >
                    <Form action="/admins" method="post" className="space-y-4">
                        <input type="hidden" name="business_id" value={business.id} />
                        <Field label="Nama lengkap" name="name" placeholder="Nama admin" required />
                        <Field label="Email" name="email" type="email" placeholder="nama@divisi.com" required />
                        <SelectRole roles={adminRoles} label="Peran admin" />
                        <button className={primaryButtonClass}>
                            Tambah admin <DashboardIcon name="arrow" />
                        </button>
                    </Form>
                </Panel>
            )}
            {can['staff.create'] && (
                <Panel
                    eyebrow="Akses operasional"
                    title="Tambah staff"
                    description="Tempatkan anggota baru pada outlet dan peran yang sesuai."
                >
                    <Form action="/staff" method="post" className="space-y-4">
                        <input type="hidden" name="business_id" value={business.id} />
                        <Field label="Nama lengkap" name="name" placeholder="Nama staff" required />
                        <Field label="Email" name="email" type="email" placeholder="nama@divisi.com" required />
                        <SelectOutlet outlets={visibleOutlets} />
                        <SelectRole
                            roles={staffRoles.filter((item) =>
                                business.kind === 'retail'
                                    ? item.slug !== 'service' && item.slug !== 'kitchen'
                                    : item.slug !== 'sales',
                            )}
                            label="Peran staff"
                        />
                        <button className={primaryButtonClass}>
                            Tambah staff <DashboardIcon name="arrow" />
                        </button>
                    </Form>
                </Panel>
            )}
            {can['admin.assign'] && (
                <>
                    <Panel
                        eyebrow="Akun yang sudah ada"
                        title="Tugaskan ke divisi"
                        description="Hubungkan admin yang sudah terdaftar dengan unit ini."
                    >
                        <Form action="/admin-businesses" method="post" className="space-y-4">
                            <input type="hidden" name="business_id" value={business.id} />
                            <Field
                                label="Email admin"
                                name="email"
                                type="email"
                                placeholder="admin@divisi.com"
                                required
                            />
                            <button className={secondaryButtonClass}>
                                Tugaskan admin <DashboardIcon name="arrow" />
                            </button>
                        </Form>
                    </Panel>
                    <Panel
                        eyebrow="Cakupan outlet"
                        title="Tugaskan ke outlet"
                        description="Pilih outlet yang boleh diakses admin tersebut."
                    >
                        <Form action="/admin-outlets" method="post" className="space-y-4">
                            <input type="hidden" name="business_id" value={business.id} />
                            <Field
                                label="Email admin"
                                name="email"
                                type="email"
                                placeholder="admin@divisi.com"
                                required
                            />
                            <SelectOutlet outlets={visibleOutlets} />
                            <button className={secondaryButtonClass}>
                                Tugaskan outlet <DashboardIcon name="arrow" />
                            </button>
                        </Form>
                    </Panel>
                </>
            )}
        </div>
    ) : (
        <EmptyContext businesses={visibleBusinesses} />
    );
}
