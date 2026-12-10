import { formatStockQuantity } from '../../lib/quantity';
import type { OperationRecord } from './OperationRecords';

const movementLabels: Record<string, string> = {
    OPENING: 'Saldo awal',
    SALE: 'Penjualan',
    REFUND: 'Retur pelanggan',
    PO_RECEIPT: 'Penerimaan pembelian',
    TRANSFER_SEND: 'Transfer keluar',
    TRANSFER_RECEIPT: 'Transfer masuk',
    PURCHASE_RETURN: 'Retur pemasok',
    EXPIRED_DESTROY: 'Pemusnahan barang kedaluwarsa',
    RETURN_REVERSAL: 'Pembatalan retur',
    ADJUSTMENT: 'Penyesuaian',
    WASTE: 'Barang terbuang',
};

export default function StockMovementTable({
    rows,
    hasDivision,
}: {
    rows: OperationRecord[] | null;
    hasDivision: boolean;
}) {
    return (
        <section aria-labelledby="stock-movements-title" className="rounded-xl border border-work-line bg-work-paper">
            <h2 id="stock-movements-title" className="px-4 py-3 font-semibold">
                Riwayat mutasi
            </h2>
            {rows?.length ? (
                <table className="w-full table-fixed text-left text-sm">
                    <thead className="border-y border-work-line bg-work-mist text-work-forest">
                        <tr>
                            <th scope="col" className="px-4 py-2.5">
                                Barang
                            </th>
                            <th scope="col" className="hidden px-4 py-2.5 md:table-cell">
                                Lokasi stok
                            </th>
                            <th scope="col" className="hidden px-4 py-2.5 md:table-cell">
                                Jenis mutasi
                            </th>
                            <th scope="col" className="hidden px-4 py-2.5 md:table-cell">
                                Waktu
                            </th>
                            <th scope="col" className="w-2/5 px-4 py-2.5 text-right md:w-1/6">
                                Perubahan
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-work-line">
                        {rows.map((row, index) => {
                            const [quantity, time] = row.detail.split(' | ', 2);
                            const label = movementLabels[row.status] ?? row.status.replaceAll('_', ' ');
                            const decrease = quantity.startsWith('-');
                            return (
                                <tr key={index} className="even:bg-work-mist/35">
                                    <th scope="row" className="px-4 py-3 align-top font-semibold wrap-anywhere">
                                        {row.reference}
                                        <span className="mt-1 block space-y-0.5 text-xs font-normal text-work-muted md:hidden">
                                            <span className="block">{row.subject}</span>
                                            <span className="block">{label}</span>
                                            <span className="block tabular-nums">{time}</span>
                                        </span>
                                    </th>
                                    <td className="hidden px-4 py-3 align-top wrap-anywhere md:table-cell">
                                        {row.subject}
                                    </td>
                                    <td className="hidden px-4 py-3 align-top wrap-anywhere md:table-cell">{label}</td>
                                    <td className="hidden px-4 py-3 align-top text-work-muted tabular-nums md:table-cell">
                                        {time}
                                    </td>
                                    <td
                                        className={`px-4 py-3 text-right align-top font-bold wrap-anywhere tabular-nums ${decrease ? 'text-work-error' : 'text-work-positive'}`}
                                    >
                                        {decrease ? '' : '+'}
                                        {formatStockQuantity(quantity)}
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            ) : (
                <p className="border-t border-work-line px-4 py-5 text-sm text-work-muted">
                    {hasDivision
                        ? 'Belum ada mutasi stok pada halaman ini.'
                        : 'Pilih divisi untuk melihat mutasi stok.'}
                </p>
            )}
        </section>
    );
}
