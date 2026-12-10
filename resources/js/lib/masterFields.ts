const fieldLabels: Record<string, string> = {
    id: 'ID',
    code: 'Kode',
    sku: 'SKU',
    name: 'Nama',
    brand: 'Merek',
    brand_name: 'Merek',
    kind: 'Jenis',
    active: 'Aktif',
    city: 'Kota',
    state: 'Provinsi',
    postal_code: 'Kode pos',
    base_unit_code: 'Kode satuan dasar',
    description: 'Deskripsi',
    category_id: 'ID kategori',
    division_id: 'ID divisi',
    outlet_id: 'ID outlet',
    variant_id: 'ID varian',
    supplier_id: 'ID pemasok',
    item_id: 'ID produk',
    stock_item_id: 'ID barang stok',
    address: 'Alamat',
    phone: 'Telepon',
    email: 'Email',
    unit: 'Satuan',
    is_active: 'Status aktif',
    amount: 'Jumlah',
    price: 'Harga',
    barcode: 'Barcode',
    track_stock: 'Pantau stok',
    sales_unit_code: 'Satuan jual',
    stock_alert_qty: 'Peringatan stok',
    external_variant_id: 'ID varian eksternal',
    min_choices: 'Pilihan minimum',
    max_choices: 'Pilihan maksimum',
    price_delta: 'Tambahan harga',
    channel_code: 'Cara pembelian',
    min_quantity: 'Jumlah minimum beli',
    valid_from: 'Berlaku dari',
    valid_until: 'Berlaku sampai',
    outlet_name: 'Outlet',
    created_at: 'Dibuat pada',
    updated_at: 'Diperbarui pada',
};

export const masterFieldLabel = (name: string) => fieldLabels[name] ?? name.replace(/^ms_/, '').replaceAll('_', ' ');

export function masterFieldValue(value: unknown, fallback = '—'): string {
    if (value == null) return fallback;
    if (typeof value === 'object') return JSON.stringify(value) ?? fallback;
    if (typeof value === 'string') return value;
    if (typeof value === 'number' || typeof value === 'boolean') return String(value);
    return fallback;
}

const statusFields = new Set(['active', 'is_active']);
const flagFields = new Set(['track_stock', 'restock']);
const isOn = (value: unknown) => value === true || value === 1 || value === '1' || value === 'true';

export function masterFieldDisplay(name: string, value: unknown): string {
    if (statusFields.has(name)) return isOn(value) ? 'Aktif' : 'Nonaktif';
    if (flagFields.has(name)) return isOn(value) ? 'Ya' : 'Tidak';
    return masterFieldValue(value);
}

export const isTechnicalField = (name: string) =>
    name === 'id' || name === '_children' || (name.endsWith('_id') && name !== 'external_variant_id');
