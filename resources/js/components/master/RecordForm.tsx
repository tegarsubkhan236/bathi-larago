import { Form, usePage } from '@inertiajs/react';
import type { FormDataConvertible } from '@inertiajs/core';
import { useState } from 'react';
import type { Column, RecordRow } from '../../types/master';
import type { BusinessKind } from '../../lib/masterGroups';
import { masterFieldLabel as label, masterFieldValue } from '../../lib/masterFields';
import type { MasterCategory } from '../../types/master';
import type { NavigationOutlet } from '../../types/workspace';

const channelChoices = [
    { code: 'DINE_IN', label: 'Makan di tempat' },
    { code: 'TAKEAWAY', label: 'Bawa pulang' },
    { code: 'DELIVERY', label: 'Pengantaran' },
    { code: 'WALK_IN', label: 'Pembelian langsung' },
];
const autoCodeTables = ['ms_items', 'ms_categories', 'ms_stock_items', 'ms_item_variants'];
const advancedColumns = [
    'sku',
    'barcode',
    'external_variant_id',
    'stock_alert_qty',
    'brand_name',
    'sales_unit_code',
    'valid_until',
];

// The server rejects empty strings in `values`; a missing key means "use the default or NULL".
function withoutBlankValues(data: Record<string, FormDataConvertible>) {
    const values = (data.values ?? {}) as Record<string, FormDataConvertible>;
    return { ...data, values: Object.fromEntries(Object.entries(values).filter(([, value]) => value !== '')) };
}

const fieldClass = 'min-h-11 min-w-0 rounded-lg border border-work-line bg-white px-3';

function inputType(column: Column) {
    if (column.type === 'date') return 'date';
    if (['datetime', 'timestamp'].includes(column.type)) return 'datetime-local';
    if (['int', 'bigint', 'smallint', 'tinyint', 'decimal'].includes(column.type)) return 'number';
    return column.name.includes('email') ? 'email' : 'text';
}
function inputValue(value: unknown, column: Column) {
    const text = masterFieldValue(value, '');
    return ['datetime', 'timestamp'].includes(column.type) ? text.replace(' ', 'T').slice(0, 16) : text;
}
const defaultFor = (column: Column) =>
    column.name === 'min_quantity'
        ? '1'
        : column.name === 'valid_from'
          ? new Date(Date.now() - new Date().getTimezoneOffset() * 60000).toISOString().slice(0, 16)
          : null;

export default function RecordForm({
    table,
    title,
    editMode,
    action,
    businessId,
    outletId,
    outlets,
    kind,
    visibleColumns,
    categories,
    row,
}: {
    table: string;
    title: string;
    editMode: boolean;
    action: string;
    businessId: number;
    outletId: number;
    outlets: NavigationOutlet[];
    kind: BusinessKind;
    visibleColumns: Column[];
    categories?: MasterCategory[];
    row?: RecordRow;
}) {
    const prefill = new URLSearchParams(usePage().url.split('?')[1] ?? '');
    const [selectedOutlet, setSelectedOutlet] = useState(outletId > 0 ? outletId : Number(row?.outlet_id ?? 0));
    const [priceChannels, setPriceChannels] = useState<string[]>(channelChoices.map((entry) => entry.code));
    const choices = (categories ?? []).filter((category) => !selectedOutlet || category.outletId === selectedOutlet);
    const pickable = (column: Column) =>
        !column.reference || column.name === 'outlet_id' || (column.name === 'category_id' && categories);
    const columns = visibleColumns.filter(
        (column) => !column.auto && !(editMode && (column.primary || column.name === 'outlet_id')),
    );
    const linked = columns.filter((column) => !pickable(column));
    const autoCode = !editMode && autoCodeTables.includes(table);
    const renderColumn = (column: Column) => {
        if (!pickable(column)) return null;
        if (!editMode && table === 'ms_variant_prices' && column.name === 'channel_code') {
            return (
                <fieldset key={column.name} className="grid gap-1 text-sm sm:col-span-2 lg:col-span-3">
                    <legend>Cara pembelian *</legend>
                    <input type="hidden" name="values[channel_code]" value={priceChannels.join(',')} />
                    <div className="flex flex-wrap gap-4">
                        {channelChoices.map((choice) => (
                            <label key={choice.code} className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={priceChannels.includes(choice.code)}
                                    onChange={(event) =>
                                        setPriceChannels(
                                            event.target.checked
                                                ? [...priceChannels, choice.code]
                                                : priceChannels.filter((code) => code !== choice.code),
                                        )
                                    }
                                />
                                {choice.label}
                            </label>
                        ))}
                    </div>
                    <small className="text-work-muted">
                        Harga yang sama akan dibuat untuk setiap cara yang dipilih.
                    </small>
                </fieldset>
            );
        }
        return (
            <label key={column.name} className="grid gap-1 text-sm">
                <span className="capitalize">
                    {column.name === 'category_id' && categories ? 'Kategori' : label(column.name)}
                    {!column.nullable && column.default === null && !(autoCode && column.name === 'code') && ' *'}
                </span>
                {column.name === 'outlet_id' ? (
                    <select
                        name="outlet_id"
                        required
                        defaultValue=""
                        onChange={(event) => setSelectedOutlet(Number(event.target.value))}
                        className={fieldClass}
                    >
                        <option value="">Pilih outlet</option>
                        {outlets.map((outlet) => (
                            <option key={outlet.id} value={outlet.id}>
                                {outlet.name}
                            </option>
                        ))}
                    </select>
                ) : column.name === 'category_id' && categories ? (
                    <select
                        name="values[category_id]"
                        defaultValue={inputValue(row?.category_id, column)}
                        className={fieldClass}
                    >
                        <option value="">Tanpa kategori</option>
                        {choices.map((category) => (
                            <option key={category.id} value={category.id}>
                                {category.name} ({category.code})
                            </option>
                        ))}
                    </select>
                ) : ['active', 'is_active', 'track_stock'].includes(column.name) ? (
                    <select
                        name={`values[${column.name}]`}
                        defaultValue={row && inputValue(row[column.name], column) === '0' ? '0' : '1'}
                        className={fieldClass}
                    >
                        <option value="1">{column.name === 'track_stock' ? 'Dipantau' : 'Aktif'}</option>
                        <option value="0">{column.name === 'track_stock' ? 'Tidak dipantau' : 'Nonaktif'}</option>
                    </select>
                ) : column.name === 'is_sales_default' ? (
                    <select
                        name="values[is_sales_default]"
                        defaultValue={['1', 'true'].includes(inputValue(row?.is_sales_default, column)) ? '1' : '0'}
                        className={fieldClass}
                    >
                        <option value="0">Tidak</option>
                        <option value="1">Ya, kasir menjual dari lokasi ini</option>
                    </select>
                ) : column.name === 'channel_code' ? (
                    <select
                        name="values[channel_code]"
                        required
                        defaultValue={inputValue(row?.channel_code, column)}
                        className={fieldClass}
                    >
                        <option value="">Pilih cara pembelian</option>
                        <option value="WALK_IN">Pembelian langsung</option>
                        <option value="DINE_IN">Makan di tempat</option>
                        <option value="TAKEAWAY">Bawa pulang</option>
                        <option value="DELIVERY">Pengantaran</option>
                    </select>
                ) : column.name === 'kind' && categories ? (
                    <select
                        name="values[kind]"
                        required
                        defaultValue={inputValue(row?.kind, column) || (kind === 'food_beverage' ? 'MENU' : '')}
                        className={fieldClass}
                    >
                        <option value="">Pilih jenis produk</option>
                        <option value="RETAIL">Barang retail</option>
                        <option value="MENU">Menu</option>
                        <option value="SERVICE">Jasa</option>
                        <option value="INGREDIENT">Bahan baku</option>
                    </select>
                ) : (
                    <input
                        name={`values[${column.name}]`}
                        type={inputType(column)}
                        step={column.type === 'decimal' ? 'any' : undefined}
                        required={!column.nullable && column.default === null && !(autoCode && column.name === 'code')}
                        placeholder={autoCode && column.name === 'code' ? 'Otomatis dari nama' : undefined}
                        defaultValue={inputValue(
                            row?.[column.name] ?? prefill.get(column.name) ?? defaultFor(column),
                            column,
                        )}
                        className={fieldClass}
                    />
                )}
            </label>
        );
    };
    return (
        <section className="rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="mb-5 text-xl font-semibold">
                {editMode ? 'Ubah' : 'Tambah'} {title}
            </h2>
            <Form
                action={action}
                method={editMode ? 'put' : 'post'}
                disableWhileProcessing
                transform={withoutBlankValues}
                className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
            >
                <input type="hidden" name="business_id" value={businessId} />
                <input type="hidden" name="kind" value={kind} />
                {!editMode &&
                    linked.map((column) => {
                        const parent = prefill.get(column.name);
                        return parent ? (
                            <input key={column.name} type="hidden" name={`values[${column.name}]`} value={parent} />
                        ) : null;
                    })}
                {outletId > 0 && <input type="hidden" name="outlet_id" value={outletId} />}
                {columns.filter((column) => !advancedColumns.includes(column.name)).map(renderColumn)}
                {columns.some((column) => advancedColumns.includes(column.name)) && (
                    <details className="rounded-lg border border-work-line p-4 sm:col-span-2 lg:col-span-3">
                        <summary className="cursor-pointer text-sm font-semibold">Pengaturan lanjutan</summary>
                        <div className="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                            {columns.filter((column) => advancedColumns.includes(column.name)).map(renderColumn)}
                        </div>
                    </details>
                )}
                <div className="flex items-end sm:col-span-2 lg:col-span-3">
                    <button className="min-h-10 rounded-lg bg-work-accent px-4 text-sm font-semibold text-work-night">
                        Simpan
                    </button>
                </div>
            </Form>
        </section>
    );
}
