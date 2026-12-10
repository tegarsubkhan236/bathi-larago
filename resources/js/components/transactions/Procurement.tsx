import StockSelect from './StockSelect';
import TransactionFeedback from './TransactionFeedback';
import type { StockChoice, ReceiptLine } from '../../types/transactions';
import DocumentItems from './DocumentItems';
import { Form } from '@inertiajs/react';
import { useState } from 'react';

type Props = {
    division: number;
    receiving: boolean;
    outlets: StockChoice[];
    suppliers: StockChoice[];
    items: StockChoice[];
    locations: StockChoice[];
    lines: ReceiptLine[];
};

export default function Procurement({ division, receiving, outlets, suppliers, items, locations, lines }: Props) {
    const [outlet, setOutlet] = useState(0);
    const outletSuppliers = suppliers.filter((entry) => entry.outletId === outlet);
    const outletItems = items.filter((entry) => entry.outletId === outlet);
    const available = receiving ? lines.length && locations.length : outlets.length && suppliers.length && items.length;
    return (
        <section className="space-y-3 rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="font-semibold">{receiving ? 'Catat penerimaan barang' : 'Buat pesanan pembelian'}</h2>
            <TransactionFeedback operation="purchase" />
            {!available ? (
                <p className="text-sm text-work-muted">
                    {receiving
                        ? 'Belum ada pesanan yang bisa diterima di outlet ini.'
                        : 'Siapkan outlet, pemasok, dan barang sebelum membuat pesanan.'}
                </p>
            ) : (
                <Form
                    action={receiving ? '/transactions/purchase-receipts' : '/transactions/purchases'}
                    method="post"
                    className="grid gap-3 sm:grid-cols-2"
                >
                    {({ processing }) => (
                        <>
                            <input name="business_id" type="hidden" value={division} />

                            {receiving ? (
                                <>
                                    <DocumentItems
                                        label="Barang dari dokumen asal"
                                        choices={lines.map((line) => ({
                                            ...line,
                                            name: `${line.name} · sisa ${Number(line.remaining).toLocaleString('id-ID')}`,
                                        }))}
                                    />
                                    <StockSelect label="Lokasi tujuan" name="location_id" options={locations} />
                                </>
                            ) : (
                                <>
                                    <StockSelect
                                        label="Outlet"
                                        name="outlet_id"
                                        options={outlets}
                                        onChange={(value) => setOutlet(Number(value))}
                                    />
                                    <StockSelect
                                        key={`supplier-${outlet}`}
                                        label="Pemasok"
                                        name="supplier_id"
                                        disabled={!outlet}
                                        options={outletSuppliers}
                                    />
                                    <DocumentItems key={`items-${outlet}`} choices={outletItems} price step="0.0001" />
                                </>
                            )}

                            <div className="sm:col-span-2">
                                <button
                                    disabled={processing}
                                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold disabled:opacity-50"
                                >
                                    {receiving ? 'Simpan penerimaan' : 'Simpan pesanan'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}
