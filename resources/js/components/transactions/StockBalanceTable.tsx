import type { OperationRecord } from './OperationRecords';
import { formatStockQuantity } from '../../lib/quantity';

export default function StockBalanceTable({
    rows,
    byOutlet,
    hasDivision,
}: {
    rows: OperationRecord[] | null;
    byOutlet: boolean;
    hasDivision: boolean;
}) {
    const title = byOutlet ? 'Total saldo per outlet' : 'Saldo per lokasi stok';
    return (
        <section aria-labelledby="stock-balance-title" className="rounded-xl border border-work-line bg-work-paper">
            <h2 id="stock-balance-title" className="px-4 py-3 font-semibold">
                {title}
            </h2>
            {rows?.length ? (
                <table className="w-full table-fixed text-left text-sm">
                    <thead className="border-y border-work-line bg-work-mist text-work-forest">
                        <tr>
                            <th scope="col" className="px-4 py-2.5">
                                Barang
                            </th>
                            <th scope="col" className="hidden px-4 py-2.5 sm:table-cell">
                                {byOutlet ? 'Outlet' : 'Outlet / lokasi'}
                            </th>
                            <th scope="col" className="w-2/5 px-4 py-2.5 text-right sm:w-1/4">
                                Saldo
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-work-line">
                        {rows.map((row, index) => (
                            <tr key={index} className="even:bg-work-mist/35">
                                <th scope="row" className="px-4 py-3 font-semibold wrap-anywhere">
                                    {row.reference}
                                    <span className="mt-1 block text-xs font-normal text-work-muted sm:hidden">
                                        {row.subject}
                                    </span>
                                </th>
                                <td className="hidden px-4 py-3 wrap-anywhere text-work-muted sm:table-cell">
                                    {row.subject}
                                </td>
                                <td className="px-4 py-3 text-right font-bold wrap-anywhere tabular-nums">
                                    {formatStockQuantity(row.detail)}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            ) : (
                <p className="border-t border-work-line px-4 py-5 text-sm text-work-muted">
                    {hasDivision ? 'Belum ada saldo stok untuk pilihan ini.' : 'Pilih divisi untuk melihat saldo stok.'}
                </p>
            )}
        </section>
    );
}
