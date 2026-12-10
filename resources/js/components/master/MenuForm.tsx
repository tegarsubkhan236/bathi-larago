import { useForm } from '@inertiajs/react';
import { useRef, useState, type FormEvent } from 'react';
import type { MasterCategory, MenuStockItem } from '../../types/master';
import type { NavigationOutlet } from '../../types/workspace';
import ModifierGroupsEditor, { modifierPayload, type ModifierGroupDraft } from './ModifierGroupsEditor';

const field = 'min-h-10 min-w-0 rounded-lg border border-work-line bg-white px-3';
const channels = [
    { code: 'DINE_IN', label: 'Makan di tempat' },
    { code: 'TAKEAWAY', label: 'Bawa pulang' },
    { code: 'DELIVERY', label: 'Pengantaran' },
    { code: 'WALK_IN', label: 'Pembelian langsung' },
];

type Ingredient = { key: number; stockItemId: number; quantity: string };
type Variant = {
    key: number;
    name: string;
    price: string;
    channelPrices: Record<string, string>;
    ingredients: Ingredient[];
    modifiers: ModifierGroupDraft[];
};

export default function MenuForm({
    businessId,
    outletId,
    outlets,
    categories,
    stockItems,
}: {
    businessId: number;
    outletId: number;
    outlets: NavigationOutlet[];
    categories: MasterCategory[];
    stockItems: MenuStockItem[];
}) {
    const keys = useRef(1);
    const blank = (): Variant => ({
        key: keys.current++,
        name: '',
        price: '',
        channelPrices: {},
        ingredients: [],
        modifiers: [],
    });
    const [outlet, setOutlet] = useState(outletId || (outlets.length === 1 ? outlets[0].id : 0));
    const [newCategory, setNewCategory] = useState(false);
    const [perChannel, setPerChannel] = useState(false);
    const [newStock, setNewStock] = useState<MenuStockItem[]>([]);
    const [variants, setVariants] = useState<Variant[]>(() => [blank()]);
    const form = useForm({ name: '', category_id: '', new_category: '', brand_name: '', code: '' });
    const outletCategories = categories.filter((category) => category.outletId === outlet);
    const outletStock = [...stockItems.filter((item) => item.outletId === outlet), ...newStock];
    const single = variants.length === 1;

    const change = (key: number, changes: Partial<Variant>) =>
        setVariants(variants.map((variant) => (variant.key === key ? { ...variant, ...changes } : variant)));
    const pricesOf = (variant: Variant) =>
        channels
            .map(({ code }) => ({
                channel: code,
                amount: perChannel ? (variant.channelPrices[code] ?? '') : variant.price,
            }))
            .filter((price) => price.amount !== '');

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.transform((data) => ({
            business_id: businessId,
            outlet_id: outlet,
            name: data.name,
            code: data.code,
            brand_name: data.brand_name,
            category_id: newCategory ? 0 : Number(data.category_id || 0),
            new_category: newCategory ? data.new_category : '',
            new_stock_items: newStock
                .filter((item) =>
                    variants.some(
                        (variant) =>
                            variant.ingredients.some((row) => row.stockItemId === item.id) ||
                            variant.modifiers.some((group) =>
                                group.options.some((option) => option.stockItemId === item.id),
                            ),
                    ),
                )
                .map((item) => ({ ref: item.id, name: item.name, unit: item.unit })),
            variants: variants.map((variant) => ({
                name: variant.name,
                prices: pricesOf(variant),
                ingredients: variant.ingredients
                    .filter((row) => row.stockItemId !== 0)
                    .map(({ stockItemId, quantity }) => ({ stockItemId, quantity })),
                modifiers: modifierPayload(variant.modifiers),
            })),
        }));
        form.post('/menus');
    }

    return (
        <form onSubmit={submit} className="space-y-6">
            <section className="grid gap-4 rounded-xl border border-work-line bg-work-paper p-5 sm:grid-cols-2">
                <h2 className="text-xl font-semibold sm:col-span-2">Informasi menu</h2>
                {outletId === 0 && (
                    <label className="grid gap-1 text-sm">
                        Outlet *
                        <select
                            required
                            value={outlet || ''}
                            onChange={(event) => {
                                setOutlet(Number(event.target.value));
                                form.setData('category_id', '');
                                setVariants(
                                    variants.map((variant) => ({ ...variant, ingredients: [], modifiers: [] })),
                                );
                                setNewStock([]);
                            }}
                            className={field}
                        >
                            <option value="">Pilih outlet</option>
                            {outlets.map((entry) => (
                                <option key={entry.id} value={entry.id}>
                                    {entry.name}
                                </option>
                            ))}
                        </select>
                    </label>
                )}
                <label className="grid gap-1 text-sm">
                    Nama menu *
                    <input
                        required
                        maxLength={180}
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                        placeholder="Contoh: Es Kopi Susu"
                        className={field}
                    />
                </label>
                <div className="grid gap-1 text-sm">
                    <label htmlFor="menu-category">Kategori</label>
                    {newCategory ? (
                        <input
                            id="menu-category"
                            required
                            maxLength={120}
                            value={form.data.new_category}
                            onChange={(event) => form.setData('new_category', event.target.value)}
                            placeholder="Nama kategori baru"
                            className={field}
                        />
                    ) : (
                        <select
                            id="menu-category"
                            value={form.data.category_id}
                            onChange={(event) => form.setData('category_id', event.target.value)}
                            className={field}
                        >
                            <option value="">Tanpa kategori</option>
                            {outletCategories.map((category) => (
                                <option key={category.id} value={category.id}>
                                    {category.name}
                                </option>
                            ))}
                        </select>
                    )}
                    <button
                        type="button"
                        onClick={() => setNewCategory(!newCategory)}
                        className="w-fit text-xs font-semibold text-work-forest underline"
                    >
                        {newCategory ? 'Pilih kategori yang ada' : '+ Kategori baru'}
                    </button>
                </div>
            </section>

            <section className="space-y-4 rounded-xl border border-work-line bg-work-paper p-5">
                <div className="flex flex-wrap items-end justify-between gap-3">
                    <div>
                        <h2 className="text-xl font-semibold">Ukuran & harga</h2>
                        <p className="mt-1 text-sm text-work-muted">
                            Kosongkan nama jika menu hanya punya satu ukuran. Tambah baris untuk ukuran lain.
                        </p>
                    </div>
                    <label className="flex items-center gap-2 text-sm">
                        <input
                            type="checkbox"
                            checked={perChannel}
                            onChange={(event) => setPerChannel(event.target.checked)}
                        />
                        Harga beda per cara beli
                    </label>
                </div>
                <div className="overflow-x-auto rounded-lg border border-work-line">
                    <table className="w-full min-w-max border-collapse text-left text-sm">
                        <thead className="bg-work-mist">
                            <tr>
                                <th scope="col" className="px-3 py-2">
                                    Nama ukuran
                                </th>
                                {perChannel ? (
                                    channels.map((channel) => (
                                        <th key={channel.code} scope="col" className="px-3 py-2 text-right">
                                            {channel.label}
                                        </th>
                                    ))
                                ) : (
                                    <th scope="col" className="px-3 py-2 text-right">
                                        Harga (Rp, semua cara beli)
                                    </th>
                                )}
                                <th scope="col" className="px-3 py-2">
                                    <span className="sr-only">Tindakan</span>
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-work-line">
                            {variants.map((variant, index) => (
                                <tr key={variant.key}>
                                    <td className="px-3 py-2">
                                        <input
                                            required={!single}
                                            aria-label={`Nama ukuran ${index + 1}`}
                                            maxLength={120}
                                            value={variant.name}
                                            onChange={(event) => change(variant.key, { name: event.target.value })}
                                            placeholder={single ? 'Default' : 'Contoh: Large'}
                                            className={`${field} w-44`}
                                        />
                                    </td>
                                    {perChannel ? (
                                        channels.map((channel) => (
                                            <td key={channel.code} className="px-3 py-2">
                                                <input
                                                    type="number"
                                                    min="0"
                                                    step="0.01"
                                                    aria-label={`Harga ${channel.label} ukuran ${index + 1}`}
                                                    value={variant.channelPrices[channel.code] ?? ''}
                                                    onChange={(event) =>
                                                        change(variant.key, {
                                                            channelPrices: {
                                                                ...variant.channelPrices,
                                                                [channel.code]: event.target.value,
                                                            },
                                                        })
                                                    }
                                                    className={`${field} w-32 text-right`}
                                                />
                                            </td>
                                        ))
                                    ) : (
                                        <td className="px-3 py-2">
                                            <input
                                                type="number"
                                                min="0"
                                                step="0.01"
                                                aria-label={`Harga ukuran ${index + 1}`}
                                                value={variant.price}
                                                onChange={(event) => change(variant.key, { price: event.target.value })}
                                                className={`${field} w-40 text-right`}
                                            />
                                        </td>
                                    )}
                                    <td className="px-3 py-2 text-right">
                                        {!single && (
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    setVariants(variants.filter((entry) => entry.key !== variant.key))
                                                }
                                                className="text-sm font-semibold text-work-error underline"
                                            >
                                                Hapus
                                            </button>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                <button
                    type="button"
                    disabled={variants.length >= 20}
                    onClick={() => setVariants([...variants, blank()])}
                    className="rounded-lg border border-work-line px-4 py-2 text-sm font-semibold"
                >
                    Tambah ukuran
                </button>
            </section>

            <section className="space-y-4 rounded-xl border border-work-line bg-work-paper p-5">
                <div>
                    <h2 className="text-xl font-semibold">Resep (opsional)</h2>
                    <p className="mt-1 text-sm text-work-muted">
                        Jumlah bahan untuk satu porsi. Bahan yang belum ada bisa dibuat langsung dari daftar bahan. Stok
                        bahan berkurang otomatis saat menu terjual.
                    </p>
                </div>
                {!outlet ? (
                    <p className="text-sm text-work-muted">Pilih outlet untuk mengisi resep.</p>
                ) : (
                    variants.map((variant, index) => (
                        <RecipeTable
                            key={variant.key}
                            title={single ? 'Bahan' : `Bahan untuk ${variant.name || `ukuran ${index + 1}`}`}
                            rows={variant.ingredients}
                            stockItems={outletStock}
                            nextKey={() => keys.current++}
                            onCreateStock={(name, unit) => {
                                const id = -(newStock.length + 1);
                                setNewStock([...newStock, { id, outletId: outlet, name, unit }]);
                                return id;
                            }}
                            onChange={(ingredients) => change(variant.key, { ingredients })}
                            copyFrom={
                                index > 0 && variants[0].ingredients.length > 0
                                    ? () =>
                                          change(variant.key, {
                                              ingredients: variants[0].ingredients.map((row) => ({
                                                  ...row,
                                                  key: keys.current++,
                                              })),
                                          })
                                    : undefined
                            }
                        />
                    ))
                )}
            </section>

            <section className="space-y-4 rounded-xl border border-work-line bg-work-paper p-5">
                <div>
                    <h2 className="text-xl font-semibold">Pilihan tambahan (opsional)</h2>
                    <p className="mt-1 text-sm text-work-muted">
                        Pilihan yang ditanyakan kasir, misalnya level gula atau topping. Jika pilihan memakai bahan
                        stok, isi jumlahnya agar stok ikut berkurang saat terjual.
                    </p>
                </div>
                {!outlet ? (
                    <p className="text-sm text-work-muted">Pilih outlet untuk mengisi pilihan tambahan.</p>
                ) : (
                    variants.map((variant, index) => (
                        <div key={variant.key} className="space-y-2">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                {!single && (
                                    <h3 className="text-sm font-semibold">
                                        Untuk {variant.name || `ukuran ${index + 1}`}
                                    </h3>
                                )}
                                {index > 0 && variants[0].modifiers.length > 0 && (
                                    <button
                                        type="button"
                                        onClick={() =>
                                            change(variant.key, {
                                                modifiers: variants[0].modifiers.map((group) => ({
                                                    ...group,
                                                    key: keys.current++,
                                                    options: group.options.map((option) => ({
                                                        ...option,
                                                        key: keys.current++,
                                                    })),
                                                })),
                                            })
                                        }
                                        className="text-sm font-semibold text-work-forest underline"
                                    >
                                        Salin dari ukuran pertama
                                    </button>
                                )}
                            </div>
                            <ModifierGroupsEditor
                                groups={variant.modifiers}
                                stockItems={outletStock}
                                nextKey={() => keys.current++}
                                onChange={(modifiers) => change(variant.key, { modifiers })}
                            />
                        </div>
                    ))
                )}
            </section>

            <details className="rounded-xl border border-work-line bg-work-paper p-5">
                <summary className="cursor-pointer text-sm font-semibold">Pengaturan lanjutan</summary>
                <div className="mt-4 grid gap-4 sm:grid-cols-2">
                    <label className="grid gap-1 text-sm">
                        Kode menu
                        <input
                            maxLength={40}
                            value={form.data.code}
                            onChange={(event) => form.setData('code', event.target.value)}
                            placeholder="Otomatis dari nama"
                            className={field}
                        />
                    </label>
                    <label className="grid gap-1 text-sm">
                        Merek
                        <input
                            maxLength={120}
                            value={form.data.brand_name}
                            onChange={(event) => form.setData('brand_name', event.target.value)}
                            className={field}
                        />
                    </label>
                </div>
            </details>

            <button
                disabled={form.processing || !outlet}
                className="min-h-11 rounded-lg bg-work-accent px-6 text-sm font-semibold text-work-night disabled:opacity-50"
            >
                Simpan menu
            </button>
        </form>
    );
}

function RecipeTable({
    title,
    rows,
    stockItems,
    nextKey,
    onChange,
    onCreateStock,
    copyFrom,
}: {
    title: string;
    rows: Ingredient[];
    stockItems: MenuStockItem[];
    nextKey: () => number;
    onChange: (rows: Ingredient[]) => void;
    onCreateStock: (name: string, unit: string) => number;
    copyFrom?: () => void;
}) {
    const [creating, setCreating] = useState<number | null>(null);
    const [draft, setDraft] = useState({ name: '', unit: '' });
    const update = (key: number, changes: Partial<Ingredient>) =>
        onChange(rows.map((row) => (row.key === key ? { ...row, ...changes } : row)));
    return (
        <div className="space-y-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h3 className="text-sm font-semibold">{title}</h3>
                {copyFrom && (
                    <button
                        type="button"
                        onClick={copyFrom}
                        className="text-sm font-semibold text-work-forest underline"
                    >
                        Salin dari ukuran pertama
                    </button>
                )}
            </div>
            {rows.length > 0 && (
                <div className="overflow-x-auto rounded-lg border border-work-line">
                    <table className="w-full min-w-max border-collapse text-left text-sm">
                        <thead className="bg-work-mist">
                            <tr>
                                <th scope="col" className="px-3 py-2">
                                    Bahan
                                </th>
                                <th scope="col" className="px-3 py-2 text-right">
                                    Jumlah per porsi
                                </th>
                                <th scope="col" className="px-3 py-2">
                                    Satuan
                                </th>
                                <th scope="col" className="px-3 py-2">
                                    <span className="sr-only">Tindakan</span>
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-work-line">
                            {rows.map((row) => (
                                <tr key={row.key}>
                                    <td className="px-3 py-2">
                                        <select
                                            required
                                            aria-label="Bahan"
                                            value={row.stockItemId || ''}
                                            onChange={(event) => {
                                                if (event.target.value === 'new') return setCreating(row.key);
                                                update(row.key, { stockItemId: Number(event.target.value) });
                                            }}
                                            className={`${field} w-56`}
                                        >
                                            <option value="">Pilih barang stok</option>
                                            <option value="new">+ Buat bahan baru…</option>
                                            {stockItems.map((item) => (
                                                <option
                                                    key={item.id}
                                                    value={item.id}
                                                    disabled={rows.some(
                                                        (other) =>
                                                            other.key !== row.key && other.stockItemId === item.id,
                                                    )}
                                                >
                                                    {item.id < 0 ? `${item.name} (baru)` : item.name}
                                                </option>
                                            ))}
                                        </select>
                                    </td>
                                    <td className="px-3 py-2">
                                        <input
                                            required
                                            aria-label="Jumlah per porsi"
                                            type="number"
                                            min="0.000001"
                                            step="0.000001"
                                            value={row.quantity}
                                            onChange={(event) => update(row.key, { quantity: event.target.value })}
                                            className={`${field} w-32 text-right`}
                                        />
                                    </td>
                                    <td className="px-3 py-2 text-work-muted">
                                        {stockItems.find((item) => item.id === row.stockItemId)?.unit ?? '—'}
                                    </td>
                                    <td className="px-3 py-2 text-right">
                                        <button
                                            type="button"
                                            onClick={() => onChange(rows.filter((entry) => entry.key !== row.key))}
                                            className="text-sm font-semibold text-work-error underline"
                                        >
                                            Hapus
                                        </button>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            {creating !== null && (
                <div className="flex flex-wrap items-end gap-3 rounded-lg border border-work-line bg-work-mist p-3">
                    <label className="grid gap-1 text-sm">
                        Nama bahan baru
                        <input
                            value={draft.name}
                            maxLength={180}
                            onChange={(event) => setDraft({ ...draft, name: event.target.value })}
                            placeholder="Contoh: Susu UHT"
                            className={field}
                        />
                    </label>
                    <label className="grid gap-1 text-sm">
                        Satuan
                        <input
                            list="menu-units"
                            value={draft.unit}
                            maxLength={20}
                            onChange={(event) => setDraft({ ...draft, unit: event.target.value })}
                            placeholder="ML"
                            className={`${field} w-28`}
                        />
                        <datalist id="menu-units">
                            {['GR', 'KG', 'ML', 'L', 'PCS'].map((unit) => (
                                <option key={unit} value={unit} />
                            ))}
                        </datalist>
                    </label>
                    <button
                        type="button"
                        disabled={!draft.name.trim() || !/^[A-Za-z]{1,20}$/.test(draft.unit)}
                        onClick={() => {
                            update(creating, {
                                stockItemId: onCreateStock(draft.name.trim(), draft.unit.toUpperCase()),
                            });
                            setCreating(null);
                            setDraft({ name: '', unit: '' });
                        }}
                        className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold text-work-night disabled:opacity-50"
                    >
                        Buat bahan
                    </button>
                    <button type="button" onClick={() => setCreating(null)} className="text-sm font-semibold underline">
                        Batal
                    </button>
                </div>
            )}
            <button
                type="button"
                onClick={() => onChange([...rows, { key: nextKey(), stockItemId: 0, quantity: '' }])}
                className="rounded-lg border border-work-line px-4 py-2 text-sm font-semibold disabled:opacity-50"
            >
                Tambah bahan
            </button>
        </div>
    );
}
