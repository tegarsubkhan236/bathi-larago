import type { ModifierGroup } from '../../types/master';

const field = 'min-h-10 min-w-0 rounded-lg border border-work-line bg-white px-3';

type StockChoice = { id: number; name: string; unit: string };
export type ModifierOptionDraft = {
    key: number;
    id: number;
    name: string;
    price: string;
    stockItemId: number;
    quantity: string;
};
export type ModifierGroupDraft = {
    key: number;
    id: number;
    name: string;
    required: boolean;
    multiple: boolean;
    options: ModifierOptionDraft[];
};

export function modifierDrafts(groups: ModifierGroup[], nextKey: () => number): ModifierGroupDraft[] {
    return groups.map((group) => ({
        key: nextKey(),
        id: group.id,
        name: group.name,
        required: group.min > 0,
        multiple: group.max > 1,
        options: group.options.map((option) => ({
            key: nextKey(),
            id: option.id,
            name: option.name,
            price: String(Number(option.price) || ''),
            stockItemId: option.stockItemId,
            quantity: option.quantity,
        })),
    }));
}

// The server expects min/max counts; the form asks two yes/no questions instead.
export function modifierPayload(groups: ModifierGroupDraft[]) {
    return groups.map((group) => ({
        id: group.id,
        name: group.name,
        min: group.required ? 1 : 0,
        max: group.multiple ? group.options.length : 1,
        options: group.options.map(({ id, name, price, stockItemId, quantity }) => ({
            id,
            name,
            price,
            stockItemId,
            quantity: stockItemId ? quantity : '',
        })),
    }));
}

export default function ModifierGroupsEditor({
    groups,
    stockItems,
    nextKey,
    onChange,
}: {
    groups: ModifierGroupDraft[];
    stockItems: StockChoice[];
    nextKey: () => number;
    onChange: (groups: ModifierGroupDraft[]) => void;
}) {
    const changeGroup = (key: number, changes: Partial<ModifierGroupDraft>) =>
        onChange(groups.map((group) => (group.key === key ? { ...group, ...changes } : group)));
    const changeOption = (group: ModifierGroupDraft, key: number, changes: Partial<ModifierOptionDraft>) =>
        changeGroup(group.key, {
            options: group.options.map((option) => (option.key === key ? { ...option, ...changes } : option)),
        });
    const blankOption = (): ModifierOptionDraft => ({
        key: nextKey(),
        id: 0,
        name: '',
        price: '',
        stockItemId: 0,
        quantity: '',
    });

    return (
        <div className="space-y-4">
            {groups.map((group, groupIndex) => (
                <fieldset key={group.key} className="space-y-3 rounded-lg border border-work-line bg-white p-4">
                    <legend className="sr-only">Grup pilihan {groupIndex + 1}</legend>
                    <div className="flex flex-wrap items-end gap-4">
                        <label className="grid gap-1 text-sm">
                            Nama grup *
                            <input
                                required
                                maxLength={120}
                                value={group.name}
                                onChange={(event) => changeGroup(group.key, { name: event.target.value })}
                                placeholder="Contoh: Level gula, Topping"
                                className={`${field} w-64`}
                            />
                        </label>
                        <label className="flex min-h-10 items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={group.required}
                                onChange={(event) => changeGroup(group.key, { required: event.target.checked })}
                            />
                            Wajib dipilih
                        </label>
                        <label className="flex min-h-10 items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={group.multiple}
                                onChange={(event) => changeGroup(group.key, { multiple: event.target.checked })}
                            />
                            Boleh pilih lebih dari satu
                        </label>
                        <button
                            type="button"
                            onClick={() => onChange(groups.filter((entry) => entry.key !== group.key))}
                            className="ml-auto min-h-10 text-sm font-semibold text-work-error underline"
                        >
                            Hapus grup
                        </button>
                    </div>
                    <div className="overflow-x-auto rounded-lg border border-work-line">
                        <table className="w-full min-w-max border-collapse text-left text-sm">
                            <thead className="bg-work-mist">
                                <tr>
                                    <th scope="col" className="px-3 py-2">
                                        Pilihan
                                    </th>
                                    <th scope="col" className="px-3 py-2 text-right">
                                        Tambahan harga (Rp)
                                    </th>
                                    <th scope="col" className="px-3 py-2">
                                        Memakai bahan stok
                                    </th>
                                    <th scope="col" className="px-3 py-2 text-right">
                                        Jumlah per porsi
                                    </th>
                                    <th scope="col" className="px-3 py-2">
                                        <span className="sr-only">Tindakan</span>
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-work-line">
                                {group.options.map((option, optionIndex) => {
                                    const unit = stockItems.find((item) => item.id === option.stockItemId)?.unit;
                                    const label = `${group.name || `grup ${groupIndex + 1}`} pilihan ${optionIndex + 1}`;
                                    return (
                                        <tr key={option.key}>
                                            <td className="px-3 py-2">
                                                <input
                                                    required
                                                    aria-label={`Nama ${label}`}
                                                    maxLength={120}
                                                    value={option.name}
                                                    onChange={(event) =>
                                                        changeOption(group, option.key, { name: event.target.value })
                                                    }
                                                    placeholder="Contoh: Extra shot"
                                                    className={`${field} w-48`}
                                                />
                                            </td>
                                            <td className="px-3 py-2">
                                                <input
                                                    type="number"
                                                    min="0"
                                                    step="0.01"
                                                    aria-label={`Tambahan harga ${label}`}
                                                    value={option.price}
                                                    onChange={(event) =>
                                                        changeOption(group, option.key, { price: event.target.value })
                                                    }
                                                    placeholder="0"
                                                    className={`${field} w-32 text-right`}
                                                />
                                            </td>
                                            <td className="px-3 py-2">
                                                <select
                                                    aria-label={`Bahan stok ${label}`}
                                                    value={option.stockItemId || ''}
                                                    onChange={(event) =>
                                                        changeOption(group, option.key, {
                                                            stockItemId: Number(event.target.value || 0),
                                                        })
                                                    }
                                                    className={`${field} w-52`}
                                                >
                                                    <option value="">Tidak memakai stok</option>
                                                    {stockItems.map((item) => (
                                                        <option key={item.id} value={item.id}>
                                                            {item.id < 0 ? `${item.name} (baru)` : item.name}
                                                        </option>
                                                    ))}
                                                </select>
                                            </td>
                                            <td className="px-3 py-2">
                                                {option.stockItemId ? (
                                                    <span className="flex items-center justify-end gap-2">
                                                        <input
                                                            required
                                                            type="number"
                                                            min="0.000001"
                                                            step="0.000001"
                                                            aria-label={`Jumlah bahan ${label}`}
                                                            value={option.quantity}
                                                            onChange={(event) =>
                                                                changeOption(group, option.key, {
                                                                    quantity: event.target.value,
                                                                })
                                                            }
                                                            className={`${field} w-28 text-right`}
                                                        />
                                                        <span className="w-10 text-work-muted">{unit}</span>
                                                    </span>
                                                ) : (
                                                    <span className="block text-right text-work-muted">—</span>
                                                )}
                                            </td>
                                            <td className="px-3 py-2 text-right">
                                                <button
                                                    type="button"
                                                    disabled={group.options.length === 1}
                                                    onClick={() =>
                                                        changeGroup(group.key, {
                                                            options: group.options.filter(
                                                                (entry) => entry.key !== option.key,
                                                            ),
                                                        })
                                                    }
                                                    className="text-sm font-semibold text-work-error underline disabled:opacity-40"
                                                >
                                                    Hapus
                                                </button>
                                            </td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                    </div>
                    <button
                        type="button"
                        disabled={group.options.length >= 50}
                        onClick={() => changeGroup(group.key, { options: [...group.options, blankOption()] })}
                        className="rounded-lg border border-work-line px-4 py-2 text-sm font-semibold disabled:opacity-50"
                    >
                        Tambah pilihan
                    </button>
                </fieldset>
            ))}
            <button
                type="button"
                disabled={groups.length >= 20}
                onClick={() =>
                    onChange([
                        ...groups,
                        {
                            key: nextKey(),
                            id: 0,
                            name: '',
                            required: false,
                            multiple: false,
                            options: [blankOption()],
                        },
                    ])
                }
                className="rounded-lg border border-work-line px-4 py-2 text-sm font-semibold disabled:opacity-50"
            >
                Tambah grup pilihan
            </button>
        </div>
    );
}
