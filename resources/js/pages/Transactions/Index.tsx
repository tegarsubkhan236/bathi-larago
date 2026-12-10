import type { Register, StockChoice, CheckoutProduct, CheckoutOption } from '../../types/transactions';
import CheckoutEntry from '../../components/transactions/CheckoutEntry';
import { Link } from '@inertiajs/react';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { Workspace } from '../../types/workspace';

type Sale = {
    id: number;
    code: string;
    invoice: string | null;
    outlet: string;
    channel: string;
    ordered: string;
    status: string;
    total: string;
};
type Line = {
    name: string;
    variant: string | null;
    quantity: string;
    unitPrice: string;
    extras: string | null;
    total: string;
};
type Payment = { method: string; amount: string };
type Props = {
    workspace: Workspace;
    sales: Sale[] | null;
    page: number;
    hasNext: boolean;
    checkoutCode?: string;
    checkoutRegisters?: (Register & { outletId: number })[];
    checkoutProducts?: CheckoutProduct[];
    checkoutOptions?: CheckoutOption[];
    checkoutLocations?: StockChoice[];
    selected?: Sale;
    lines?: Line[] | null;
    payments?: Payment[] | null;
};

const currency = new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 2,
    minimumFractionDigits: 0,
});
const quantity = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 4 });
const rupiah = (amount: string) => currency.format(Number(amount));
const statuses: Record<string, string> = {
    COMPLETED: 'Selesai',
    DRAFT: 'Draf',
    VOID: 'Dibatalkan',
};
const channels: Record<string, string> = {
    WALK_IN: 'Pembelian langsung',
    DINE_IN: 'Makan di tempat',
    TAKEAWAY: 'Bawa pulang',
    DELIVERY: 'Pengantaran',
};
const methods: Record<string, string> = {
    CASH: 'Tunai',
    QRIS: 'QRIS',
    CARD: 'Kartu',
    TRANSFER: 'Transfer',
};
const panel = 'rounded-xl border border-work-line bg-work-paper';
const link = 'font-semibold text-work-forest underline underline-offset-4';

export default function Transactions({
    workspace,
    sales,
    page,
    hasNext,
    selected,
    lines,
    payments,
    checkoutCode = '',
    checkoutRegisters,
    checkoutProducts = [],
    checkoutOptions = [],
    checkoutLocations = [],
}: Props) {
    const url = (pageNumber: number, id?: number) =>
        `/transactions?business_id=${workspace.business?.id ?? 0}&page=${pageNumber}${id ? `&sale_id=${id}#detail-transaksi` : ''}`;
    return (
        <WorkspaceLayout workspace={workspace} active="transactions" title="Transaksi">
            <div className="mx-auto max-w-6xl space-y-6">
                <header>
                    <h1 className="font-[Georgia,serif] text-4xl tracking-tight">Transaksi penjualan</h1>
                    {workspace.business && <p className="mt-2 text-sm text-work-muted">{workspace.business.name}</p>}
                </header>
                {!!workspace.businesses?.length && (
                    <nav aria-label="Divisi transaksi" className="flex flex-wrap gap-2">
                        {workspace.businesses.map((division) => (
                            <Link
                                key={division.id}
                                href={`/transactions?business_id=${division.id}`}
                                aria-current={division.id === workspace.business?.id ? 'page' : undefined}
                                className={`rounded-lg border border-work-line px-4 py-2 text-sm font-semibold ${division.id === workspace.business?.id ? 'bg-work-accent text-work-night' : 'bg-work-paper text-work-forest'}`}
                            >
                                {division.name}
                            </Link>
                        ))}
                    </nav>
                )}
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
                {selected && (
                    <section id="detail-transaksi" className={`${panel} space-y-5 p-5 sm:p-6`}>
                        <div className="flex flex-wrap items-start justify-between gap-3">
                            <div>
                                <h2 className="text-xl font-semibold">{selected.invoice ?? selected.code}</h2>
                                <p className="mt-1 text-sm text-work-muted">
                                    {selected.outlet} · {selected.ordered} ·{' '}
                                    {channels[selected.channel] ?? selected.channel}
                                </p>
                            </div>
                            <Link href={url(page)} className={`${link} text-sm`}>
                                Tutup rincian
                            </Link>
                        </div>
                        <section aria-label="Produk" className="divide-y divide-work-line border-y border-work-line">
                            {(lines ?? []).map((line, index) => (
                                <div key={index} className="flex justify-between gap-4 py-3 text-sm">
                                    <div>
                                        <p className="font-semibold">{line.name}</p>
                                        <p className="text-work-muted">
                                            {line.variant && `${line.variant} · `}
                                            {quantity.format(Number(line.quantity))} × {rupiah(line.unitPrice)}
                                        </p>
                                        {line.extras && <p className="text-work-muted">Tambahan: {line.extras}</p>}
                                    </div>
                                    <span className="shrink-0 font-semibold">{rupiah(line.total)}</span>
                                </div>
                            ))}
                            {!lines?.length && <p className="py-3 text-sm text-work-muted">Belum ada produk.</p>}
                        </section>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <div>
                                <p className="text-sm text-work-muted">Total pesanan</p>
                                <p className="text-2xl font-bold">{rupiah(selected.total)}</p>
                            </div>
                            <section aria-label="Pembayaran">
                                <h3 className="text-sm font-semibold">Pembayaran tercatat</h3>
                                {(payments ?? []).map((payment, index) => (
                                    <p key={index} className="mt-1 text-sm">
                                        {methods[payment.method] ?? payment.method} · {rupiah(payment.amount)}
                                    </p>
                                ))}
                                {!payments?.length && (
                                    <p className="mt-1 text-sm text-work-muted">Belum ada pembayaran.</p>
                                )}
                            </section>
                        </div>
                    </section>
                )}
                {sales?.length ? (
                    <section
                        aria-label="Riwayat penjualan"
                        tabIndex={0}
                        className={`${panel} relative overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-work-forest`}
                    >
                        <table className="w-full min-w-[650px] text-left text-sm">
                            <caption className="sr-only">Daftar transaksi penjualan</caption>
                            <thead className="bg-work-mist">
                                <tr>
                                    {['Transaksi', 'Outlet dan waktu', 'Status', 'Total pesanan', ''].map((label) => (
                                        <th key={label} scope="col" className="px-4 py-3">
                                            {label || <span className="sr-only">Tindakan</span>}
                                        </th>
                                    ))}
                                </tr>
                            </thead>
                            <tbody>
                                {sales.map((sale) => (
                                    <tr key={sale.id} className="border-t border-work-line">
                                        <th scope="row" className="px-4 py-3 text-left">
                                            {sale.invoice ?? sale.code}
                                            <span className="block font-normal text-work-muted">
                                                {channels[sale.channel] ?? sale.channel}
                                            </span>
                                        </th>
                                        <td className="px-4 py-3">
                                            {sale.outlet}
                                            <span className="block text-work-muted">{sale.ordered}</span>
                                        </td>
                                        <td className="px-4 py-3">{statuses[sale.status] ?? sale.status}</td>
                                        <td className="px-4 py-3 font-semibold">{rupiah(sale.total)}</td>
                                        <td className="px-4 py-3">
                                            <Link
                                                href={url(page, sale.id)}
                                                className={link}
                                                aria-label={`Rincian ${sale.invoice ?? sale.code}`}
                                            >
                                                Rincian
                                            </Link>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </section>
                ) : (
                    <p className={`${panel} p-6 text-sm text-work-muted`}>
                        {workspace.business
                            ? 'Belum ada transaksi pada halaman ini.'
                            : 'Pilih divisi untuk melihat transaksi.'}
                    </p>
                )}
                {(page > 1 || hasNext) && (
                    <nav aria-label="Halaman transaksi" className="flex gap-4 text-sm">
                        {page > 1 && (
                            <Link href={url(page - 1)} className={link}>
                                Sebelumnya
                            </Link>
                        )}
                        <span>Halaman {page}</span>
                        {hasNext && (
                            <Link href={url(page + 1)} className={link}>
                                Berikutnya
                            </Link>
                        )}
                    </nav>
                )}
            </div>
        </WorkspaceLayout>
    );
}
