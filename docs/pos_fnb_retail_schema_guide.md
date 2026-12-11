# Panduan Skema dan Alur Bisnis POS

Dokumen ini menjelaskan implementasi POS yang **aktif** di repo ini (MariaDB 11.8+). Sumbernya adalah migrasi di `database/migrations/` serta service dan repository di `services/` dan `repositories/`. Jika dokumen ini berbeda dengan kode, kode yang benar; perbarui dokumen ini.

Dokumen lain di `docs/`:

| File | Status |
|---|---|
| `pos_otim_schema_33_tabel.sql`, `pos_otim_shift_kasir.sql` | Rancangan sumber migrasi aktif. Nama tabel di sana tanpa prefix; migrasi menambahkan prefix `ms_`/`tr_`. |
| `pos_otim_kapabilitas_33_tabel.md` | Batas kapabilitas MVP dan aturan bisnis yang menjadi acuan. |
| `pos_fnb_retail_schema.sql` | Arsip rancangan lama 47 tabel. **Tidak dipakai**; jangan menjadikannya acuan nama tabel. |

## Konsep dan istilah

- **Divisi** adalah satu unit usaha (`ms_divisions`, `kind` = `food_beverage` atau `retail`). Divisi yang tersedia: `FNB`, `MINIMARKET`, `VAPESTORE`.
- Di kode Go, divisi bernama **`Business`** (`models.Business`, `TableName() = "ms_divisions"`). Parameter `businessID` di handler dan service **sama dengan `division_id`** di tabel POS. Kolom `ms_outlets.business_id` menunjuk ke divisi yang memiliki outlet itu.
- **Outlet** (`ms_outlets`) dimiliki tepat satu divisi.
- **Data master dimiliki outlet.** Pemasok, kategori, produk, varian, barang persediaan, resep, dan harga dibuat dan diubah oleh tiap outlet. Outlet sepenuhnya terpisah: outlet lain tidak dapat melihat atau memakainya, dan kode yang sama boleh ada di outlet berbeda.
- Stok hanya berpindah antar-outlet lewat transfer, dan hanya jika barang persediaan tujuan memiliki `code` dan `base_unit_code` yang sama (lihat Transfer stok).
- Tidak ada jual–beli antar-divisi.
- Semua tabel transaksi dan stok membawa `division_id` dan/atau `outlet_id`. Foreign key komposit menjaga pasangan divisi–outlet tetap konsisten.
- Tidak ada konsep organisasi/perusahaan terpisah, pelanggan, atau multi-currency.

## Prefix tabel

| Prefix | Isi |
|---|---|
| `cr_` | Autentikasi dan otorisasi: `cr_users`, `cr_roles`, `cr_permissions`, `cr_role_permissions`, `cr_user_assignments`, `cr_login_otps` |
| `ms_` | Master: divisi, outlet, katalog, harga, lokasi stok, mesin kas |
| `tr_` | Transaksi dan ledger |
| `v_tr_` | View |
| `bs_` | Tabel framework yang dapat dikonfigurasi (session, cache, queue) |

Tabel `migrations` memakai nama bawaan framework.

## Tabel POS

### Master (`ms_`)

| Tabel | Fungsi | Cakupan |
|---|---|---|
| `ms_divisions`, `ms_outlets` | Divisi dan outlet | Divisi / outlet |
| `ms_suppliers` | Pemasok milik outlet. `UNIQUE(outlet_id, code)` | Outlet |
| `ms_categories` | Kategori produk, datar (tanpa `parent_id`). `UNIQUE(outlet_id, code)` | Outlet |
| `ms_items` | Produk. `kind`: `RETAIL`, `MENU`, `SERVICE`, `INGREDIENT`. Kategori harus dari outlet yang sama (FK `(category_id, outlet_id)`) | Outlet |
| `ms_item_variants` | Varian/SKU. Memuat `sku`, satu `barcode`, `track_stock`, dan `active`. SKU, barcode, dan `external_variant_id` unik per outlet | Outlet |
| `ms_stock_items` | Barang persediaan (bahan atau barang retail) dan satuan dasarnya. `code` + `base_unit_code` menjadi kunci pencocokan transfer antar-outlet | Outlet |
| `ms_variant_components` | Menghubungkan varian ke barang persediaan: `qty_per_sale`. Satu komponen untuk retail; beberapa komponen untuk resep F&B. Varian dan barang harus se-outlet | Outlet |
| `ms_modifier_groups`, `ms_modifier_options` | Modifier per varian (`min_choices`, `max_choices`, `price_delta`). Opsi boleh memakai satu barang stok (`stock_item_id`, `qty_per_sale`). Dikelola dari halaman produk dan form Tambah menu, tidak ada menu Data master sendiri | Outlet (lewat varian) |
| `ms_variant_prices` | Harga per outlet, kanal, jumlah minimum beli (`min_quantity`, bawaan 1) dan periode (`valid_from`, `valid_until`). Harga dasar memakai `min_quantity` 1; baris dengan jumlah lebih besar adalah harga bertingkat (grosir). Varian yang punya harga aktif untuk kanal itu bisa dijual | Divisi + outlet |
| `ms_stock_locations` | Lokasi stok. `kind`: `STORAGE`, `RETAIL`, `KITCHEN`, `QUARANTINE`. Satu lokasi milik satu divisi dan satu outlet. `is_sales_default`: lokasi tempat kasir menjual; paling banyak satu per outlet (indeks unik pada kolom virtual `sales_default_outlet_id`), tidak boleh `QUARANTINE` | Divisi + outlet |
| `ms_cash_registers` | Mesin/kasir | Divisi + outlet |

### Transaksi (`tr_`)

| Tabel | Fungsi |
|---|---|
| `tr_sales_orders`, `tr_sales_order_lines`, `tr_sales_line_modifiers` | Penjualan pelanggan. Baris menyimpan snapshot nama, varian, SKU, barcode, dan harga |
| `tr_payments` | Pembayaran (`CASH`, `QRIS`) dengan `idempotency_key` unik dan `cashier_shift_id` |
| `tr_refunds`, `tr_refund_lines` | Satu tabel untuk refund pelanggan (`CUSTOMER`) dan retur pemasok (`PURCHASE`) |
| `tr_purchase_orders`, `tr_purchase_order_lines` | PO ke pemasok milik outlet pembeli (`supplier_id` wajib) |
| `tr_goods_receipts`, `tr_goods_receipt_lines` | Penerimaan barang, parsial atau penuh |
| `tr_stock_transfers`, `tr_stock_transfer_lines`, `tr_stock_transfer_receipts`, `tr_stock_transfer_receipt_lines` | Transfer antar-lokasi (juga antar-outlet) dalam divisi yang sama; kirim dan terima terpisah. Baris menyimpan `to_stock_item_id`, yaitu barang milik outlet tujuan |
| `tr_stock_adjustments`, `tr_stock_adjustment_lines` | Hasil stok opname |
| `tr_stock_movements` | **Ledger stok**: sumber kebenaran saldo. Membawa `outlet_id`; FK `(location_id, outlet_id)` dan `(stock_item_id, outlet_id)` menjamin lokasi dan barang berasal dari outlet yang sama |
| `tr_cashier_shifts`, `tr_cashier_cash_movements` | Shift kasir dan kas masuk/keluar di luar penjualan |

`v_tr_stock_on_hand` menjumlahkan `quantity_delta` per lokasi dan barang persediaan.

### Hubungan inti

```mermaid
erDiagram
    ms_divisions ||--o{ ms_outlets : memiliki
    ms_outlets ||--o{ ms_suppliers : memiliki
    ms_outlets ||--o{ ms_categories : memiliki
    ms_outlets ||--o{ ms_items : memiliki
    ms_outlets ||--o{ ms_stock_items : memiliki
    ms_categories ||--o{ ms_items : mengelompokkan
    ms_outlets ||--o{ ms_stock_locations : memiliki
    ms_outlets ||--o{ ms_cash_registers : memiliki
    ms_cash_registers ||--o{ tr_cashier_shifts : dibuka
    ms_items ||--|{ ms_item_variants : memiliki
    ms_item_variants ||--o{ ms_variant_prices : diberi_harga
    ms_item_variants ||--o{ ms_variant_components : terdiri_dari
    ms_stock_items ||--o{ ms_variant_components : dipakai
    ms_item_variants ||--o{ ms_modifier_groups : memiliki
    tr_sales_orders ||--|{ tr_sales_order_lines : berisi
    tr_sales_orders ||--o{ tr_payments : dibayar
    tr_sales_orders ||--o{ tr_refunds : direfund
    tr_refunds ||--|{ tr_refund_lines : berisi
    tr_purchase_orders ||--|{ tr_purchase_order_lines : berisi
    tr_purchase_orders ||--o{ tr_goods_receipts : diterima
    tr_goods_receipts ||--|{ tr_goods_receipt_lines : berisi
    ms_suppliers ||--o{ tr_purchase_orders : memasok
    ms_stock_locations ||--o{ tr_stock_movements : mencatat
    ms_stock_items ||--o{ tr_stock_movements : bergerak
```

## Ledger stok

Saldo = `SUM(quantity_delta)` pada `tr_stock_movements` per `location_id` + `stock_item_id`. Tidak ada tabel saldo terpisah. Baris ledger tidak diubah atau dihapus; koreksi dibuat sebagai delta baru.

`UNIQUE(source_type, source_line_id, location_id, stock_item_id)` mencegah potongan ganda dari satu sumber. `quantity_delta` tidak boleh nol. `source_type` dibatasi oleh `CHECK`:

| `source_type` | Tanda | Dibuat oleh |
|---|---|---|
| `OPENING` | + | Stok awal (seed) |
| `SALE` | − | Checkout (`source_line_id` = baris penjualan) |
| `REFUND` | + | Refund pelanggan dengan restock (retail saja) |
| `PO_RECEIPT` | + | Penerimaan PO |
| `TRANSFER_SEND` | − | Pengiriman transfer |
| `TRANSFER_RECEIPT` | + | Penerimaan transfer |
| `PURCHASE_RETURN` | − | Retur pemasok dikirim |
| `EXPIRED_DESTROY` | − | Barang kedaluwarsa dimusnahkan |
| `ADJUSTMENT` | ± | Stok opname |
| `RETURN_REVERSAL`, `WASTE` | | Diizinkan oleh `CHECK`, tetapi **belum ada alur yang menulisnya** |

## Alur bisnis

Setiap alur menulis dokumen dan ledger dalam **satu transaksi database** (`db.Transaction`) dan mengunci baris induk dengan `SELECT ... FOR UPDATE` (lokasi stok, mesin kas, shift, dokumen sumber).

### Checkout (`repositories/checkout.go`)

1. Kunci mesin kas (aktif, outlet dan divisi cocok), shift berstatus `OPEN` pada mesin itu, dan lokasi stok (aktif, bukan `QUARANTINE`).
2. Buat `tr_sales_orders` langsung berstatus `COMPLETED` dengan `created_shift_id`. Tidak ada tahap `DRAFT` dalam alur aplikasi.
3. Untuk tiap baris: ambil harga aktif untuk kanal dan jumlah baris itu: tingkat dengan `min_quantity` terbesar yang tercapai oleh jumlah baris, dan di dalam tingkat itu `valid_from` terbaru. Tingkat dihitung per baris keranjang, bukan gabungan baris. (`WALK_IN`, `DINE_IN`, `TAKEAWAY`, `DELIVERY`) dari `ms_variant_prices`. Varian dan harga harus milik outlet mesin kas dan varian harus aktif. Simpan snapshot. Validasi modifier terhadap `min_choices`/`max_choices`.
4. Jika `track_stock`, saldo tiap komponen di lokasi itu harus mencukupi `qty_per_sale × jumlah`, lalu tulis `SALE` negatif per komponen. Menu F&B memotong bahan lewat komponen. Opsi modifier yang terhubung ke barang stok ikut dipotong (`qty_per_sale × jumlah`, tanpa melihat `track_stock`); kebutuhan resep dan modifier dijumlah per barang stok, dicek bersama, dan ditulis sebagai satu baris `SALE` per barang stok. Retur yang mengembalikan stok (retail) mengembalikan semua baris `SALE` itu secara proporsional.
5. Total dihitung dari baris. Untuk `CASH`, `tendered` harus ≥ total. Untuk `QRIS`, referensi wajib.
6. Buat `tr_payments` dengan `idempotency_key` (`POS-<kode>` atau `QRIS-<sha256 referensi>`) dan `cashier_shift_id`. Duplikat memunculkan galat duplikat yang diterjemahkan menjadi pesan penjualan belum tersimpan.

### Shift kasir (`repositories/cash_shifts.go`)

- Satu mesin kas hanya punya satu shift `OPEN` (kolom `open_slot` yang dihasilkan, dengan kunci unik).
- Aksi: `open` (modal awal), `close` (`counted_cash`), dan kas masuk/keluar (`CASH_IN`/`CASH_OUT`, dengan alasan).
- Kas seharusnya = modal awal + pembayaran `CASH` pada shift − refund pelanggan tunai yang `COMPLETED` pada shift + kas masuk − kas keluar (`expectedCash` di `repositories/operations.go`).
- Pembayaran dicatat pada shift yang menerima uang; refund dicatat pada shift yang mengeluarkan uang.

### Refund pelanggan

Status: `REQUESTED` → `APPROVED` → `COMPLETED`, atau `REJECTED`/`VOID`.

1. **Request** (`refund.create`): hanya untuk order `CUSTOMER` berstatus `COMPLETED`. Sisa jumlah per baris = jumlah terjual − refund yang bukan `VOID`/`REJECTED`. Nilai refund dialokasikan proporsional per baris dengan pembulatan kumulatif sehingga total tidak melebihi nilai baris dan tidak melebihi pembayaran dikurangi refund lain.
2. **Approve/reject** (`refund.approve`): hanya dari `REQUESTED`.
3. **Complete**: perlu shift `OPEN`. Dipilih pembayaran dengan metode yang sama yang sisanya cukup (`fk_refund_payment_order` memastikan pembayaran milik order yang sama). Jika `restock`, hanya baris `RETAIL` yang dikembalikan ke lokasi `SALE` asalnya sebagai `REFUND`, secara proporsional. Refund menu F&B tidak mengembalikan bahan.

### Retur pemasok (`refund_kind = 'PURCHASE'`)

Satu baris refund menunjuk `goods_receipt_line_id`; alasan wajib: `EXPIRED`, `DAMAGED`, atau `OTHER`. Sisa yang dapat diretur = `accepted_base_qty` − retur terdahulu.

`REQUESTED` → `APPROVED` → `SHIPPED` atau `DESTROYED` → `SETTLED`.

- `EXPIRED` hanya boleh dari lokasi `QUARANTINE`. Barang kedaluwarsa dipindahkan ke karantina secara manual lewat transfer; sistem belum melacak batch atau tanggal kedaluwarsa.
- `ship` menulis `PURCHASE_RETURN` negatif; `destroy` (khusus `EXPIRED`) menulis `EXPIRED_DESTROY` negatif. Keduanya mensyaratkan saldo lokasi cukup dan menyimpan `evidence_reference`.
- `settle` mencatat `settlement_type`: `CASH`, `CREDIT`, atau `REPLACEMENT`.
- Retur pemasok tidak masuk hitungan kas kasir.

### Pembelian dan penerimaan

- `tr_purchase_orders` dibuat berstatus `ORDERED`; penerimaan parsial menjadikannya `PARTIAL`, dan penerimaan lengkap `RECEIVED` (juga `DRAFT`/`CANCELLED` pada `CHECK`).
- Penerimaan memilih lokasi di outlet dan divisi pembeli, memuat jumlah diterima dan ditolak per baris, dan menulis `PO_RECEIPT`.

### Transfer stok

- Hanya antar-lokasi dalam **divisi yang sama** (boleh beda outlet). Lokasi dikunci dalam urutan id.
- Antar-outlet hanya untuk barang yang sama: saat kirim, sistem mencari barang aktif di outlet tujuan dengan `code` dan `base_unit_code` yang sama dengan barang asal. Jika tidak ada, transfer ditolak (`ErrTransferItemUnmatched`). Id barang tujuan disimpan di `to_stock_item_id` dan dipakai oleh `TRANSFER_RECEIPT`.
- Kirim menulis `TRANSFER_SEND` (status `SENT`). Penerimaan menulis `TRANSFER_RECEIPT` per penerimaan (status `PARTIAL` lalu `RECEIVED`). Tidak menghasilkan omzet.

### Stok opname (`stock.adjust`)

Satu dokumen `tr_stock_adjustments` (`POSTED`) per lokasi. Untuk tiap barang, selisih (jumlah fisik − saldo ledger) ditulis sebagai `ADJUSTMENT`.

## Akses dan scope

- Role: `super_admin`, `admin`, `staff`, `cashier`, `service`, `kitchen`, `sales`, `stock`, `supervisor`. Izin POS di-seed oleh migrasi `seed_pos_permissions` (`posGrants`).
- `Authorization.Permit(slug, businessID, outletID)` memeriksa: role aktif memiliki izin, divisi dan outlet aktif, lalu penugasan. `super_admin` melewati penugasan; `admin` perlu penugasan divisi atau outlet; staf perlu penugasan outlet.
- Penugasan ada di `cr_user_assignments` (`scope_key` = `business` atau `outlet:<id>`).
- Master outlet dikelola oleh `admin` outlet dan `supervisor` (izin `catalog.manage`, `supplier.manage`, `price.manage`) pada outlet yang ditugaskan. Admin divisi (admin dengan penugasan divisi) dan `super_admin` dapat melihat dan mengubah master semua outlet divisinya. Akses ke outlet di luar penugasan dijawab 404.
- Query transaksi dibatasi `division_id` dan daftar `outlet_id` yang boleh diakses pengguna (`workspaceOutletIDs`).
- Izin per modul daftar transaksi (`repositories/operations.go`): `shifts`/`cash` → `shift.manage`; `payments` → `payment.capture`; `refunds` → `refund.create`; `supplier-returns`, `purchases` → `purchase.manage`; `receipts` → `receipt.manage`; `transfers`, `transfer-receipts` → `transfer.manage`; `adjustments` → `stock.adjust`; laporan saldo dan mutasi stok → `stock.count`; checkout → `sale.create` + `payment.capture`; persetujuan refund → `refund.approve`.

## Aturan yang harus dijaga

- Posting dokumen dan ledger harus atomik. Jangan menulis ledger di luar transaksi dokumen sumbernya.
- Saldo selalu dibaca dari ledger; jangan menambah tabel saldo.
- Stok tidak boleh negatif: periksa saldo setelah mengunci lokasi.
- Harga, nama, SKU, dan barcode pada baris transaksi adalah snapshot; jangan dihitung ulang dari master.
- Divisi dan outlet pada dokumen harus cocok dengan lokasi, mesin kas, dan shift yang dipakai.
- Tumpang tindih periode `ms_variant_prices` belum dicegah database; checkout memakai harga dengan `valid_from` terbaru. Validasi ada di service.
- Kode `role`, kanal, metode bayar, dan satuan divalidasi aplikasi karena tabel referensinya tidak ada.

## Belum tersedia

Tiket dapur, meja dan split bill, promosi dan pajak, pelanggan sebagai master, beberapa barcode per varian, resep berversi, pelacakan batch dan kedaluwarsa, buku utang/piutang, dan nota kredit formal. Lihat juga `pos_otim_kapabilitas_33_tabel.md`.
