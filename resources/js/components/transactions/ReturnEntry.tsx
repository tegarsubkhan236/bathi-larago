import { transactionFieldClass } from '../../lib/transactionStyles';
import TransactionFeedback from './TransactionFeedback';
import type { StockChoice, ReceiptLine } from '../../types/transactions';
import DocumentItems from './DocumentItems';
import { Form } from '@inertiajs/react';

type Props = {
    division: number;
    supplier: boolean;
    locations: StockChoice[];
    lines: ReceiptLine[];
};

export default function ReturnEntry({ division, supplier, locations, lines }: Props) {
    return (
        <section className="space-y-3 rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="font-semibold">{supplier ? 'Ajukan retur pemasok' : 'Ajukan retur pelanggan'}</h2>
            <TransactionFeedback operation="return" />
            {!lines.length || (supplier && !locations.length) ? (
                <p className="text-sm text-work-muted">Belum ada barang yang bisa diajukan untuk retur.</p>
            ) : (
                <Form
                    action={supplier ? '/transactions/supplier-returns' : '/transactions/refunds'}
                    method="post"
                    className="grid gap-3 sm:grid-cols-2"
                >
                    {({ processing }) => (
                        <>
                            <input name="business_id" type="hidden" value={division} />

                            <DocumentItems
                                label={supplier ? 'Barang dari penerimaan' : 'Barang dari penjualan'}
                                step="0.0001"
                                choices={lines.map((line) => ({
                                    ...line,
                                    name: `${line.name} · sisa ${Number(line.remaining).toLocaleString('id-ID')}`,
                                }))}
                            />
                            {supplier && (
                                <>
                                    <label className="grid gap-1 text-sm">
                                        Alasan retur
                                        <select name="reason_code" className={transactionFieldClass}>
                                            <option value="DAMAGED">Rusak</option>
                                            <option value="EXPIRED">Kedaluwarsa</option>
                                            <option value="OTHER">Lainnya</option>
                                        </select>
                                    </label>
                                    <label className="grid gap-1 text-sm">
                                        Lokasi barang
                                        <select
                                            required
                                            name="location_id"
                                            defaultValue=""
                                            className={transactionFieldClass}
                                        >
                                            <option value="">Pilih lokasi</option>
                                            {locations.map((location) => (
                                                <option key={location.id} value={location.id}>
                                                    {location.name}
                                                </option>
                                            ))}
                                        </select>
                                    </label>
                                </>
                            )}
                            <label className="grid gap-1 text-sm">
                                Keterangan
                                <input required name="reason" maxLength={500} className={transactionFieldClass} />
                            </label>
                            <div className="sm:col-span-2">
                                <button
                                    disabled={processing}
                                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold disabled:opacity-50"
                                >
                                    Simpan pengajuan
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}
