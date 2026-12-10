import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import { transactionFieldClass } from '../../lib/transactionStyles';
import type { StockChoice } from '../../types/transactions';

export type StockFilters = {
    outlets: StockChoice[] | null;
    locations: StockChoice[] | null;
    outletId: number;
    locationId: number;
    group: '' | 'outlet';
};

export default function StockReportFilters({
    division,
    filters,
    module,
}: {
    division: number;
    filters: StockFilters;
    module: string;
}) {
    const [outlet, setOutlet] = useState(filters.outletId);
    const [group, setGroup] = useState(filters.group);
    const locations = (filters.locations ?? []).filter((location) => !outlet || location.outletId === outlet);

    return (
        <Form
            action="/transactions"
            method="get"
            className="space-y-4 rounded-xl border border-work-line bg-work-paper p-4"
        >
            <input type="hidden" name="business_id" value={division} />
            <input type="hidden" name="module" value={module} />
            <div className={`grid gap-3 ${module === 'balances' ? 'sm:grid-cols-3' : 'sm:grid-cols-2'}`}>
                <label className="grid gap-1 text-sm font-medium">
                    Outlet
                    <select
                        name="outlet_id"
                        value={outlet}
                        onChange={(event) => setOutlet(Number(event.target.value))}
                        className={transactionFieldClass}
                    >
                        <option value={0}>Semua outlet</option>
                        {filters.outlets?.map((option) => (
                            <option key={option.id} value={option.id}>
                                {option.name}
                            </option>
                        ))}
                    </select>
                </label>
                {module === 'balances' && (
                    <label className="grid gap-1 text-sm font-medium">
                        Tampilkan saldo
                        <select
                            name="group"
                            value={group}
                            onChange={(event) => setGroup(event.target.value === 'outlet' ? 'outlet' : '')}
                            className={transactionFieldClass}
                        >
                            <option value="">Per lokasi stok</option>
                            <option value="outlet">Total per outlet</option>
                        </select>
                    </label>
                )}
                {group !== 'outlet' && (
                    <label className="grid gap-1 text-sm font-medium">
                        Lokasi stok
                        <select
                            key={outlet}
                            name="location_id"
                            defaultValue={outlet === filters.outletId ? filters.locationId : 0}
                            className={transactionFieldClass}
                        >
                            <option value={0}>Semua lokasi</option>
                            {locations.map((option) => (
                                <option key={option.id} value={option.id}>
                                    {option.name}
                                </option>
                            ))}
                        </select>
                    </label>
                )}
            </div>
            <div className="flex flex-wrap items-center gap-3">
                <button className="min-h-11 rounded-lg bg-work-accent px-4 text-sm font-semibold text-work-night hover:bg-work-accent-hover">
                    Terapkan
                </button>
                <Link
                    href={`/transactions?business_id=${division}&module=${module}`}
                    className="text-sm font-semibold text-work-forest underline"
                >
                    Reset filter
                </Link>
            </div>
        </Form>
    );
}
