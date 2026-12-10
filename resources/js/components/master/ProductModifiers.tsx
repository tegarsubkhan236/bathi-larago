import { useForm, usePage } from '@inertiajs/react';
import { useRef, useState, type FormEvent } from 'react';
import type { ModifierGroup, RecipeData, RecordRow } from '../../types/master';
import ModifierGroupsEditor, { modifierDrafts, modifierPayload } from './ModifierGroupsEditor';

const field = 'min-h-10 min-w-0 rounded-lg border border-work-line bg-white px-3';
const money = (value: string) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(
        Number(value) || 0,
    );

function choiceRule(group: ModifierGroup) {
    const required = group.min > 0 ? 'Wajib' : 'Opsional';
    return group.max > 1 ? `${required}, boleh lebih dari satu` : `${required}, pilih satu`;
}

export default function ProductModifiers({
    businessId,
    outletId,
    productId,
    variants,
    groups,
    stockItems,
}: {
    businessId: number;
    outletId: number;
    productId: number | string;
    variants: RecordRow[];
    groups: ModifierGroup[];
    stockItems?: RecipeData['stockItems'];
}) {
    const { flash } = usePage();
    const [variantId, setVariantId] = useState(Number(variants[0]?.id ?? 0));
    const [editing, setEditing] = useState(false);
    const selected = groups.filter((group) => group.variantId === variantId);

    return (
        <section
            aria-labelledby="modifiers-title"
            className="space-y-4 rounded-xl border border-work-line bg-work-paper p-5"
        >
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 id="modifiers-title" className="font-[Georgia,serif] text-2xl">
                        Pilihan tambahan
                    </h2>
                    <p className="mt-1 max-w-2xl text-sm text-work-muted">
                        Pilihan yang ditanyakan kasir saat menu ini dijual, misalnya level gula atau topping. Jika
                        pilihan memakai bahan stok, stok bahan itu ikut berkurang saat terjual.
                    </p>
                </div>
                {stockItems && variantId > 0 && !editing && (
                    <button
                        type="button"
                        onClick={() => setEditing(true)}
                        className="min-h-10 rounded-lg border border-work-line bg-work-paper px-3.5 text-sm font-semibold text-work-forest hover:bg-work-mist"
                    >
                        {selected.length ? 'Ubah pilihan tambahan' : 'Tambah pilihan tambahan'}
                    </button>
                )}
            </div>
            {typeof flash?.modifierSuccess === 'string' && <p role="status">{flash.modifierSuccess}</p>}
            {typeof flash?.modifierError === 'string' && (
                <p role="alert" className="text-sm text-work-error">
                    {flash.modifierError}
                </p>
            )}
            {variants.length > 1 && (
                <label className="grid w-fit gap-1 text-sm">
                    Ukuran / varian
                    <select
                        className={field}
                        value={variantId}
                        disabled={editing}
                        onChange={(event) => setVariantId(Number(event.target.value))}
                    >
                        {variants.map((variant) => (
                            <option key={String(variant.id)} value={Number(variant.id)}>
                                {String(variant.name)}
                            </option>
                        ))}
                    </select>
                </label>
            )}
            {variantId === 0 ? (
                <p className="text-sm text-work-muted">Tambahkan varian terlebih dahulu.</p>
            ) : editing && stockItems ? (
                <ModifiersForm
                    businessId={businessId}
                    outletId={outletId}
                    productId={productId}
                    variantId={variantId}
                    groups={selected}
                    stockItems={stockItems}
                    onDone={() => setEditing(false)}
                />
            ) : selected.length === 0 ? (
                <p className="text-sm text-work-muted">Belum ada pilihan tambahan untuk varian ini.</p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-work-line">
                    <table className="w-full min-w-max text-left text-sm">
                        <thead className="bg-work-mist text-work-forest">
                            <tr>
                                <th scope="col" className="px-3 py-2">
                                    Grup
                                </th>
                                <th scope="col" className="px-3 py-2">
                                    Pilihan
                                </th>
                                <th scope="col" className="px-3 py-2 text-right">
                                    Tambahan harga
                                </th>
                                <th scope="col" className="px-3 py-2">
                                    Bahan stok
                                </th>
                                <th scope="col" className="px-3 py-2 text-right">
                                    Jumlah per porsi
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-work-line">
                            {selected.flatMap((group) =>
                                group.options.map((option, index) => (
                                    <tr key={option.id}>
                                        {index === 0 && (
                                            <td rowSpan={group.options.length} className="px-3 py-2 align-top">
                                                <div className="font-semibold">{group.name}</div>
                                                <div className="text-xs text-work-muted">{choiceRule(group)}</div>
                                            </td>
                                        )}
                                        <td className="px-3 py-2">{option.name}</td>
                                        <td className="px-3 py-2 text-right font-semibold tabular-nums">
                                            +{money(option.price)}
                                        </td>
                                        <td className="px-3 py-2">
                                            {option.stockName || <span className="text-work-muted">—</span>}
                                        </td>
                                        <td className="px-3 py-2 text-right tabular-nums">
                                            {option.stockItemId ? `${option.quantity} ${option.stockUnit ?? ''}` : '—'}
                                        </td>
                                    </tr>
                                )),
                            )}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    );
}

function ModifiersForm({
    businessId,
    outletId,
    productId,
    variantId,
    groups,
    stockItems,
    onDone,
}: {
    businessId: number;
    outletId: number;
    productId: number | string;
    variantId: number;
    groups: ModifierGroup[];
    stockItems: RecipeData['stockItems'];
    onDone: () => void;
}) {
    const keys = useRef(1);
    const nextKey = () => keys.current++;
    const [drafts, setDrafts] = useState(() => modifierDrafts(groups, nextKey));
    const form = useForm({});

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.transform(() => ({
            business_id: businessId,
            outlet_id: outletId,
            variant_id: variantId,
            groups: modifierPayload(drafts),
        }));
        form.put(`/master/ms_items/${productId}/modifiers`, {
            preserveScroll: true,
            onSuccess: (page) => {
                if (typeof page.flash?.modifierError !== 'string') onDone();
            },
        });
    }

    return (
        <form aria-labelledby="modifiers-title" onSubmit={submit} className="space-y-4">
            <ModifierGroupsEditor groups={drafts} stockItems={stockItems} nextKey={nextKey} onChange={setDrafts} />
            {drafts.length === 0 && groups.length > 0 && (
                <p className="text-sm text-work-muted">Menyimpan tanpa grup akan menghapus semua pilihan tambahan.</p>
            )}
            <div className="flex flex-wrap gap-2 border-t border-work-line pt-4">
                <button
                    type="submit"
                    disabled={form.processing}
                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold text-work-night disabled:opacity-50"
                >
                    Simpan pilihan tambahan
                </button>
                <button type="button" onClick={onDone} className="px-3 text-sm font-semibold underline">
                    Batal
                </button>
            </div>
        </form>
    );
}
