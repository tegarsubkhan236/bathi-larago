import { Link, usePage } from '@inertiajs/react';
import { outletFromUrl } from '../../../lib/workspaceScope';
import SalesTable from '../../../components/transactions/SalesTable';
import WorkspaceLayout from '../../../layouts/WorkspaceLayout';
import { saleLinkClass, salesUrl } from '../../../lib/sales';
import type { Sale } from '../../../types/transactions';
import type { Workspace } from '../../../types/workspace';

type Props = {
    workspace: Workspace;
    sales: Sale[] | null;
    page: number;
    hasNext: boolean;
};

export default function SalesHistory({ workspace, sales, page, hasNext }: Props) {
    const division = workspace.business?.id ?? 0;
    const outletId = outletFromUrl(usePage().url);
    return (
        <WorkspaceLayout workspace={workspace} title="Riwayat penjualan">
            <div className="mx-auto max-w-6xl space-y-6">
                <header>
                    <h1 className="font-[Georgia,serif] text-4xl tracking-tight">Riwayat penjualan</h1>
                    {workspace.business && <p className="mt-2 text-sm text-work-muted">{workspace.business.name}</p>}
                </header>
                <SalesTable
                    sales={sales}
                    businessId={division}
                    label="Riwayat penjualan"
                    empty={
                        workspace.business
                            ? 'Belum ada transaksi pada halaman ini.'
                            : 'Pilih divisi untuk melihat transaksi.'
                    }
                />
                {(page > 1 || hasNext) && (
                    <nav aria-label="Halaman transaksi" className="flex gap-4 text-sm">
                        {page > 1 && (
                            <Link href={salesUrl(division, page - 1, outletId)} className={saleLinkClass}>
                                Sebelumnya
                            </Link>
                        )}
                        <span>Halaman {page}</span>
                        {hasNext && (
                            <Link href={salesUrl(division, page + 1, outletId)} className={saleLinkClass}>
                                Berikutnya
                            </Link>
                        )}
                    </nav>
                )}
            </div>
        </WorkspaceLayout>
    );
}
