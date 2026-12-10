import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const directory = dirname(fileURLToPath(import.meta.url));
const sources = ['pos_otim_schema_33_tabel.sql', 'pos_otim_shift_kasir.sql'];
const existing = new Set(['users', 'outlets', 'user_outlets', 'divisions', 'outlet_divisions']);
const auth = {
    users: 'cr_users',
    outlets: 'ms_outlets',
    divisions: 'ms_divisions',
    outlet_divisions: 'ms_outlets',
    user_outlets: 'cr_user_assignments',
};
const transactions = new Set([
    'sales_orders',
    'sales_order_lines',
    'sales_line_modifiers',
    'payments',
    'refunds',
    'refund_lines',
    'purchase_orders',
    'purchase_order_lines',
    'goods_receipts',
    'goods_receipt_lines',
    'stock_transfers',
    'stock_transfer_lines',
    'stock_transfer_receipts',
    'stock_transfer_receipt_lines',
    'stock_adjustments',
    'stock_adjustment_lines',
    'stock_movements',
    'cashier_shifts',
    'cashier_cash_movements',
]);
const sql = sources.map((name) => readFileSync(join(directory, '../../docs', name), 'utf8')).join('\n');
const names = { ...auth };
for (const [, name] of sql.matchAll(/^CREATE TABLE (\w+)/gm)) {
    names[name] = auth[name] ?? `${transactions.has(name) ? 'tr_' : 'ms_'}${name}`;
}
names.v_stock_on_hand = 'v_tr_stock_on_hand';

const statements = sql
    .replace(/^\s*--.*$/gm, '')
    .split(';')
    .map((s) => s.trim())
    .filter((s) => /^(CREATE TABLE|ALTER TABLE|CREATE VIEW)\b/.test(s));
const entries = [];
const functions = [];
for (let statement of statements) {
    const [, kind, original] = /^(CREATE TABLE|ALTER TABLE|CREATE VIEW)\s+(\w+)/.exec(statement);
    if (existing.has(original)) continue;
    statement = statement.replace(
        /REFERENCES outlet_divisions\(outlet_id,division_id\)/g,
        'REFERENCES outlets(id,business_id)',
    );
    for (const [oldName, newName] of Object.entries(names).sort((a, b) => b[0].length - a[0].length)) {
        statement = statement.replace(new RegExp(`\\b${oldName}\\b`, 'g'), newName);
    }
    const index = String(entries.length + 1).padStart(3, '0');
    const name = names[original];
    const action = kind === 'ALTER TABLE' ? 'alter' : 'create';
    entries.push(
        `\t{Name: "2026_12_09_${String(entries.length + 1).padStart(6, '0')}_${action}_${name}", Run: otimMigration${index}, NoTransaction: true},`,
    );
    functions.push(
        `func otimMigration${index}(ctx context.Context) error {\n\t_, err := db.Exec(ctx, \`${statement}\`)\n\treturn err\n}`,
    );
}
writeFileSync(
    join(directory, '2026_12_09_pos_schema.go'),
    `package migrations\n\nimport (\n\t"context"\n\t"go.laravel.com/db"\n)\n\n${functions.join('\n\n')}\n`,
);
writeFileSync(
    join(directory, 'pos_registry.go'),
    `package migrations\n\nimport "go.laravel.com/db"\n\nvar posMigrations = []db.Migration{\n${entries.join('\n')}\n}\n`,
);
console.log(`generated ${entries.length} Otim migration steps`);
