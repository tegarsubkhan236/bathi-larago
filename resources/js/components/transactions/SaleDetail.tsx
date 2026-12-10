import type { Sale, SaleLine, SalePayment } from '../../types/transactions';
import { paymentMethods, rupiah, saleChannels, salePanelClass, saleQuantity, saleStatuses } from '../../lib/sales';

export default function SaleDetail({
    sale,
    lines,
    payments,
}: {
    sale: Sale;
    lines: SaleLine[] | null;
    payments: SalePayment[] | null;
}) {
    return (
        <section aria-label="Rincian transaksi" className={`${salePanelClass} space-y-5 p-5 sm:p-6`}>
            <p className="text-sm text-work-muted">
                {sale.outlet} · {sale.ordered} · {saleChannels[sale.channel] ?? sale.channel} ·{' '}
                {saleStatuses[sale.status] ?? sale.status}
            </p>
            <section aria-label="Produk" className="divide-y divide-work-line border-y border-work-line">
                {(lines ?? []).map((line, index) => (
                    <div key={index} className="flex justify-between gap-4 py-3 text-sm">
                        <div>
                            <p className="font-semibold">{line.name}</p>
                            <p className="text-work-muted">
                                {line.variant && `${line.variant} · `}
                                {saleQuantity(line.quantity)} × {rupiah(line.unitPrice)}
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
                    <p className="text-2xl font-bold">{rupiah(sale.total)}</p>
                </div>
                <section aria-label="Pembayaran">
                    <h2 className="text-sm font-semibold">Pembayaran tercatat</h2>
                    {(payments ?? []).map((payment, index) => (
                        <p key={index} className="mt-1 text-sm">
                            {paymentMethods[payment.method] ?? payment.method} · {rupiah(payment.amount)}
                        </p>
                    ))}
                    {!payments?.length && <p className="mt-1 text-sm text-work-muted">Belum ada pembayaran.</p>}
                </section>
            </div>
        </section>
    );
}
