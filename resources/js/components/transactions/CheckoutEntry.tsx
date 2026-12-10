import TransactionFeedback from './TransactionFeedback';
import type { Register, CheckoutProduct, CheckoutOption } from '../../types/transactions';
import { nextQuantity } from '../../lib/quantity';
import { unitPrice } from '../../lib/pricing';
import { rupiah, saleChannels } from '../../lib/sales';
import { useRememberedChoice } from '../../hooks/useRememberedChoice';
import { ProductCards } from './ProductCards';
import { ChoiceButtons } from './ChoiceButtons';
import { CheckoutCartLine, type CartLine } from './CheckoutCartLine';
import { CheckoutPayment } from './CheckoutPayment';
import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';

type Props = {
    division: number;
    retail: boolean;
    canManageShift: boolean;
    canManageLocations: boolean;
    code: string;
    registers: Register[];
    products: CheckoutProduct[];
    options: CheckoutOption[];
};
const channelOrder = ['DINE_IN', 'TAKEAWAY', 'DELIVERY', 'WALK_IN'];
const channelLabels: Record<string, string> = { ...saleChannels, DELIVERY: 'Ojol / pengantaran' };
const linkClass = 'font-semibold text-work-forest underline';

export default function CheckoutEntry({
    division,
    retail,
    code,
    registers,
    products,
    options,
    canManageShift,
    canManageLocations,
}: Props) {
    const [rememberedRegister, rememberRegister] = useRememberedChoice(`bathi:kasir:${division}:register`);
    const [rememberedChannel, rememberChannel] = useRememberedChoice(`bathi:kasir:${division}:channel`);
    const [lines, setLines] = useState<CartLine[]>([]);
    const [paying, setPaying] = useState(false);
    const [formVersion, setFormVersion] = useState(0);
    const active = registers.filter((entry) => entry.shiftId != null);
    const mine = active.filter((entry) => entry.mine);
    const register =
        active.find((entry) => String(entry.id) === rememberedRegister) ??
        (mine.length === 1 ? mine[0] : undefined) ??
        (active.length === 1 ? active[0] : undefined);
    const outletProducts = products.filter((entry) => entry.outletId === register?.outletId);
    const channels = channelOrder.filter((entry) => outletProducts.some((product) => product.channel === entry));
    const channel = channels.includes(rememberedChannel) ? rememberedChannel : (channels[0] ?? '');
    const offered = outletProducts.filter((entry) => entry.channel === channel);
    const ready = Boolean(register?.salesLocation) && offered.length > 0;

    const update = (id: number, values: Partial<CartLine>) =>
        setLines((previous) => previous.map((line) => (line.id === id ? { ...line, ...values } : line)));
    const remove = (id: number) => setLines((previous) => previous.filter((line) => line.id !== id));
    const addProduct = (variant: number, separate = false) => {
        setLines((previous) => {
            const existing = previous.findLast((line) => line.variant === variant);
            if (existing && !separate) {
                return previous.map((line) =>
                    line.id === existing.id ? { ...line, quantity: nextQuantity(line.quantity, 1) } : line,
                );
            }
            if (previous.length >= 100) return previous;
            const id = Math.max(0, ...previous.map((line) => line.id)) + 1;
            return [...previous, { id, variant, quantity: '1', optionIds: [] }];
        });
    };
    const chooseRegister = (value: string) => {
        rememberRegister(value);
        setLines([]);
        setPaying(false);
    };
    const chooseChannel = (value: string) => {
        rememberChannel(value);
        const available = new Set(outletProducts.filter((entry) => entry.channel === value).map((entry) => entry.id));
        setLines((previous) => previous.filter((line) => available.has(line.variant)));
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
    const showPayment = paying && lines.length > 0;

    return (
        <section className="space-y-4 rounded-xl border border-work-line bg-work-paper p-5">
            <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <h2 className="font-semibold">Penjualan baru</h2>
                {register && (
                    <p className="text-sm text-work-muted">
                        {register.name}
                        {register.salesLocation && <> · stok diambil dari {register.salesLocation}</>}
                    </p>
                )}
            </div>
            <TransactionFeedback operation="checkout" />
            {!active.length ? (
                <p className="text-sm text-work-muted">
                    Belum ada shift kasir yang dibuka di divisi ini. Buka shift dulu untuk mulai berjualan.{' '}
                    {canManageShift ? (
                        <Link href={`/transactions?business_id=${division}&module=shifts`} className={linkClass}>
                            Buka shift
                        </Link>
                    ) : (
                        'Minta supervisor membuka shift untukmu.'
                    )}
                </p>
            ) : (
                <>
                    {active.length > 1 && (
                        <div className="space-y-2">
                            <p className="text-sm">
                                {register
                                    ? 'Mesin kas'
                                    : 'Ada beberapa shift yang terbuka. Pilih mesin kas yang kamu pakai.'}
                            </p>
                            <ChoiceButtons
                                label="Mesin kas"
                                choices={active.map((entry) => ({ value: String(entry.id), label: entry.name }))}
                                value={register ? String(register.id) : ''}
                                onChange={chooseRegister}
                            />
                        </div>
                    )}
                    {register && !register.salesLocation && (
                        <p
                            role="alert"
                            className="rounded-lg border border-work-error-line bg-work-error-bg p-3 text-sm"
                        >
                            Outlet ini belum punya lokasi stok default penjualan, jadi produk belum bisa dijual.{' '}
                            {canManageLocations ? (
                                <>
                                    Atur di{' '}
                                    <Link
                                        href={`/master/ms_stock_locations?business_id=${division}`}
                                        className={linkClass}
                                    >
                                        Data master &gt; Lokasi stok
                                    </Link>{' '}
                                    dengan memilih &quot;Ya&quot; pada Default penjualan.
                                </>
                            ) : (
                                'Minta admin outlet mengaturnya di Data master > Lokasi stok.'
                            )}
                        </p>
                    )}
                    {register?.salesLocation && !outletProducts.length && (
                        <p className="text-sm text-work-muted">
                            Belum ada produk dengan harga jual untuk outlet ini. Tambahkan harga di Data master &gt;
                            Produk.
                        </p>
                    )}
                    {register?.salesLocation && channels.length > 1 && (
                        <ChoiceButtons
                            label="Cara pembelian"
                            large
                            choices={channels.map((entry) => ({ value: entry, label: channelLabels[entry] ?? entry }))}
                            value={channel}
                            onChange={chooseChannel}
                        />
                    )}
                    {ready && register && (
                        <Form
                            key={formVersion}
                            action="/transactions/checkouts"
                            method="post"
                            className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_24rem]"
                            onSubmitCapture={(event) => {
                                if (showPayment) return;
                                event.preventDefault();
                                event.stopPropagation();
                                if (lines.length) setPaying(true);
                            }}
                            onSuccess={(page) => {
                                if (page.flash.checkoutSuccess) {
                                    setLines([]);
                                    setPaying(false);
                                    setFormVersion((version) => version + 1);
                                }
                            }}
                        >
                            {({ processing }) => (
                                <>
                                    <input name="business_id" type="hidden" value={division} />
                                    <input name="code" type="hidden" value={code} />
                                    <input name="register_id" type="hidden" value={register.id} />
                                    <input name="shift_id" type="hidden" value={register.shiftId ?? 0} />
                                    <input name="channel" type="hidden" value={channel} />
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
                                    <ProductCards
                                        key={`${register.id}:${channel}`}
                                        items={offered.map((product) => ({
                                            ...product,
                                            detail:
                                                rupiah(product.amount) +
                                                (product.tiers.length ? ' · ada harga grosir' : ''),
                                        }))}
                                        label="Produk"
                                        quantities={quantities}
                                        onAdd={addProduct}
                                        autoFocusBarcode={retail}
                                        processing={processing}
                                        disabled={(id) => lines.length >= 100 && !quantities.has(id)}
                                    />
                                    <aside aria-label="Keranjang penjualan" className="space-y-3 lg:sticky lg:top-4">
                                        <h3 className="font-semibold">Keranjang</h3>
                                        {lines.length === 0 && (
                                            <p className="text-sm text-work-muted">Pilih kartu produk untuk memulai.</p>
                                        )}
                                        {lines.map((line) => {
                                            const product = offered.find((entry) => entry.id === line.variant);
                                            if (!product) return null;
                                            return (
                                                <CheckoutCartLine
                                                    key={line.id}
                                                    line={line}
                                                    product={product}
                                                    options={options.filter(
                                                        (option) => option.variantId === line.variant,
                                                    )}
                                                    canAddMore={lines.length < 100}
                                                    onChange={(values) => update(line.id, values)}
                                                    onRemove={() => remove(line.id)}
                                                    onAddSeparate={() => addProduct(line.variant, true)}
                                                />
                                            );
                                        })}
                                        {showPayment ? (
                                            <CheckoutPayment
                                                key={total}
                                                total={total}
                                                processing={processing}
                                                onBack={() => setPaying(false)}
                                            />
                                        ) : (
                                            <button
                                                type="button"
                                                disabled={lines.length === 0}
                                                onClick={() => setPaying(true)}
                                                className="flex min-h-12 w-full items-center justify-between rounded-lg bg-work-accent px-4 font-semibold disabled:opacity-50"
                                            >
                                                <span>Bayar</span>
                                                <span>{rupiah(String(total))}</span>
                                            </button>
                                        )}
                                    </aside>
                                </>
                            )}
                        </Form>
                    )}
                </>
            )}
        </section>
    );
}
