import ProductRecipe from './ProductRecipe';
import ActionLink from '../ActionLink';
import { masterFieldValue } from '../../lib/masterFields';

import type { RecordRow, DetailSection, RecipeData } from '../../types/master';

type Props = {
    product: RecordRow;
    sections: DetailSection[];
    categoryName: string;
    editURL?: string;
    outletId: number;
    businessId: number;
    recipe?: RecipeData | null;
};

const text = (value: unknown) => (value === '' ? masterFieldValue(null) : masterFieldValue(value));
const enabled = (value: unknown) => value === true || value === 1 || value === '1' || value === 'true';
const money = (value: unknown) => {
    const amount = Number(value);
    return Number.isFinite(amount)
        ? new Intl.NumberFormat('id-ID', {
              style: 'currency',
              currency: 'IDR',
              maximumFractionDigits: 0,
          }).format(amount)
        : '—';
};
const channelName = (value: unknown) =>
    ({
        DINE_IN: 'Makan di tempat',
        TAKEAWAY: 'Bawa pulang',
        DELIVERY: 'Pengantaran',
        WALK_IN: 'Pembelian langsung',
    })[String(value)] ?? text(value).replaceAll('_', ' ');
const kindName = (value: unknown) =>
    ({
        MENU: 'Menu F&B',
        RETAIL: 'Produk retail',
        SERVICE: 'Layanan',
        INGREDIENT: 'Bahan baku',
    })[String(value)] ?? text(value);
const childrenOf = (row: RecordRow, table: string): RecordRow[] => {
    const sections = row._children;
    if (!Array.isArray(sections)) return [];
    return (sections as DetailSection[]).find((section) => section.table === table)?.rows ?? [];
};

export default function ProductDetail({
    product,
    sections,
    categoryName,
    editURL,
    businessId,
    recipe,
    outletId,
}: Props) {
    const variants = sections.find((section) => section.table === 'ms_item_variants')?.rows ?? [];
    const active = enabled(product.active);
    const addURL = (table: string, extra: Record<string, string | number>) => {
        const params = new URLSearchParams({
            business_id: String(businessId),
            outlet_id: String(Number(product.outlet_id ?? outletId)),
        });
        Object.entries(extra).forEach(([key, value]) => params.set(key, String(value)));
        return `/master/${table}/create?${params}`;
    };

    return (
        <div className="space-y-5">
            <section className="rounded-xl border border-work-line bg-work-paper p-5 sm:p-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="min-w-0 space-y-2">
                        <div className="flex flex-wrap items-center gap-2 text-xs font-semibold">
                            <span
                                className={`rounded-full px-2.5 py-1 ${active ? 'bg-emerald-100 text-emerald-800' : 'bg-work-mist text-work-muted'}`}
                            >
                                {active ? 'Aktif' : 'Tidak aktif'}
                            </span>
                            <span className="rounded-full bg-work-mist px-2.5 py-1 text-work-forest">
                                {kindName(product.kind)}
                            </span>
                        </div>
                        <h2 className="break-words font-[Georgia,serif] text-3xl tracking-tight">
                            {text(product.name)}
                        </h2>
                        <p className="text-sm text-work-muted">
                            {categoryName || 'Tanpa kategori'}
                            {product.brand_name ? ` · ${text(product.brand_name)}` : ''}
                        </p>
                    </div>
                    {editURL && (
                        <ActionLink href={editURL} tone="primary" icon="edit">
                            Ubah produk
                        </ActionLink>
                    )}
                </div>
                <div className="mt-5 border-t border-work-line pt-4 text-sm">
                    <span className="text-work-muted">Kode produk</span>
                    <span className="ml-2 font-semibold">{text(product.code)}</span>
                </div>
            </section>

            {recipe && product.id != null && (
                <ProductRecipe
                    businessId={businessId}
                    productId={product.id}
                    recipe={recipe}
                    variants={variants}
                    retail={product.kind === 'RETAIL'}
                />
            )}

            <section aria-labelledby="variants-title" className="space-y-3">
                <div className="flex flex-wrap items-end justify-between gap-3">
                    <div>
                        <h2 id="variants-title" className="font-[Georgia,serif] text-2xl">
                            Varian & harga
                        </h2>
                        <p className="mt-1 text-sm text-work-muted">
                            Varian adalah pilihan produk yang dijual. Harga dapat berbeda menurut cara pembelian.
                        </p>
                    </div>
                    {editURL && product.id != null && (
                        <ActionLink href={addURL('ms_item_variants', { item_id: product.id })} icon="plus">
                            Tambah varian
                        </ActionLink>
                    )}
                </div>
                {variants.length === 0 ? (
                    <div className="rounded-xl border border-work-line bg-work-paper p-5 text-sm text-work-muted">
                        Produk ini belum memiliki varian.
                    </div>
                ) : (
                    variants.map((variant, index) => {
                        const prices = childrenOf(variant, 'ms_variant_prices');
                        const groups = childrenOf(variant, 'ms_modifier_groups');
                        return (
                            <article
                                key={String(variant.id ?? index)}
                                className="rounded-xl border border-work-line bg-work-paper p-5 sm:p-6"
                            >
                                <div className="flex flex-wrap items-start justify-between gap-3">
                                    <div>
                                        <h3 className="text-lg font-semibold">{text(variant.name)}</h3>
                                        <p className="mt-1 text-sm text-work-muted">
                                            {variant.sku
                                                ? `SKU ${text(variant.sku)}`
                                                : `Kode varian ${text(variant.code)}`}
                                        </p>
                                    </div>
                                    <span
                                        className={`rounded-full px-2.5 py-1 text-xs font-semibold ${enabled(variant.active) ? 'bg-emerald-100 text-emerald-800' : 'bg-work-mist text-work-muted'}`}
                                    >
                                        {enabled(variant.active) ? 'Dijual' : 'Tidak aktif'}
                                    </span>
                                </div>

                                <div className="mt-5 grid gap-5 border-t border-work-line pt-5 lg:grid-cols-[minmax(0,1.4fr)_minmax(240px,1fr)]">
                                    <div>
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <h4 className="text-sm font-semibold">Harga jual</h4>
                                            {editURL && variant.id != null && (
                                                <ActionLink
                                                    href={addURL('ms_variant_prices', { variant_id: variant.id })}
                                                    icon="plus"
                                                >
                                                    Tambah harga
                                                </ActionLink>
                                            )}
                                        </div>
                                        {prices.length === 0 ? (
                                            <p className="mt-2 text-sm text-work-muted">Harga belum ditentukan.</p>
                                        ) : (
                                            <div className="mt-2 overflow-x-auto rounded-lg border border-work-line">
                                                <table className="w-full min-w-max text-left text-sm">
                                                    <thead className="bg-work-mist text-work-forest">
                                                        <tr>
                                                            <th scope="col" className="px-3 py-2">
                                                                Kanal
                                                            </th>
                                                            <th scope="col" className="px-3 py-2">
                                                                Outlet
                                                            </th>
                                                            <th scope="col" className="px-3 py-2 text-right">
                                                                Min. beli
                                                            </th>
                                                            <th scope="col" className="px-3 py-2 text-right">
                                                                Harga
                                                            </th>
                                                        </tr>
                                                    </thead>
                                                    <tbody className="divide-y divide-work-line">
                                                        {prices.map((price, priceIndex) => (
                                                            <tr key={String(price.id ?? priceIndex)}>
                                                                <td className="px-3 py-2">
                                                                    {channelName(price.channel_code)}
                                                                </td>
                                                                <td className="px-3 py-2 text-work-muted">
                                                                    {price.outlet_name != null
                                                                        ? text(price.outlet_name)
                                                                        : 'Semua outlet'}
                                                                </td>
                                                                <td className="px-3 py-2 text-right tabular-nums">
                                                                    {Number(price.min_quantity) || 1}
                                                                </td>
                                                                <td className="px-3 py-2 text-right font-semibold text-work-forest tabular-nums">
                                                                    {money(price.amount)}
                                                                </td>
                                                            </tr>
                                                        ))}
                                                    </tbody>
                                                </table>
                                            </div>
                                        )}
                                    </div>
                                    <div>
                                        <h4 className="text-sm font-semibold">Informasi penjualan</h4>
                                        <dl className="mt-2 space-y-2 text-sm">
                                            <div className="flex justify-between gap-3">
                                                <dt className="text-work-muted">Satuan jual</dt>
                                                <dd className="font-medium">{text(variant.sales_unit_code)}</dd>
                                            </div>
                                            <div className="flex justify-between gap-3">
                                                <dt className="text-work-muted">Stok</dt>
                                                <dd className="font-medium">
                                                    {enabled(variant.track_stock) ? 'Dipantau' : 'Tidak dipantau'}
                                                </dd>
                                            </div>
                                            {variant.barcode != null && variant.barcode !== '' && (
                                                <div className="flex justify-between gap-3">
                                                    <dt className="text-work-muted">Barcode</dt>
                                                    <dd className="break-all font-medium">{text(variant.barcode)}</dd>
                                                </div>
                                            )}
                                            {variant.stock_alert_qty != null && (
                                                <div className="flex justify-between gap-3">
                                                    <dt className="text-work-muted">Peringatan stok</dt>
                                                    <dd className="font-medium">{text(variant.stock_alert_qty)}</dd>
                                                </div>
                                            )}
                                        </dl>
                                    </div>
                                </div>

                                <div className="mt-5 border-t border-work-line pt-5">
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <h4 className="text-sm font-semibold">Pilihan tambahan</h4>
                                        {editURL && variant.id != null && (
                                            <ActionLink
                                                href={addURL('ms_modifier_groups', { variant_id: variant.id })}
                                                icon="plus"
                                            >
                                                Tambah grup pilihan
                                            </ActionLink>
                                        )}
                                    </div>
                                    {groups.length === 0 ? (
                                        <p className="mt-2 text-sm text-work-muted">
                                            Belum ada pilihan tambahan, misalnya gula atau topping.
                                        </p>
                                    ) : (
                                        <div className="mt-2 overflow-x-auto rounded-lg border border-work-line">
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
                                                    </tr>
                                                </thead>
                                                <tbody className="divide-y divide-work-line">
                                                    {groups.flatMap((group, groupIndex) => {
                                                        const options = childrenOf(group, 'ms_modifier_options');
                                                        const label = (
                                                            <>
                                                                <div className="font-semibold">{text(group.name)}</div>
                                                                <div className="text-xs text-work-muted">
                                                                    Pilih {text(group.min_choices)}–
                                                                    {text(group.max_choices)} opsi
                                                                </div>
                                                                {editURL && group.id != null && (
                                                                    <ActionLink
                                                                        href={addURL('ms_modifier_options', {
                                                                            group_id: group.id,
                                                                        })}
                                                                        icon="plus"
                                                                    >
                                                                        Tambah pilihan
                                                                    </ActionLink>
                                                                )}
                                                            </>
                                                        );
                                                        if (options.length === 0)
                                                            return [
                                                                <tr key={`g${groupIndex}`}>
                                                                    <td className="px-3 py-2 align-top">{label}</td>
                                                                    <td
                                                                        className="px-3 py-2 text-work-muted"
                                                                        colSpan={2}
                                                                    >
                                                                        Belum ada pilihan
                                                                    </td>
                                                                </tr>,
                                                            ];
                                                        return options.map((option, optionIndex) => (
                                                            <tr key={`g${groupIndex}o${optionIndex}`}>
                                                                {optionIndex === 0 && (
                                                                    <td
                                                                        rowSpan={options.length}
                                                                        className="px-3 py-2 align-top"
                                                                    >
                                                                        {label}
                                                                    </td>
                                                                )}
                                                                <td className="px-3 py-2">{text(option.name)}</td>
                                                                <td className="px-3 py-2 text-right font-semibold tabular-nums">
                                                                    +{money(option.price_delta)}
                                                                </td>
                                                            </tr>
                                                        ));
                                                    })}
                                                </tbody>
                                            </table>
                                        </div>
                                    )}
                                </div>
                            </article>
                        );
                    })
                )}
            </section>
        </div>
    );
}
