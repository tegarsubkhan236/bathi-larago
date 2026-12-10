import { Link, useForm, usePage } from '@inertiajs/react';
import { useRef, useState, type FormEvent } from 'react';
import type { RecipeData, RecipeIngredient, RecordRow } from '../../types/master';

const field = 'min-h-10 min-w-0 rounded-lg border border-work-line bg-white px-3';

export default function ProductRecipe({
    businessId,
    productId,
    recipe,
    variants,
    retail = false,
}: {
    businessId: number;
    productId: number | string;
    recipe: RecipeData;
    variants: RecordRow[];
    retail?: boolean;
}) {
    const { flash } = usePage();
    const options = variants.length
        ? variants.map((variant) => ({
              id: Number(variant.id),
              name: String(variant.name),
          }))
        : [{ id: 0, name: 'Default' }];
    const [variantId, setVariantId] = useState(options[0].id);
    const selected = options.find((variant) => variant.id === variantId) ?? options[0];
    const ingredients = (recipe.components ?? []).filter((component) => component.variantId === selected.id);

    return (
        <section
            aria-labelledby="recipe-title"
            className="space-y-4 rounded-xl border border-work-line bg-work-paper p-5"
        >
            <h2 id="recipe-title" className="font-[Georgia,serif] text-2xl">
                {retail ? 'Barang stok' : 'Resep & stok'}
            </h2>
            <p className="text-sm text-work-muted">
                {retail
                    ? 'Pilih barang stok yang terjual bersama varian ini. Setiap penjualan mengurangi satu satuan dari lokasi transaksi.'
                    : 'Isi jumlah bahan untuk satu porsi. Kasir akan mengurangi stok bahan dari lokasi transaksi.'}
            </p>
            {typeof flash?.recipeSuccess === 'string' && <p role="status">{flash.recipeSuccess}</p>}
            {typeof flash?.recipeError === 'string' && (
                <p role="alert" className="text-sm text-work-error">
                    {flash.recipeError}
                </p>
            )}
            {recipe.stockItems?.length ? (
                <>
                    <label className="grid w-fit gap-1 text-sm">
                        Varian
                        <select
                            className={field}
                            value={selected.id}
                            onChange={(event) => setVariantId(Number(event.target.value))}
                        >
                            {options.map((variant) => (
                                <option key={variant.id} value={variant.id}>
                                    {variant.name}
                                </option>
                            ))}
                        </select>
                    </label>
                    <RecipeForm
                        key={JSON.stringify([selected.id, ingredients])}
                        businessId={businessId}
                        productId={productId}
                        variantId={selected.id}
                        ingredients={ingredients}
                        stockItems={recipe.stockItems}
                    />
                </>
            ) : (
                <Link
                    href={`/master/ms_stock_items/create?business_id=${businessId}&kind=${retail ? 'retail' : 'food_beverage'}`}
                    className="text-sm font-semibold text-work-forest underline"
                >
                    {retail ? 'Tambah barang stok' : 'Tambah barang stok untuk resep'}
                </Link>
            )}
        </section>
    );
}

function RecipeForm({
    businessId,
    productId,
    variantId,
    ingredients,
    stockItems,
}: {
    businessId: number;
    productId: number | string;
    variantId: number;
    ingredients: RecipeIngredient[];
    stockItems: RecipeData['stockItems'];
}) {
    const form = useForm({
        business_id: businessId,
        variant_id: variantId,
        ingredients: ingredients.map(({ stockItemId, quantity }, index) => ({
            key: index,
            stockItemId,
            quantity,
        })),
    });
    const nextKey = useRef(ingredients.length);
    const rows = form.data.ingredients;
    const updateRow = (key: number, changes: Partial<RecipeIngredient>) =>
        form.setData(
            'ingredients',
            rows.map((row) => (row.key === key ? { ...row, ...changes } : row)),
        );

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            ingredients: data.ingredients.map(({ stockItemId, quantity }) => ({
                stockItemId,
                quantity,
            })),
        }));
        form.put(`/master/ms_items/${productId}/recipe`, { preserveScroll: true });
    }

    return (
        <form aria-labelledby="recipe-title" onSubmit={submit} className="space-y-3">
            {rows.map((row) => {
                const unit = stockItems.find((item) => item.id === row.stockItemId)?.unit;
                return (
                    <div key={row.key} className="flex flex-wrap items-end gap-3">
                        <label className="grid min-w-44 flex-1 gap-1 text-sm">
                            Bahan
                            <select
                                required
                                value={row.stockItemId || ''}
                                className={field}
                                onChange={(event) =>
                                    updateRow(row.key, {
                                        stockItemId: Number(event.target.value),
                                    })
                                }
                            >
                                <option value="">Pilih barang stok</option>
                                {stockItems.map((item) => (
                                    <option
                                        key={item.id}
                                        value={item.id}
                                        disabled={rows.some(
                                            (other) => other.key !== row.key && other.stockItemId === item.id,
                                        )}
                                    >
                                        {item.name} ({item.unit})
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label className="grid gap-1 text-sm">
                            Jumlah per porsi {unit && `(${unit})`}
                            <input
                                required
                                type="number"
                                min="0.000001"
                                max="999999999999.999999"
                                step="0.000001"
                                className={field}
                                value={row.quantity}
                                onChange={(event) => updateRow(row.key, { quantity: event.target.value })}
                            />
                        </label>
                        <button
                            type="button"
                            className="min-h-10 text-sm font-semibold text-work-error underline"
                            onClick={() =>
                                form.setData(
                                    'ingredients',
                                    rows.filter((entry) => entry.key !== row.key),
                                )
                            }
                        >
                            Hapus bahan
                        </button>
                    </div>
                );
            })}
            {rows.length === 0 && (
                <p className="text-sm text-work-muted">
                    {ingredients.length > 0
                        ? 'Menyimpan resep kosong akan menonaktifkan pelacakan stok varian ini.'
                        : 'Belum ada bahan dalam resep.'}
                </p>
            )}
            <div className="flex flex-wrap gap-2">
                <button
                    type="button"
                    disabled={rows.length >= stockItems.length || form.processing}
                    onClick={() =>
                        form.setData('ingredients', [...rows, { key: nextKey.current++, stockItemId: 0, quantity: '' }])
                    }
                    className="rounded-lg border border-work-line px-4 py-2 text-sm font-semibold disabled:opacity-50"
                >
                    Tambah bahan
                </button>
                <button
                    type="submit"
                    disabled={form.processing || !form.isDirty}
                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold text-work-night disabled:opacity-50"
                >
                    Simpan resep
                </button>
            </div>
        </form>
    );
}
