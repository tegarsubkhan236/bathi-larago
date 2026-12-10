import StockSelect from './StockSelect';
import TransactionFeedback from './TransactionFeedback';
import type { StockChoice, ReceiptLine } from '../../types/transactions';
import DocumentItems from './DocumentItems';
import { Form } from '@inertiajs/react';
import { useState } from 'react';

type Props = {
    division: number;
    receiving: boolean;
    locations: StockChoice[];
    items: StockChoice[];
    lines: ReceiptLine[];
};

export default function TransferEntry({ division, receiving, locations, items, lines }: Props) {
    const [origin, setOrigin] = useState('');
    const originOutlet = locations.find((location) => String(location.id) === origin)?.outletId;
    const originItems = items.filter((entry) => entry.outletId === originOutlet);
    const ready = receiving ? lines.length > 0 : locations.length > 1 && items.length > 0;
    return (
        <section className="space-y-3 rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="font-semibold">{receiving ? 'Terima barang transfer' : 'Kirim barang antarlokasi'}</h2>
            <TransactionFeedback operation="transfer" />
            {!ready ? (
                <p className="text-sm text-work-muted">
                    {receiving
                        ? 'Belum ada barang transfer yang menunggu penerimaan.'
                        : 'Diperlukan dua lokasi aktif dan barang dengan riwayat stok.'}
                </p>
            ) : (
                <Form
                    method="post"
                    action={receiving ? '/transactions/transfer-receipts' : '/transactions/transfers'}
                    className="grid gap-3 sm:grid-cols-2"
                >
                    {({ processing }) => (
                        <>
                            <input name="business_id" type="hidden" value={division} />

                            {receiving ? (
                                <DocumentItems
                                    label="Barang dari dokumen asal"
                                    choices={lines.map((line) => ({
                                        ...line,
                                        name: `${line.name} · sisa ${Number(line.remaining).toLocaleString('id-ID')}`,
                                    }))}
                                />
                            ) : (
                                <>
                                    <StockSelect
                                        label="Lokasi asal"
                                        name="from"
                                        options={locations}
                                        onChange={setOrigin}
                                    />
                                    <StockSelect
                                        key={origin}
                                        label="Lokasi tujuan"
                                        name="to"
                                        disabled={!origin}
                                        options={locations.filter((location) => String(location.id) !== origin)}
                                    />
                                    <DocumentItems key={`items-${origin}`} choices={originItems} />
                                </>
                            )}

                            <div className="sm:col-span-2">
                                <button
                                    disabled={processing}
                                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold disabled:opacity-50"
                                >
                                    {receiving ? 'Simpan penerimaan' : 'Kirim dan kurangi stok asal'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}
