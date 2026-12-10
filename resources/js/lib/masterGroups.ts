export type BusinessKind = 'food_beverage' | 'retail';
export type MasterGroup = 'Master F&B' | 'Master Retail';

const shared = [
    'ms_suppliers',
    'ms_categories',
    'ms_items',
    'ms_stock_items',
    'ms_stock_locations',
    'ms_cash_registers',
];
export const masterGroups: Record<MasterGroup, string[]> = {
    'Master F&B': [...shared, 'ms_modifier_groups'],
    'Master Retail': shared,
};

export const outletMasterTables = [...shared, 'ms_modifier_groups'];

export const masterEditPermission: Record<string, string> = {
    ms_suppliers: 'supplier.manage',
    ms_categories: 'catalog.manage',
    ms_items: 'catalog.manage',
    ms_stock_items: 'catalog.manage',
    ms_modifier_groups: 'catalog.manage',
    ms_stock_locations: 'stock.adjust',
    ms_cash_registers: 'cash_register.manage',
};

const labels: Record<string, string> = {
    ms_suppliers: 'Pemasok',
    ms_categories: 'Kategori',
    ms_items: 'Produk',
    ms_stock_items: 'Barang stok',
    ms_stock_locations: 'Lokasi stok',
    ms_cash_registers: 'Mesin kas',
    ms_modifier_groups: 'Grup modifier',
};

export function masterLabel(table: string) {
    return labels[table] ?? table.replace(/^ms_/, '').replaceAll('_', ' ');
}

export function masterGroupOf(kind: BusinessKind): MasterGroup {
    return kind === 'retail' ? 'Master Retail' : 'Master F&B';
}

export function masterLanding(can: Record<string, boolean>, role: string) {
    const superAdmin = role === 'super_admin';
    const checks: [string, string][] = [
        ['stock.adjust', 'ms_stock_locations'],
        ['cash_register.manage', 'ms_cash_registers'],
    ];
    if (superAdmin || can['catalog.manage'] || can['catalog.view']) return 'ms_items';
    return checks.find(([permission]) => can[permission])?.[1] ?? null;
}
