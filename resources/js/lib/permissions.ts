import type { Permission } from '../types/roles';

type PermissionInfo = { group: string; label: string };

export const permissionGroups = [
    'Administrasi',
    'Katalog & harga',
    'Penjualan & kasir',
    'Layanan & dapur',
    'Stok & pembelian',
    'Laporan',
    'Lainnya',
];

const catalog: Record<string, PermissionInfo> = {
    'business.create': { group: 'Administrasi', label: 'Membuat divisi' },
    'admin.create': { group: 'Administrasi', label: 'Menambah admin' },
    'admin.assign': { group: 'Administrasi', label: 'Menugaskan admin ke divisi/outlet' },
    'outlet.create': { group: 'Administrasi', label: 'Membuat outlet' },
    'outlet.approve': { group: 'Administrasi', label: 'Menyetujui urusan outlet' },
    'staff.create': { group: 'Administrasi', label: 'Menambah dan mengubah staff' },
    'role.manage': { group: 'Administrasi', label: 'Mengelola peran' },
    'permission.manage': { group: 'Administrasi', label: 'Mengelola izin' },
    'catalog.view': { group: 'Katalog & harga', label: 'Melihat katalog' },
    'catalog.manage': { group: 'Katalog & harga', label: 'Mengelola katalog produk' },
    'price.manage': { group: 'Katalog & harga', label: 'Mengelola harga' },
    'recipe.manage': { group: 'Katalog & harga', label: 'Mengelola resep' },
    'promotion.manage': { group: 'Katalog & harga', label: 'Mengelola promo' },
    'tax.manage': { group: 'Katalog & harga', label: 'Mengelola pajak' },
    'customer.manage': { group: 'Penjualan & kasir', label: 'Mengelola pelanggan' },
    'sale.create': { group: 'Penjualan & kasir', label: 'Membuat penjualan' },
    'sale.process': { group: 'Penjualan & kasir', label: 'Memproses penjualan' },
    'payment.capture': { group: 'Penjualan & kasir', label: 'Menerima pembayaran' },
    'payment_method.manage': { group: 'Penjualan & kasir', label: 'Mengelola metode pembayaran' },
    'cash_register.manage': { group: 'Penjualan & kasir', label: 'Mengelola mesin kasir' },
    'shift.manage': { group: 'Penjualan & kasir', label: 'Membuka dan menutup shift' },
    'refund.create': { group: 'Penjualan & kasir', label: 'Membuat refund' },
    'refund.approve': { group: 'Penjualan & kasir', label: 'Menyetujui refund' },
    'order.manage': { group: 'Layanan & dapur', label: 'Mengelola pesanan' },
    'dining.operate': { group: 'Layanan & dapur', label: 'Melayani meja' },
    'dining.manage': { group: 'Layanan & dapur', label: 'Mengelola meja dan area' },
    'kitchen.update': { group: 'Layanan & dapur', label: 'Memperbarui status dapur' },
    'stock.manage': { group: 'Stok & pembelian', label: 'Mengelola stok' },
    'stock.count': { group: 'Stok & pembelian', label: 'Stok opname' },
    'stock.adjust': { group: 'Stok & pembelian', label: 'Penyesuaian stok' },
    'supplier.manage': { group: 'Stok & pembelian', label: 'Mengelola pemasok' },
    'purchase.manage': { group: 'Stok & pembelian', label: 'Mengelola pembelian' },
    'receipt.manage': { group: 'Stok & pembelian', label: 'Menerima barang' },
    'transfer.manage': { group: 'Stok & pembelian', label: 'Mengelola transfer stok' },
    'report.view': { group: 'Laporan', label: 'Melihat laporan' },
};

export function permissionInfo(permission: Permission): PermissionInfo {
    return catalog[permission.slug] ?? { group: 'Lainnya', label: permission.name || permission.slug };
}

export function groupPermissions(permissions: Permission[]) {
    return permissionGroups
        .map((group) => ({
            group,
            permissions: permissions
                .filter((permission) => permissionInfo(permission).group === group)
                .sort((a, b) => permissionInfo(a).label.localeCompare(permissionInfo(b).label)),
        }))
        .filter((entry) => entry.permissions.length > 0);
}

const roleNames: Record<string, string> = {
    super_admin: 'Super admin',
    admin: 'Admin',
    staff: 'Staff',
    cashier: 'Kasir',
    service: 'Pelayan',
    kitchen: 'Dapur',
    stock: 'Gudang / stok',
    sales: 'Sales',
    supervisor: 'Supervisor',
};

export function roleDisplayName(role: { name: string; slug?: string }) {
    if (role.slug && role.name === role.slug) return roleNames[role.slug] ?? role.name;
    return role.name;
}
