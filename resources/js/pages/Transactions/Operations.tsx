import OperationTable from '../../components/transactions/OperationTable';
import type {
    OperationColumn,
    OperationRow,
    Register,
    StockChoice,
    StockRecord,
    ReceiptLine,
    ReturnTask,
} from '../../types/transactions';
import ReturnTasks from '../../components/transactions/ReturnTasks';
import ReturnEntry from '../../components/transactions/ReturnEntry';
import TransferEntry from '../../components/transactions/TransferEntry';
import Procurement from '../../components/transactions/Procurement';
import StockCount from '../../components/transactions/StockCount';
import CashEntry from '../../components/transactions/CashEntry';
import { Link } from '@inertiajs/react';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { Workspace } from '../../types/workspace';
import StockReportFilters, { type StockFilters } from '../../components/transactions/StockReportFilters';
import StockBalanceTable from '../../components/transactions/StockBalanceTable';
import StockMovementTable from '../../components/transactions/StockMovementTable';

type Props = {
    workspace: Workspace;
    title: string;
    module: string;
    columns?: OperationColumn[];
    rows: OperationRow[] | StockRecord[] | null;
    page: number;
    hasNext: boolean;
    registers?: Register[];
    stockLocations?: StockChoice[];
    stockItems?: StockChoice[];
    suppliers?: StockChoice[];
    purchaseOutlets?: StockChoice[];
    receiptLines?: ReceiptLine[];
    returnLines?: ReceiptLine[];
    returnTasks?: ReturnTask[];
    stockFilters?: StockFilters;
};

export default function Operations({
    workspace,
    title,
    module,
    columns = [],
    rows,
    page,
    hasNext,
    registers = [],
    stockLocations = [],
    stockItems = [],
    suppliers = [],
    purchaseOutlets = [],
    receiptLines = [],
    returnLines = [],
    returnTasks = [],
    stockFilters,
}: Props) {
    const division = workspace.business?.id ?? 0;
    const url = (businessId: number, nextPage?: number) => {
        const params = new URLSearchParams({
            business_id: String(businessId),
            module,
        });
        if (nextPage !== undefined) {
            params.set('page', String(nextPage));
            if (stockFilters?.outletId) params.set('outlet_id', String(stockFilters.outletId));
            if (stockFilters?.locationId) params.set('location_id', String(stockFilters.locationId));
            if (stockFilters?.group) params.set('group', stockFilters.group);
        }
        return `/transactions?${params}`;
    };
    const related = {
        purchases: {
            module: 'receipts',
            label: 'Lanjut ke penerimaan barang',
            permission: 'receipt.manage',
        },
        receipts: {
            module: 'purchases',
            label: 'Lihat pesanan pembelian',
            permission: 'purchase.manage',
        },
        transfers: {
            module: 'transfer-receipts',
            label: 'Lanjut ke penerimaan transfer',
            permission: 'transfer.manage',
        },
        'transfer-receipts': {
            module: 'transfers',
            label: 'Lihat transfer stok',
            permission: 'transfer.manage',
        },
        shifts: { module: '', label: 'Buka penjualan', permission: 'sale.create' },
        cash: {
            module: 'shifts',
            label: 'Kelola shift kasir',
            permission: 'shift.manage',
        },
    }[module];
    return (
        <WorkspaceLayout workspace={workspace} active="transactions" title={title}>
            <div className="mx-auto max-w-6xl space-y-5">
                <header>
                    <h1 className="font-[Georgia,serif] text-4xl tracking-tight">{title}</h1>
                    {workspace.business && <p className="mt-2 text-sm text-work-muted">{workspace.business.name}</p>}
                </header>
                {!!workspace.businesses?.length && (
                    <nav aria-label="Divisi transaksi" className="flex flex-wrap gap-2">
                        {workspace.businesses.map((business) => (
                            <Link
                                key={business.id}
                                href={url(business.id)}
                                aria-current={division === business.id ? 'page' : undefined}
                                className={`rounded-lg border border-work-line px-4 py-2 text-sm font-semibold ${division === business.id ? 'bg-work-accent' : 'bg-work-paper'}`}
                            >
                                {business.name}
                            </Link>
                        ))}
                    </nav>
                )}
                {division > 0 && related && workspace.can[related.permission] && (
                    <Link
                        href={`/transactions?business_id=${division}${related.module ? `&module=${related.module}` : ''}`}
                        className="inline-flex min-h-11 items-center rounded-lg border border-work-line bg-work-paper px-3 text-sm font-semibold text-work-forest underline"
                    >
                        {related.label}
                    </Link>
                )}
                {division > 0 && (module === 'shifts' || module === 'cash') && (
                    <CashEntry
                        key={module + division}
                        division={division}
                        registers={
                            module === 'cash' ? registers.filter((register) => register.shiftId != null) : registers
                        }
                        movement={module === 'cash'}
                    />
                )}
                {division > 0 && module === 'adjustments' && (
                    <StockCount key={division} division={division} locations={stockLocations} items={stockItems} />
                )}
                {division > 0 && (module === 'purchases' || module === 'receipts') && (
                    <Procurement
                        key={module + division}
                        division={division}
                        receiving={module === 'receipts'}
                        outlets={purchaseOutlets}
                        suppliers={suppliers}
                        items={stockItems}
                        locations={stockLocations}
                        lines={receiptLines}
                    />
                )}
                {division > 0 && (module === 'transfers' || module === 'transfer-receipts') && (
                    <TransferEntry
                        key={module + division}
                        division={division}
                        receiving={module === 'transfer-receipts'}
                        locations={stockLocations}
                        items={stockItems}
                        lines={receiptLines}
                    />
                )}
                {division > 0 && (module === 'refunds' || module === 'supplier-returns') && (
                    <ReturnEntry
                        key={module + division}
                        division={division}
                        supplier={module === 'supplier-returns'}
                        locations={stockLocations}
                        lines={returnLines}
                    />
                )}
                {division > 0 && (returnTasks?.length ?? 0) > 0 && (
                    <ReturnTasks division={division} module={module} tasks={returnTasks} registers={registers} />
                )}
                {stockFilters && division > 0 && (
                    <StockReportFilters
                        key={`${division}:${stockFilters.outletId}:${stockFilters.locationId}:${stockFilters.group}`}
                        division={division}
                        filters={stockFilters}
                        module={module}
                    />
                )}
                {module === 'balances' ? (
                    <StockBalanceTable
                        rows={rows as StockRecord[] | null}
                        byOutlet={stockFilters?.group === 'outlet'}
                        hasDivision={division > 0}
                    />
                ) : module === 'movements' ? (
                    <StockMovementTable rows={rows as StockRecord[] | null} hasDivision={division > 0} />
                ) : (
                    <OperationTable
                        title={title}
                        columns={columns}
                        rows={rows as OperationRow[] | null}
                        hasDivision={division > 0}
                    />
                )}
                {(page > 1 || hasNext) && (
                    <nav aria-label="Halaman catatan" className="flex gap-4 text-sm">
                        {page > 1 && (
                            <Link href={url(division, page - 1)} className="underline">
                                Sebelumnya
                            </Link>
                        )}
                        <span>Halaman {page}</span>
                        {hasNext && (
                            <Link href={url(division, page + 1)} className="underline">
                                Berikutnya
                            </Link>
                        )}
                    </nav>
                )}
            </div>
        </WorkspaceLayout>
    );
}
