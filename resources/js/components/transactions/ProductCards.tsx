import { useState } from 'react';
import type { StockChoice } from '../../types/transactions';
import { transactionFieldClass } from '../../lib/transactionStyles';
import BarcodeEntry from './BarcodeEntry';

export type CardItem = StockChoice & { detail?: string };

export function ProductCards({
    items,
    quantities,
    onAdd,
    disabled,
    processing = false,
    autoFocusBarcode = false,
    label,
}: {
    items: CardItem[];
    quantities: ReadonlyMap<number, string>;
    onAdd: (id: number) => void;
    disabled?: (id: number) => boolean;
    processing?: boolean;
    autoFocusBarcode?: boolean;
    label: string;
}) {
    const [search, setSearch] = useState('');
    const [category, setCategory] = useState('');
    const categories = [...new Set(items.map((item) => item.category ?? ''))].sort((a, b) =>
        a.localeCompare(b, 'id-ID'),
    );
    const selected = categories.some((name) => `category:${name}` === category) ? category : '';
    const term = search.trim().toLocaleLowerCase('id-ID');
    const visible = items.filter(
        (item) =>
            (!selected || selected === `category:${item.category ?? ''}`) &&
            [item.name, item.code, item.barcode].some((value) => value?.toLocaleLowerCase('id-ID').includes(term)),
    );
    return (
        <section aria-label={label} className="space-y-3">
            <h3 className="font-semibold">{label}</h3>
            {items.length > 0 && (
                <div className="grid gap-3 rounded-lg border border-work-line bg-work-mist p-3 sm:grid-cols-2 xl:grid-cols-[1fr_1fr_1.4fr]">
                    <label className="grid min-w-0 content-start gap-1 text-sm font-medium">
                        Cari barang
                        <input
                            type="search"
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                            onKeyDown={(event) => {
                                if (event.key === 'Enter' && !event.nativeEvent.isComposing) event.preventDefault();
                            }}
                            className={transactionFieldClass}
                            placeholder="Nama, kode, atau barcode"
                        />
                    </label>
                    <label className="grid min-w-0 content-start gap-1 text-sm font-medium">
                        Kategori
                        <select
                            value={selected}
                            onChange={(event) => setCategory(event.target.value)}
                            className={transactionFieldClass}
                        >
                            <option value="">Semua kategori</option>
                            {categories.map((name) => (
                                <option key={name} value={`category:${name}`}>
                                    {name || 'Tanpa kategori'}
                                </option>
                            ))}
                        </select>
                    </label>
                    <BarcodeEntry
                        items={items}
                        autoFocus={autoFocusBarcode}
                        disabled={processing}
                        itemDisabled={disabled}
                        onAdd={onAdd}
                    />
                </div>
            )}
            {visible.length ? (
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4">
                    {visible.map((item) => {
                        const quantity = quantities.get(item.id);
                        return (
                            <button
                                key={item.id}
                                type="button"
                                disabled={processing || disabled?.(item.id)}
                                onClick={() => onAdd(item.id)}
                                className={`flex min-h-20 items-start justify-between gap-2 rounded-lg border p-3 text-left transition hover:border-work-forest focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-forest disabled:opacity-50 ${quantity != null ? 'border-work-forest bg-work-mist' : 'border-work-line bg-white'}`}
                            >
                                <span className="min-w-0 wrap-anywhere text-sm font-semibold">
                                    {item.name}
                                    {item.detail && (
                                        <span className="mt-1 block text-xs font-normal text-work-muted">
                                            {item.detail}
                                        </span>
                                    )}
                                </span>
                                {quantity != null && (
                                    <span
                                        className="shrink-0 rounded-full bg-work-accent px-2 py-0.5 text-xs font-bold text-work-night"
                                        aria-label={`${quantity} dalam keranjang`}
                                    >
                                        {quantity}
                                    </span>
                                )}
                            </button>
                        );
                    })}
                </div>
            ) : (
                <p className="rounded-lg border border-dashed border-work-line p-4 text-sm text-work-muted">
                    {items.length
                        ? 'Tidak ada barang yang cocok dengan pencarian dan kategori.'
                        : 'Tidak ada barang yang tersedia untuk pilihan ini.'}
                </p>
            )}
        </section>
    );
}
