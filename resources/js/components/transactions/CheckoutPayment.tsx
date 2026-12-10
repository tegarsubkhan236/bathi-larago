import { useState } from 'react';
import { transactionFieldClass } from '../../lib/transactionStyles';
import { rupiah } from '../../lib/sales';
import { ChoiceButtons } from './ChoiceButtons';

const methods = [
    { value: 'CASH', label: 'Tunai' },
    { value: 'QRIS', label: 'QRIS' },
];

// Common notes a customer hands over: the exact total, the next round amounts, then 50rb and 100rb.
export function quickAmounts(total: number): number[] {
    const roundUp = (step: number) => Math.ceil(total / step) * step;
    const amounts = [roundUp(5000), roundUp(10000), 50000, 100000].filter((amount) => amount > total);
    return [total, ...new Set(amounts)].sort((a, b) => a - b).slice(0, 4);
}

export function CheckoutPayment({
    total,
    processing,
    onBack,
}: {
    total: number;
    processing: boolean;
    onBack: () => void;
}) {
    const [method, setMethod] = useState('CASH');
    const [tendered, setTendered] = useState(String(total));
    const received = Number(tendered);
    const change = received - total;
    const short = method === 'CASH' && (tendered === '' || change < 0);
    return (
        <section aria-label="Pembayaran" className="space-y-3 rounded-lg border border-work-forest bg-white p-3">
            <div className="flex items-baseline justify-between gap-3">
                <h3 className="font-semibold">Pembayaran</h3>
                <p className="text-lg font-semibold">{rupiah(String(total))}</p>
            </div>
            <input type="hidden" name="method" value={method} />
            <ChoiceButtons label="Metode pembayaran" choices={methods} value={method} onChange={setMethod} />
            {method === 'CASH' ? (
                <>
                    <div className="flex flex-wrap gap-2" role="group" aria-label="Uang diterima cepat">
                        {quickAmounts(total).map((amount) => (
                            <button
                                key={amount}
                                type="button"
                                onClick={() => setTendered(String(amount))}
                                aria-pressed={received === amount}
                                className="min-h-10 rounded-lg border border-work-line bg-work-mist px-3 text-sm font-semibold aria-pressed:border-work-forest aria-pressed:bg-work-accent"
                            >
                                {amount === total ? 'Uang pas' : rupiah(String(amount))}
                            </button>
                        ))}
                    </div>
                    <label className="grid gap-1 text-sm">
                        Uang diterima (Rp)
                        <input
                            name="tendered"
                            required
                            type="number"
                            min={total}
                            step="0.01"
                            inputMode="decimal"
                            value={tendered}
                            onChange={(event) => setTendered(event.target.value)}
                            className={transactionFieldClass}
                        />
                    </label>
                    <p className={`text-sm font-semibold ${short ? 'text-work-error' : 'text-work-forest'}`}>
                        {short
                            ? `Uang kurang ${rupiah(String(Math.max(0, -change)))}`
                            : `Kembalian ${rupiah(String(change))}`}
                    </p>
                </>
            ) : (
                <label className="grid gap-1 text-sm">
                    Referensi pembayaran QRIS
                    <input
                        name="reference"
                        required
                        maxLength={120}
                        autoFocus
                        placeholder="Lihat di bukti bayar pelanggan"
                        className={transactionFieldClass}
                    />
                </label>
            )}
            <div className="flex flex-wrap gap-2">
                <button
                    disabled={processing || short}
                    className="min-h-11 flex-1 rounded-lg bg-work-accent px-4 text-sm font-semibold disabled:opacity-50"
                >
                    {processing ? 'Menyimpan…' : 'Selesaikan penjualan'}
                </button>
                <button
                    type="button"
                    onClick={onBack}
                    className="min-h-11 rounded-lg border border-work-line px-4 text-sm font-semibold"
                >
                    Kembali
                </button>
            </div>
        </section>
    );
}
