import { nextQuantity } from '../../lib/quantity';

export function QuantityControl({
    name,
    label = 'Jumlah',
    quantity,
    onChange,
    onRemove,
    step,
    allowZero = false,
    max,
}: {
    name: string;
    label?: string;
    quantity: string;
    onChange: (value: string) => void;
    onRemove?: () => void;
    step: string;
    allowZero?: boolean;
    max?: number;
}) {
    const minimum = allowZero ? 0 : Number(step);
    const button =
        'grid min-h-10 w-10 shrink-0 place-items-center rounded-md border border-work-line bg-work-mist text-lg font-semibold disabled:opacity-40';
    return (
        <div className="grid gap-1 text-sm">
            <span>{label}</span>
            <div className="flex items-center gap-1">
                <button
                    type="button"
                    aria-label={`Kurangi jumlah ${name}`}
                    className={button}
                    disabled={allowZero ? Number(quantity) <= 0 : !onRemove && Number(quantity) <= minimum}
                    onClick={() => {
                        if (!allowZero && onRemove && Number(quantity) <= 1) onRemove();
                        else onChange(nextQuantity(quantity, -1, minimum, max));
                    }}
                >
                    −
                </button>
                <input
                    type="number"
                    aria-label={`${label} ${name}`}
                    required
                    min={minimum}
                    max={max}
                    step={step}
                    value={quantity}
                    onChange={(event) => onChange(event.target.value)}
                    className="min-h-10 w-24 rounded-md border border-work-line bg-white px-2 text-center"
                />
                <button
                    type="button"
                    aria-label={`Tambah jumlah ${name}`}
                    className={button}
                    disabled={max != null && Number(quantity) >= max}
                    onClick={() => onChange(nextQuantity(quantity, 1, minimum, max))}
                >
                    +
                </button>
            </div>
        </div>
    );
}
