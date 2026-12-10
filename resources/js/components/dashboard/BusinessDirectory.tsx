import { Form } from '@inertiajs/react';
import type { Business } from '../../types/dashboard';
import { BusinessTable } from './DirectoryTables';
import { Field, Panel } from './AdministrationFields';
import { fieldClass, primaryButtonClass } from '../../lib/dashboardStyles';
import DashboardIcon from './DashboardIcon';

export default function BusinessDirectory({
    visibleBusinesses,
    isAdmin,
    can,
}: {
    visibleBusinesses: Business[];
    isAdmin: boolean;
    can: Record<string, boolean>;
}) {
    return (
        <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_340px]">
            <BusinessTable businesses={visibleBusinesses} isAdmin={isAdmin} />
            {can['business.create'] && (
                <Panel
                    eyebrow="Unit baru"
                    title="Tambah divisi"
                    description="Beri nama unit dan pilih jenis operasionalnya."
                >
                    <Form action="/businesses" method="post" className="space-y-4">
                        <Field label="Nama divisi" name="name" placeholder="Contoh: Bakul Kafe" required />
                        <label className="block text-xs font-semibold text-work-forest">
                            Jenis divisi
                            <select name="kind" required className={`${fieldClass} mt-1.5`}>
                                <option value="food_beverage">Makanan & minuman</option>
                                <option value="retail">Retail</option>
                            </select>
                        </label>
                        <button className={`${primaryButtonClass} w-full`}>
                            <DashboardIcon name="plus" /> Tambah divisi
                        </button>
                    </Form>
                </Panel>
            )}
        </div>
    );
}
