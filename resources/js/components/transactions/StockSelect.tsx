import { transactionFieldClass } from '../../lib/transactionStyles';
import type { StockChoice } from '../../types/transactions';

export default function StockSelect({
    label,
    name,
    options,
    onChange,
    disabled,
}: {
    label: string;
    name: string;
    options: StockChoice[];
    onChange?: (value: string) => void;
    disabled?: boolean;
}) {
    return (
        <label className="grid gap-1 text-sm">
            {label}
            <select
                required
                name={name}
                defaultValue=""
                disabled={disabled}
                onChange={(event) => onChange?.(event.target.value)}
                className={transactionFieldClass}
            >
                <option value="">Pilih {label.toLowerCase()}</option>
                {options.map((entry) => (
                    <option key={entry.id} value={entry.id}>
                        {entry.name}
                    </option>
                ))}
            </select>
        </label>
    );
}
