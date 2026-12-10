import { Form, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { Column, RecordRow } from '../../types/master';
import type { BusinessKind } from '../../lib/masterGroups';
import { masterFieldLabel as label, masterFieldValue } from '../../lib/masterFields';
import type { MasterCategory } from '../../types/master';
import type { NavigationOutlet } from '../../types/workspace';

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
    const choices = (categories ?? []).filter((category) => !selectedOutlet || category.outletId === selectedOutlet);
    return (
        <section className="rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="mb-5 text-xl font-semibold">
                {editMode ? 'Ubah' : 'Tambah'} {title}
            </h2>
            <Form
                action={action}
                method={editMode ? 'put' : 'post'}
                disableWhileProcessing
                className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
            >
                <input type="hidden" name="business_id" value={businessId} />
                <input type="hidden" name="kind" value={kind} />
                {outletId > 0 && <input type="hidden" name="outlet_id" value={outletId} />}
                {visibleColumns
                    .filter((column) => !column.auto && !(editMode && (column.primary || column.name === 'outlet_id')))
                    .map((column) => (
                        <label key={column.name} className="grid gap-1 text-sm">
                            <span className="capitalize">
                                {column.name === 'category_id' && categories ? 'Kategori' : label(column.name)}
                                {!column.nullable && column.default === null && ' *'}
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
                                    <option value="0">
                                        {column.name === 'track_stock' ? 'Tidak dipantau' : 'Nonaktif'}
                                    </option>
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
                                    defaultValue={inputValue(row?.kind, column)}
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
                                    required={!column.nullable && column.default === null}
                                    defaultValue={inputValue(
                                        row?.[column.name] ?? prefill.get(column.name) ?? defaultFor(column),
                                        column,
                                    )}
                                    className={fieldClass}
                                />
                            )}
                            {column.reference &&
                                column.name !== 'outlet_id' &&
                                !(column.name === 'category_id' && categories) && (
                                    <small className="text-work-muted">ID dari {label(column.reference)}</small>
                                )}
                        </label>
                    ))}
                <div className="flex items-end sm:col-span-2 lg:col-span-3">
                    <button className="min-h-10 rounded-lg bg-work-accent px-4 text-sm font-semibold text-work-night">
                        Simpan
                    </button>
                </div>
            </Form>
        </section>
    );
}
