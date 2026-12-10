import { transactionFieldClass } from '../../lib/transactionStyles';
import TransactionFeedback from './TransactionFeedback';
import type { StockChoice } from '../../types/transactions';
import DocumentItems from './DocumentItems';
import { Form } from '@inertiajs/react';
import { useState } from 'react';

export default function StockCount({
    division,
    locations,
    items,
}: {
    division: number;
    locations: StockChoice[];
    items: StockChoice[];
}) {
    const [location, setLocation] = useState('');
    const outlet = locations.find((entry) => String(entry.id) === location)?.outletId;
    const outletItems = items.filter((entry) => entry.outletId === outlet);
    return (
        <section className="space-y-3 rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="font-semibold">Catat hasil opname</h2>
            <p className="text-sm text-work-muted">
                Masukkan jumlah yang dihitung di lokasi. Setelah disimpan, saldo lokasi mengikuti jumlah fisik tersebut.
            </p>
            <TransactionFeedback operation="stock" />
            {!locations.length || !items.length ? (
                <p className="text-sm text-work-muted">
                    Belum ada lokasi atau barang dengan riwayat stok yang dapat dipilih.
                </p>
            ) : (
                <Form action="/transactions/stock-counts" method="post" className="grid gap-3 sm:grid-cols-2">
                    {({ processing }) => (
                        <>
                            <input name="business_id" type="hidden" value={division} />
                            <label className="grid gap-1 text-sm">
                                Lokasi stok
                                <select
                                    name="location_id"
                                    required
                                    defaultValue=""
                                    onChange={(event) => setLocation(event.target.value)}
                                    className={transactionFieldClass}
                                >
                                    <option value="">Pilih lokasi</option>
                                    {locations.map((entry) => (
                                        <option key={entry.id} value={entry.id}>
                                            {entry.name}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <DocumentItems
                                key={`items-${location}`}
                                choices={outletItems}
                                allowZero
                                quantityLabel="Jumlah fisik"
                            />
                            <label className="grid gap-1 text-sm">
                                Catatan (opsional)
                                <input name="note" maxLength={500} className={transactionFieldClass} />
                            </label>
                            <div className="sm:col-span-2">
                                <button
                                    disabled={processing}
                                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold disabled:opacity-50"
                                >
                                    Simpan dan sesuaikan stok
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}
