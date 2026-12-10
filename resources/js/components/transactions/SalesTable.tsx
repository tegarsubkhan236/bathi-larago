import { Link } from '@inertiajs/react';
import type { Sale } from '../../types/transactions';
import { rupiah, saleChannels, saleLinkClass, salePanelClass, saleStatuses, saleUrl } from '../../lib/sales';

export default function SalesTable({
    sales,
    businessId,
    label,
    empty,
}: {
    sales: Sale[] | null;
    businessId: number;
    label: string;
    empty: string;
}) {
    if (!sales?.length) return <p className={`${salePanelClass} p-6 text-sm text-work-muted`}>{empty}</p>;
    return (
        <section
            aria-label={label}
            tabIndex={0}
            className={`${salePanelClass} relative overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-work-forest`}
        >
            <table className="w-full min-w-[650px] text-left text-sm">
                <caption className="sr-only">{label}</caption>
                <thead className="bg-work-mist">
                    <tr>
                        {['Transaksi', 'Outlet dan waktu', 'Status', 'Total pesanan', ''].map((heading) => (
                            <th
                                key={heading}
                                scope="col"
                                className={`px-4 py-3 ${heading === 'Total pesanan' ? 'text-right' : ''}`}
                            >
                                {heading || <span className="sr-only">Tindakan</span>}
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
                                    {saleChannels[sale.channel] ?? sale.channel}
                                </span>
                            </th>
                            <td className="px-4 py-3">
                                {sale.outlet}
                                <span className="block text-work-muted">{sale.ordered}</span>
                            </td>
                            <td className="px-4 py-3">
                                <span className="inline-block rounded-full bg-work-mist px-3 py-1 text-xs font-semibold whitespace-nowrap">
                                    {saleStatuses[sale.status] ?? sale.status}
                                </span>
                            </td>
                            <td className="px-4 py-3 text-right font-semibold tabular-nums">{rupiah(sale.total)}</td>
                            <td className="px-4 py-3">
                                <Link
                                    href={saleUrl(businessId, sale.id)}
                                    className={saleLinkClass}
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
    );
}
