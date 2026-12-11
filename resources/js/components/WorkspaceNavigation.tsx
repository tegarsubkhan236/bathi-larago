import { Link, usePage } from '@inertiajs/react';
import NavIcon, { type NavIconName } from './NavIcon';
import { canOpenMaster } from '../lib/masterGroups';
import { currentScope, divisionsOf, scopedLink, type Scope } from '../lib/workspaceScope';
import type { Workspace } from '../types/workspace';

type Entry = { label: string; href: string; active: boolean };
type Group = { label: string; icon: NavIconName; entries: Entry[] };

const itemClass =
    'flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-accent';
const tone = (active: boolean) =>
    active ? 'bg-work-accent text-work-night' : 'text-work-light-sage hover:bg-white/10 hover:text-white';

const operations: [string, NavIconName, [string, string, ...string[]][]][] = [
    [
        'Kasir',
        'receipt',
        [
            ['Penjualan', '', 'sale.create', 'report.view'],
            ['Riwayat penjualan', 'sales', 'sale.create', 'report.view'],
            ['Pembayaran', 'payments', 'payment.capture'],
            ['Shift kasir', 'shifts', 'shift.manage'],
            ['Arus kas', 'cash', 'shift.manage'],
            ['Retur pelanggan', 'refunds', 'refund.create'],
        ],
    ],
    [
        'Pengadaan',
        'box',
        [
            ['Pesanan pembelian', 'purchases', 'purchase.manage'],
            ['Penerimaan barang', 'receipts', 'receipt.manage'],
            ['Retur pemasok', 'supplier-returns', 'purchase.manage'],
        ],
    ],
    [
        'Persediaan',
        'chart',
        [
            ['Saldo stok', 'balances', 'stock.count'],
            ['Mutasi stok', 'movements', 'stock.count'],
            ['Transfer stok', 'transfers', 'transfer.manage'],
            ['Penerimaan transfer', 'transfer-receipts', 'transfer.manage'],
            ['Penyesuaian stok', 'adjustments', 'stock.adjust'],
        ],
    ],
];

const masterData: [string, NavIconName, [string, string][]][] = [
    [
        'Katalog',
        'tag',
        [
            ['Produk', 'ms_items'],
            ['Kategori', 'ms_categories'],
            ['Barang stok', 'ms_stock_items'],
            ['Pemasok', 'ms_suppliers'],
        ],
    ],
    [
        'Lokasi & kas',
        'pin',
        [
            ['Lokasi stok', 'ms_stock_locations'],
            ['Mesin kas', 'ms_cash_registers'],
        ],
    ],
];

function operationGroups(can: Workspace['can'], scope: Scope, path: string, module: string | null): Group[] {
    const current = path.startsWith('/transactions/sales') ? 'sales' : path === '/transactions' ? (module ?? '') : null;
    return operations.map(([label, icon, items]) => ({
        label,
        icon,
        entries: items
            .filter(([, , ...permissions]) => permissions.some((permission) => can[permission]))
            .map(([name, target]) => ({
                label: name,
                active: current === target,
                href:
                    target === 'sales'
                        ? scopedLink('/transactions/sales', scope)
                        : scopedLink('/transactions', scope, target ? { module: target } : {}),
            })),
    }));
}

function masterGroups(workspace: Workspace, scope: Scope, path: string, section: string | null): Group[] {
    const table = path.match(/^\/master\/([^/]+)/)?.[1];
    const currentTable =
        path === '/menus/create' || table === 'ms_item_variants' || table === 'ms_variant_prices' ? 'ms_items' : table;
    const division = scope.division ?? divisionsOf(workspace)[0];
    const catalog = { division, outletId: scope.division ? scope.outletId : 0 };
    const groups: Group[] = division
        ? masterData.map(([label, icon, items]) => ({
              label,
              icon,
              entries: items.flatMap(([name, target]) => {
                  const outletId = masterOutlet(workspace, target, division.id, catalog.outletId);
                  if (outletId === null) return [];
                  return {
                      label: name,
                      active: currentTable === target,
                      href: scopedLink(`/master/${target}`, { division, outletId }, { kind: division.kind }),
                  };
              }),
          }))
        : [];
    const dashboard = (name: string) => scopedLink('/dashboard', scope, { section: name });
    const isDashboard = path === '/dashboard';
    const can = workspace.can;
    groups.push({
        label: 'Organisasi',
        icon: 'building',
        entries: [
            { label: 'Divisi', href: dashboard('businesses'), active: isDashboard && section === 'businesses' },
            { label: 'Outlet', href: dashboard('outlets'), active: isDashboard && section === 'outlets' },
            ...(can['admin.create'] || can['admin.assign'] || can['staff.create']
                ? [{ label: 'Pengguna', href: scopedLink('/users', scope), active: path === '/users' }]
                : []),
            ...(can['role.manage']
                ? [{ label: 'Peran & izin', href: scopedLink('/roles', scope), active: path.startsWith('/roles') }]
                : []),
        ],
    });
    return groups;
}

// Staff who may only view the catalog see it through their own outlet.
function masterOutlet(workspace: Workspace, table: string, divisionId: number, outletId: number) {
    if (canOpenMaster(table, workspace.can, workspace.role, outletId > 0)) return outletId;
    const fallback = workspace.navigationOutlets.find((outlet) => outlet.businessId === divisionId);
    return fallback && canOpenMaster(table, workspace.can, workspace.role, true) ? fallback.id : null;
}

function NavGroup({ group }: { group: Group }) {
    const open = group.entries.some((entry) => entry.active);
    return (
        <details open={open} className="group">
            <summary
                className={`${itemClass} cursor-pointer list-none text-work-light-sage hover:bg-white/10 hover:text-white [&::-webkit-details-marker]:hidden`}
            >
                <NavIcon name={group.icon} />
                <span className="flex-1">{group.label}</span>
                <svg
                    aria-hidden="true"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    className="size-3.5 transition group-open:rotate-90"
                >
                    <path d="m9 6 6 6-6 6" />
                </svg>
            </summary>
            <ul className="mt-1 mb-2 ml-5 space-y-0.5 border-l border-white/10 pl-3">
                {group.entries.map((entry) => (
                    <li key={entry.label}>
                        <Link
                            href={entry.href}
                            aria-current={entry.active ? 'page' : undefined}
                            className={`block rounded-lg px-3 py-2 text-sm transition ${tone(entry.active)}`}
                        >
                            {entry.label}
                        </Link>
                    </li>
                ))}
            </ul>
        </details>
    );
}

function SectionLabel({ children }: { children: string }) {
    return (
        <p className="px-3 pt-6 pb-2 text-[10px] font-semibold tracking-[0.24em] text-work-sage uppercase first:pt-0">
            {children}
        </p>
    );
}

export default function WorkspaceNavigation({ workspace }: { workspace: Workspace }) {
    const { url } = usePage();
    const [path, query = ''] = url.split('#')[0].split('?');
    const params = new URLSearchParams(query);
    const scope = currentScope(workspace, url);
    const section = params.get('section');
    const overview = path === '/dashboard' && !section;
    const operationsGroups = operationGroups(workspace.can, scope, path, params.get('module')).filter(
        (group) => group.entries.length > 0,
    );
    const dataGroups = masterGroups(workspace, scope, path, section).filter((group) => group.entries.length > 0);

    return (
        <>
            <SectionLabel>Operasional</SectionLabel>
            <Link
                href={scopedLink('/dashboard', scope)}
                aria-current={overview ? 'page' : undefined}
                className={`${itemClass} ${tone(overview)}`}
            >
                <NavIcon name="grid" />
                Ringkasan
            </Link>
            {operationsGroups.map((group) => (
                <NavGroup key={group.label} group={group} />
            ))}
            {dataGroups.length > 0 && <SectionLabel>Data master</SectionLabel>}
            {dataGroups.map((group) => (
                <NavGroup key={group.label} group={group} />
            ))}
        </>
    );
}
