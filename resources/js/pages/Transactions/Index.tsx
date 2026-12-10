import type { Register, StockChoice, CheckoutProduct, CheckoutOption, Sale } from '../../types/transactions';
import CheckoutEntry from '../../components/transactions/CheckoutEntry';
import DivisionLinks from '../../components/transactions/DivisionLinks';
import SalesTable from '../../components/transactions/SalesTable';
import { Link } from '@inertiajs/react';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { Workspace } from '../../types/workspace';
import { saleLinkClass, salesUrl } from '../../lib/sales';

type Props = {
    workspace: Workspace;
    sales: Sale[] | null;
    checkoutCode?: string;
    checkoutRegisters?: (Register & { outletId: number })[];
    checkoutProducts?: CheckoutProduct[];
    checkoutOptions?: CheckoutOption[];
    checkoutLocations?: StockChoice[];
};

export default function Transactions({
    workspace,
    sales,
    checkoutCode = '',
    checkoutRegisters,
    checkoutProducts = [],
    checkoutOptions = [],
    checkoutLocations = [],
}: Props) {
    const division = workspace.business?.id ?? 0;
    return (
        <WorkspaceLayout workspace={workspace} active="transactions" title="Penjualan">
            <div className="mx-auto max-w-6xl space-y-6">
                <header>
                    <h1 className="font-[Georgia,serif] text-4xl tracking-tight">Penjualan</h1>
                    {workspace.business && <p className="mt-2 text-sm text-work-muted">{workspace.business.name}</p>}
                </header>
                <DivisionLinks workspace={workspace} href={(id) => `/transactions?business_id=${id}`} />
                {workspace.business && checkoutRegisters && (
                    <CheckoutEntry
                        canManageShift={Boolean(workspace.can['shift.manage'])}
                        key={workspace.business.id}
                        division={workspace.business.id}
                        retail={workspace.business.kind === 'retail'}
                        registers={checkoutRegisters}
                        code={checkoutCode}
                        products={checkoutProducts}
                        options={checkoutOptions}
                        locations={checkoutLocations}
                    />
                )}
                <section aria-labelledby="penjualan-terbaru" className="space-y-3">
                    <div className="flex flex-wrap items-baseline justify-between gap-3">
                        <h2 id="penjualan-terbaru" className="text-xl font-semibold">
                            Penjualan terbaru
                        </h2>
                        {division > 0 && !!sales?.length && (
                            <Link href={salesUrl(division)} className={`${saleLinkClass} text-sm`}>
                                Lihat semua riwayat penjualan
                            </Link>
                        )}
                    </div>
                    <SalesTable
                        sales={sales}
                        businessId={division}
                        label="Penjualan terbaru"
                        empty={workspace.business ? 'Belum ada penjualan.' : 'Pilih divisi untuk melihat penjualan.'}
                    />
                </section>
            </div>
        </WorkspaceLayout>
    );
}
