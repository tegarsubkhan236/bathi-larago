import { Link } from '@inertiajs/react';
import { masterGroupOf, masterGroups, masterLabel } from '../../lib/masterGroups';
import type { Workspace } from '../../types/workspace';

type Props = Pick<Workspace, 'can' | 'role'> & {
    businesses: NonNullable<Workspace['businesses']>;
    selected?: { businessId: number; table: string };
};

export default function MasterMappingNavigation({ businesses, can, role, selected }: Props) {
    const canManageCatalog = role === 'super_admin';
    const tablesFor = (kind: NonNullable<Workspace['business']>['kind']) =>
        masterGroups[masterGroupOf(kind)].filter(
            (table) =>
                canManageCatalog ||
                (table === 'ms_stock_locations' && can['stock.adjust']) ||
                (table === 'ms_cash_registers' && can['cash_register.manage']),
        );

    if (businesses.length === 0 || tablesFor(businesses[0].kind).length === 0) {
        return (
            <p className="rounded-xl border border-work-line bg-work-paper p-5 text-sm text-work-muted">
                Belum ada data master divisi yang dapat diakses dengan akun ini.
            </p>
        );
    }

    return (
        <nav
            aria-labelledby="master-mapping-title"
            className="space-y-4 rounded-xl border border-work-line bg-work-paper p-5"
        >
            <h2 id="master-mapping-title" className="text-xl font-semibold">
                Katalog divisi
            </h2>
            <ul className="grid gap-3 md:grid-cols-2">
                {businesses.map((business) => {
                    const query = `business_id=${business.id}&kind=${business.kind}`;
                    return (
                        <li key={business.id} className="space-y-3 rounded-lg border border-work-line p-4">
                            <h3 className="font-semibold">{business.name}</h3>
                            <ul className="flex flex-wrap gap-2">
                                {tablesFor(business.kind).map((table) => {
                                    const active = selected?.businessId === business.id && selected.table === table;
                                    return (
                                        <li key={table}>
                                            <Link
                                                href={`/master/${table}?${query}#data-master-divisi`}
                                                aria-current={active ? 'page' : undefined}
                                                className={`inline-flex min-h-11 items-center rounded-lg px-3 text-sm font-semibold ${active ? 'bg-work-accent text-work-night' : 'bg-work-mist text-work-forest hover:bg-work-line'}`}
                                            >
                                                {masterLabel(table)}
                                            </Link>
                                        </li>
                                    );
                                })}
                            </ul>
                        </li>
                    );
                })}
            </ul>
        </nav>
    );
}
