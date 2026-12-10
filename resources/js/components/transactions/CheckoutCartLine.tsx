import type { CheckoutOption, CheckoutProduct } from '../../types/transactions';
import { unitPrice } from '../../lib/pricing';
import { rupiah } from '../../lib/sales';
import { QuantityControl } from './QuantityControl';

export type CartLine = {
    id: number;
    variant: number;
    quantity: string;
    optionIds: number[];
};

export function CheckoutCartLine({
    line,
    product,
    options,
    canAddMore,
    onChange,
    onRemove,
    onAddSeparate,
}: {
    line: CartLine;
    product: CheckoutProduct;
    options: CheckoutOption[];
    canAddMore: boolean;
    onChange: (values: Partial<CartLine>) => void;
    onRemove: () => void;
    onAddSeparate: () => void;
}) {
    const groups = options.filter(
        (option, index) => options.findIndex((entry) => entry.groupId === option.groupId) === index,
    );
    return (
        <div className="grid gap-3 rounded-lg border border-work-line bg-white p-3">
            <div className="flex items-start justify-between gap-3">
                <div>
                    <p className="text-sm font-semibold">{product.name}</p>
                    <p className="text-sm text-work-muted">
                        {rupiah(String(unitPrice(product, Number(line.quantity))))} per satuan
                    </p>
                </div>
                <button
                    type="button"
                    className="text-sm text-work-error underline"
                    aria-label={`Hapus ${product.name} dari keranjang`}
                    onClick={onRemove}
                >
                    Hapus
                </button>
            </div>
            <QuantityControl
                name={product.name}
                quantity={line.quantity}
                step="0.0001"
                onChange={(quantity) => onChange({ quantity })}
                onRemove={onRemove}
            />
            {groups.map((group) => {
                const entries = options.filter((option) => option.groupId === group.groupId && option.id != null);
                const count = entries.filter(
                    (option) => option.id != null && line.optionIds.includes(option.id),
                ).length;
                return (
                    <fieldset key={group.groupId} className="space-y-2">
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
                                            onChange({
                                                optionIds: selected
                                                    ? line.optionIds.filter((value) => value !== id)
                                                    : [...line.optionIds, id],
                                            })
                                        }
                                    />
                                    {entry.name} · {rupiah(entry.amount)}
                                </label>
                            );
                        })}
                    </fieldset>
                );
            })}
            {groups.length > 0 && (
                <button
                    type="button"
                    disabled={!canAddMore}
                    className="justify-self-start text-sm text-work-forest underline"
                    onClick={onAddSeparate}
                >
                    Tambah dengan pilihan berbeda
                </button>
            )}
        </div>
    );
}
