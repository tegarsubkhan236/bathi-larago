import { transactionFieldClass } from '../../lib/transactionStyles';
import TransactionFeedback from './TransactionFeedback';
import type { Register, StockChoice, CheckoutProduct, CheckoutOption } from '../../types/transactions';
import { nextQuantity } from '../../lib/quantity';
import { unitPrice } from '../../lib/pricing';
import { ProductCards } from './ProductCards';
import { QuantityControl } from './QuantityControl';
import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';

type CartLine = {
    id: number;
    variant: number;
    quantity: string;
    optionIds: number[];
};
type Props = {
    division: number;
    retail: boolean;
    canManageShift: boolean;
    code: string;
    registers: (Register & { outletId: number })[];
    products: CheckoutProduct[];
    locations: StockChoice[];
    options: CheckoutOption[];
};
const channels: Record<string, string> = {
    WALK_IN: 'Pembelian langsung',
    DINE_IN: 'Makan di tempat',
    TAKEAWAY: 'Bawa pulang',
    DELIVERY: 'Pengantaran',
};
const rupiah = new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 2,
    minimumFractionDigits: 0,
});

export default function CheckoutEntry({
    division,
    retail,
    code,
    registers,
    products,
    locations,
    options,
    canManageShift,
}: Props) {
    const [registerId, setRegister] = useState('');
    const [channel, setChannel] = useState('');
    const [lines, setLines] = useState<CartLine[]>([]);
    const [method, setMethod] = useState('CASH');
    const [formVersion, setFormVersion] = useState(0);
    const active = registers.filter((entry) => entry.shiftId != null);
    const register = active.find((entry) => String(entry.id) === registerId);
    const outletProducts = products.filter((entry) => entry.outletId === register?.outletId);
    const offered = outletProducts.filter((entry) => entry.channel === channel);
    const update = (id: number, values: Partial<CartLine>) =>
        setLines((previous) => previous.map((line) => (line.id === id ? { ...line, ...values } : line)));
    const resetProducts = () => setLines([]);
    const addProduct = (variant: number, separate = false) => {
        setLines((previous) => {
            const existing = previous.findLast((line) => line.variant === variant);
            if (existing && !separate) {
                return previous.map((line) =>
                    line.id === existing.id ? { ...line, quantity: nextQuantity(line.quantity, 1) } : line,
                );
            }
            if (previous.length >= 100) return previous;
            return [
                ...previous,
                {
                    id: Math.max(0, ...previous.map((line) => line.id)) + 1,
                    variant,
                    quantity: '1',
                    optionIds: [],
                },
            ];
        });
    };
    const quantities = new Map<number, string>();
    for (const line of lines) {
        quantities.set(line.variant, nextQuantity(quantities.get(line.variant) ?? '0', Number(line.quantity)));
    }
    const total = lines.reduce((sum, line) => {
        const product = offered.find((entry) => entry.id === line.variant);
        const extra = options
            .filter(
                (option) =>
                    option.variantId === line.variant && option.id != null && line.optionIds.includes(option.id),
            )
            .reduce((price, option) => price + Number(option.amount), 0);
        const unit = product ? unitPrice(product, Number(line.quantity)) : 0;
        return sum + Math.round((unit + extra) * Number(line.quantity) * 100) / 100;
    }, 0);
    return (
        <section className="space-y-3 rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="font-semibold">Penjualan baru</h2>
            <TransactionFeedback operation="checkout" />
            {!active.length ? (
                <p className="text-sm text-work-muted">
                    Tidak ada shift kasir aktif di divisi ini.{' '}
                    {canManageShift && (
                        <Link
                            href={`/transactions?business_id=${division}&module=shifts`}
                            className="font-semibold text-work-forest underline"
                        >
                            Buka shift kasir
                        </Link>
                    )}
                </p>
            ) : (
                <Form
                    key={formVersion}
                    action="/transactions/checkouts"
                    method="post"
                    className="grid gap-3 sm:grid-cols-2"
                    onSuccess={(page) => {
                        if (page.flash.checkoutSuccess) {
                            setLines([]);
                            setFormVersion((version) => version + 1);
                        }
                    }}
                >
                    {({ processing }) => (
                        <>
                            <input name="business_id" type="hidden" value={division} />
                            <input name="code" type="hidden" value={code} />
                            <input name="shift_id" type="hidden" value={register?.shiftId ?? 0} />
                            <input
                                name="items"
                                type="hidden"
                                value={JSON.stringify(
                                    lines.map(({ variant, quantity, optionIds }) => ({
                                        variant,
                                        quantity,
                                        optionIds,
                                    })),
                                )}
                            />
                            <label className="grid gap-1 text-sm">
                                Mesin kas
                                <select
                                    name="register_id"
                                    required
                                    className={transactionFieldClass}
                                    value={registerId}
                                    onChange={(event) => {
                                        setRegister(event.target.value);
                                        const outlet = active.find(
                                            (entry) => String(entry.id) === event.target.value,
                                        )?.outletId;
                                        setChannel(
                                            retail &&
                                                products.some(
                                                    (entry) => entry.outletId === outlet && entry.channel === 'WALK_IN',
                                                )
                                                ? 'WALK_IN'
                                                : '',
                                        );
                                        resetProducts();
                                    }}
                                >
                                    <option value="">Pilih mesin kas</option>
                                    {active.map((entry) => (
                                        <option key={entry.id} value={entry.id}>
                                            {entry.name}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <label className="grid gap-1 text-sm">
                                Cara pembelian
                                <select
                                    name="channel"
                                    disabled={!register || outletProducts.length === 0}
                                    required
                                    className={transactionFieldClass}
                                    value={channel}
                                    onChange={(event) => {
                                        setChannel(event.target.value);
                                        resetProducts();
                                    }}
                                >
                                    <option value="">Pilih cara pembelian</option>
                                    {[...new Set(outletProducts.map((entry) => entry.channel))].map((entry) => (
                                        <option key={entry} value={entry}>
                                            {channels[entry] ?? entry}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <label className="grid gap-1 text-sm sm:col-span-2">
                                Lokasi stok
                                <select
                                    key={register?.outletId}
                                    name="location_id"
                                    disabled={!register}
                                    required
                                    defaultValue=""
                                    className={transactionFieldClass}
                                >
                                    <option value="">Pilih lokasi di outlet mesin kas</option>
                                    {locations
                                        .filter((location) => location.outletId === register?.outletId)
                                        .map((location) => (
                                            <option key={location.id} value={location.id}>
                                                {location.name}
                                            </option>
                                        ))}
                                </select>
                            </label>
                            <div className="space-y-3 sm:col-span-2">
                                {!register || !channel ? (
                                    <p className="text-sm text-work-muted">
                                        {register && !outletProducts.length
                                            ? 'Belum ada produk dengan harga jual untuk outlet ini.'
                                            : 'Pilih mesin kas dan cara pembelian untuk menampilkan produk.'}
                                    </p>
                                ) : (
                                    <ProductCards
                                        key={`${registerId}:${channel}`}
                                        items={offered.map((product) => ({
                                            ...product,
                                            detail:
                                                rupiah.format(Number(product.amount)) +
                                                (product.tiers.length ? ' · ada harga grosir' : ''),
                                        }))}
                                        label="Produk"
                                        quantities={quantities}
                                        onAdd={addProduct}
                                        autoFocusBarcode={retail}
                                        processing={processing}
                                        disabled={(id) => lines.length >= 100 && !quantities.has(id)}
                                    />
                                )}
                                <h3 className="font-semibold">Keranjang penjualan</h3>
                                {lines.length === 0 && (
                                    <p className="text-sm text-work-muted">Pilih kartu produk untuk memulai.</p>
                                )}
                                {lines.map((line) => {
                                    const product = offered.find((entry) => entry.id === line.variant);
                                    if (!product) return null;
                                    const choices = options.filter((option) => option.variantId === line.variant);
                                    const groups = choices.filter(
                                        (option, index) =>
                                            choices.findIndex((entry) => entry.groupId === option.groupId) === index,
                                    );
                                    return (
                                        <div
                                            key={line.id}
                                            className="grid gap-3 rounded-lg border border-work-line p-3 sm:grid-cols-2"
                                        >
                                            <div className="self-center">
                                                <p className="text-sm font-semibold">{product.name}</p>
                                                <p className="text-sm text-work-muted">
                                                    {rupiah.format(unitPrice(product, Number(line.quantity)))} per
                                                    satuan
                                                </p>
                                            </div>
                                            <QuantityControl
                                                name={product.name}
                                                quantity={line.quantity}
                                                step="0.0001"
                                                onChange={(quantity) => update(line.id, { quantity })}
                                                onRemove={() =>
                                                    setLines((previous) =>
                                                        previous.filter((entry) => entry.id !== line.id),
                                                    )
                                                }
                                            />
                                            {groups.map((group) => {
                                                const entries = choices.filter(
                                                    (option) => option.groupId === group.groupId && option.id != null,
                                                );
                                                const count = entries.filter(
                                                    (option) => option.id != null && line.optionIds.includes(option.id),
                                                ).length;
                                                return (
                                                    <fieldset key={group.groupId} className="space-y-2 sm:col-span-2">
                                                        <legend className="text-sm font-semibold">
                                                            {group.groupName} · pilih {group.min}–{group.max}
                                                        </legend>
                                                        {entries.map((entry) => {
                                                            const id = entry.id!;
                                                            const selected = line.optionIds.includes(id);
                                                            return (
                                                                <label key={id} className="flex gap-2 text-sm">
                                                                    <input
                                                                        type="checkbox"
                                                                        checked={selected}
                                                                        disabled={!selected && count >= group.max}
                                                                        onChange={() =>
                                                                            update(line.id, {
                                                                                optionIds: selected
                                                                                    ? line.optionIds.filter(
                                                                                          (value) => value !== id,
                                                                                      )
                                                                                    : [...line.optionIds, id],
                                                                            })
                                                                        }
                                                                    />
                                                                    {entry.name} · {rupiah.format(Number(entry.amount))}
                                                                </label>
                                                            );
                                                        })}
                                                    </fieldset>
                                                );
                                            })}
                                            <div className="flex flex-wrap gap-3 sm:col-span-2">
                                                <button
                                                    type="button"
                                                    className="text-sm text-work-error underline"
                                                    aria-label={`Hapus ${product.name} dari keranjang`}
                                                    onClick={() =>
                                                        setLines((previous) =>
                                                            previous.filter((entry) => entry.id !== line.id),
                                                        )
                                                    }
                                                >
                                                    Hapus
                                                </button>
                                                {groups.length > 0 && (
                                                    <button
                                                        type="button"
                                                        disabled={lines.length >= 100}
                                                        className="text-sm text-work-forest underline"
                                                        onClick={() => addProduct(line.variant, true)}
                                                    >
                                                        Tambah dengan pilihan berbeda
                                                    </button>
                                                )}
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                            <label className="grid gap-1 text-sm">
                                Metode pembayaran
                                <select
                                    name="method"
                                    className={transactionFieldClass}
                                    value={method}
                                    onChange={(event) => setMethod(event.target.value)}
                                >
                                    <option value="CASH">Tunai</option>
                                    <option value="QRIS">QRIS</option>
                                </select>
                            </label>
                            {method === 'CASH' ? (
                                <label className="grid gap-1 text-sm">
                                    Uang diterima (Rp)
                                    <input
                                        name="tendered"
                                        required
                                        type="number"
                                        min="0"
                                        step="0.01"
                                        className={transactionFieldClass}
                                    />
                                </label>
                            ) : (
                                <label className="grid gap-1 text-sm">
                                    Referensi pembayaran QRIS yang diterima
                                    <input
                                        name="reference"
                                        required
                                        maxLength={120}
                                        className={transactionFieldClass}
                                    />
                                </label>
                            )}
                            <p className="text-sm font-semibold sm:col-span-2">Total pesanan {rupiah.format(total)}</p>
                            <div className="sm:col-span-2">
                                <button
                                    disabled={processing || lines.length === 0}
                                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold disabled:opacity-50"
                                >
                                    Simpan penjualan dan pembayaran
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}
