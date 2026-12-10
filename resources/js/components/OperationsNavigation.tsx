import { Link } from '@inertiajs/react';
import { usePage } from '@inertiajs/react';
import { salesUrl } from '../lib/sales';

const groups = [
    {
        label: 'Kasir',
        items: [
            ['Penjualan', '', 'sale.create', 'report.view'],
            ['Riwayat penjualan', 'sales', 'sale.create', 'report.view'],
            ['Pembayaran', 'payments', 'payment.capture'],
            ['Shift kasir', 'shifts', 'shift.manage'],
            ['Arus kas', 'cash', 'shift.manage'],
            ['Retur pelanggan', 'refunds', 'refund.create'],
        ],
    },
    {
        label: 'Pengadaan',
        items: [
            ['Pesanan pembelian', 'purchases', 'purchase.manage'],
            ['Penerimaan barang', 'receipts', 'receipt.manage'],
            ['Retur pemasok', 'supplier-returns', 'purchase.manage'],
        ],
    },
    {
        label: 'Persediaan',
        items: [
            ['Saldo stok', 'balances', 'stock.count'],
            ['Mutasi stok', 'movements', 'stock.count'],
            ['Transfer stok', 'transfers', 'transfer.manage'],
            ['Penerimaan transfer', 'transfer-receipts', 'transfer.manage'],
            ['Penyesuaian stok', 'adjustments', 'stock.adjust'],
        ],
    },
];

export default function OperationsNavigation({
    businessId,
    can,
}: {
    businessId: number;
    can: Record<string, boolean>;
}) {
    const page = usePage();
    const [path, query] = page.url.split('?');
    const current = path.startsWith('/transactions/sales')
        ? 'sales'
        : path === '/transactions'
          ? (new URLSearchParams(query).get('module') ?? '')
          : null;
    const href = (module: string) =>
        module === 'sales'
            ? salesUrl(businessId)
            : `/transactions?business_id=${businessId}${module ? `&module=${module}` : ''}`;
    return groups.map(({ label, items }) => {
        const allowed = items.filter(([, , ...permissions]) => permissions.some((permission) => can[permission]));
        if (!allowed.length) return null;
        return (
            <details
                key={label}
                open={allowed.some(([, module]) => current === module)}
                className="max-w-full text-sm open:w-full"
            >
                <summary className="cursor-pointer rounded-lg px-3 py-2.5 font-medium text-work-light-sage hover:bg-white/10">
                    {label}
                </summary>
                <div className="space-y-1 pb-2 pl-2">
                    {allowed.map(([name, module]) => (
                        <Link
                            key={module}
                            href={href(module)}
                            aria-current={current === module ? 'page' : undefined}
                            className={`block rounded-lg px-3 py-2 ${current === module ? 'bg-work-accent text-work-night' : 'text-work-light-sage hover:bg-white/10'}`}
                        >
                            {name}
                        </Link>
                    ))}
                </div>
            </details>
        );
    });
}
