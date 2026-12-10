import { transactionFieldClass } from '../../lib/transactionStyles';
import type { StockChoice } from '../../types/transactions';
import { useState } from 'react';
import { nextQuantity } from '../../lib/quantity';
import { ProductCards } from './ProductCards';
import { QuantityControl } from './QuantityControl';

type Row = { item: number; quantity: string; cost: string };
type Choice = StockChoice & { documentId?: number; remaining?: string };

export default function DocumentItems({
    choices,
    price = false,
    step = '0.000001',
    label = 'Barang',
    quantityLabel = 'Jumlah',
    allowZero = false,
}: {
    choices: Choice[];
    price?: boolean;
    step?: string;
    label?: string;
    quantityLabel?: string;
    allowZero?: boolean;
}) {
    const [rows, setRows] = useState<Row[]>([]);
    const documentId = choices.find((choice) => rows.some((row) => row.item === choice.id))?.documentId;
    const available = documentId == null ? choices : choices.filter((choice) => choice.documentId === documentId);
    const change = (item: number, patch: Partial<Row>) =>
        setRows((previous) => previous.map((row) => (row.item === item ? { ...row, ...patch } : row)));
    const add = (item: number) => {
        const choice = available.find((entry) => entry.id === item);
        if (!choice) return;
        const limit = choice.remaining == null ? undefined : Number(choice.remaining);
        setRows((previous) => {
            const row = previous.find((entry) => entry.item === item);
            if (row)
                return previous.map((entry) =>
                    entry.item === item ? { ...entry, quantity: nextQuantity(entry.quantity, 1, 0, limit) } : entry,
                );
            if (previous.length >= 100) return previous;
            return [...previous, { item, quantity: nextQuantity('0', 1, 0, limit), cost: '' }];
        });
    };
    return (
        <div className="space-y-4 sm:col-span-2">
            <input type="hidden" name="items" value={JSON.stringify(rows)} />
            <ProductCards
                items={available}
                quantities={new Map(rows.map((row) => [row.item, row.quantity]))}
                label={label}
                onAdd={add}
                disabled={(id) => {
                    const row = rows.find((entry) => entry.item === id);
                    const remaining = available.find((entry) => entry.id === id)?.remaining;
                    return row ? remaining != null && Number(row.quantity) >= Number(remaining) : rows.length >= 100;
                }}
            />
            <section aria-label="Keranjang barang" className="space-y-2">
                <h3 className="font-semibold">Keranjang barang</h3>
                {rows.length === 0 && <p className="text-sm text-work-muted">Pilih kartu barang untuk memulai.</p>}
                {rows.map((row) => {
                    const choice = choices.find((entry) => entry.id === row.item);
                    if (!choice) return null;
                    return (
                        <div
                            key={row.item}
                            className="flex flex-wrap items-end gap-3 rounded-lg border border-work-line p-3"
                        >
                            <p className="min-w-36 flex-1 self-center text-sm font-semibold">{choice.name}</p>
                            <QuantityControl
                                name={choice.name}
                                label={quantityLabel}
                                quantity={row.quantity}
                                step={step}
                                allowZero={allowZero}
                                max={choice.remaining == null ? undefined : Number(choice.remaining)}
                                onChange={(quantity) => change(row.item, { quantity })}
                                onRemove={() =>
                                    setRows((previous) => previous.filter((entry) => entry.item !== row.item))
                                }
                            />
                            {price && (
                                <label className="grid gap-1 text-sm">
                                    Harga beli per satuan (Rp)
                                    <input
                                        className={transactionFieldClass}
                                        required
                                        type="number"
                                        min="0"
                                        step="0.01"
                                        value={row.cost}
                                        onChange={(event) => change(row.item, { cost: event.target.value })}
                                    />
                                </label>
                            )}
                            <button
                                type="button"
                                aria-label={`Hapus ${choice.name} dari keranjang`}
                                className="min-h-10 text-sm text-work-error underline"
                                onClick={() =>
                                    setRows((previous) => previous.filter((entry) => entry.item !== row.item))
                                }
                            >
                                Hapus
                            </button>
                        </div>
                    );
                })}
            </section>
        </div>
    );
}
