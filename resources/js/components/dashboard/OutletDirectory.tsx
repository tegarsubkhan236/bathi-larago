import { Form } from '@inertiajs/react';
import type { Business, Outlet } from '../../types/dashboard';
import { OutletTable } from './DirectoryTables';
import { Field, Panel, EmptyContext } from './AdministrationFields';
import { primaryButtonClass } from '../../lib/dashboardStyles';
import DashboardIcon from './DashboardIcon';

export default function OutletDirectory({
    business,
    visibleBusinesses,
    visibleOutlets,
    can,
}: {
    business?: Business;
    visibleBusinesses: Business[];
    visibleOutlets: Outlet[];
    can: Record<string, boolean>;
}) {
    return (
        <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_340px]">
            {business ? (
                <OutletTable outlets={visibleOutlets} businessName={business.name} />
            ) : (
                <EmptyContext businesses={visibleBusinesses} />
            )}
            {business && can['outlet.create'] && (
                <Panel
                    eyebrow="Cabang baru"
                    title="Tambah outlet"
                    description={`Outlet akan berada di bawah ${business.name}.`}
                >
                    <Form action="/outlets" method="post" className="space-y-4">
                        <input type="hidden" name="business_id" value={business.id} />
                        <Field label="Nama outlet" name="name" placeholder="Contoh: Cabang Sudirman" required />
                        <button className={`${primaryButtonClass} w-full`}>
                            <DashboardIcon name="plus" /> Tambah outlet
                        </button>
                    </Form>
                </Panel>
            )}
        </div>
    );
}
