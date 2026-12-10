import ValidationErrors from '../../components/ValidationErrors';
import BackLink from '../../components/BackLink';
import ActionLink from '../../components/ActionLink';
import DeleteAction from '../../components/DeleteAction';
import RecordForm from '../../components/master/RecordForm';
import RecordDetailsSection from '../../components/master/RecordDetailsSection';
import { masterFieldDisplay, masterFieldLabel as label, masterFieldValue } from '../../lib/masterFields';
import { Form, Link, usePage } from '@inertiajs/react';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { Workspace } from '../../types/workspace';
import {
    masterGroupOf,
    masterGroups,
    masterEditPermission,
    masterLabel,
    outletMasterTables,
    type BusinessKind,
} from '../../lib/masterGroups';
import ProductDetail from '../../components/master/ProductDetail';
import MasterMappingNavigation from '../../components/master/MasterMappingNavigation';
import ManagementNavigation from '../../components/ManagementNavigation';

import type { Column, RecordRow, DetailSection, RecipeData, MasterCategory, ModifierGroup } from '../../types/master';
type Props = {
    table: string;
    title: string;
    columns: Column[];
    rows?: RecordRow[];
    row?: RecordRow;
    sections?: DetailSection[];
    categoryName?: string;
    categories?: MasterCategory[] | null;
    recipe?: RecipeData | null;
    modifiers?: ModifierGroup[] | null;
    businessId: number;
    outletId: number;
    kind: BusinessKind;
    mode: 'index' | 'create' | 'show' | 'edit';
    search?: string;
    page?: number;
    total?: number;
    available: string[];
    workspace: Workspace;
};

const query = (businessId: number, kind: BusinessKind) => `business_id=${businessId}&kind=${kind}`;
export default function MasterIndex({
    table,
    title,
    columns,
    rows = [],
    row,
    sections = [],
    categoryName = '',
    categories,
    recipe,
    modifiers,
    businessId,
    outletId,
    kind,
    mode,
    search = '',
    page = 1,
    total = 0,
    available,
    workspace,
}: Props) {
    const { flash } = usePage();
    const group = masterGroupOf(kind);
    const tables = (outletId > 0 ? outletMasterTables : masterGroups[group]).filter((name) => available.includes(name));
    const base = `/master/${table}`;
    const divisionContext = query(businessId, kind);
    const context = outletId ? `${divisionContext}&outlet_id=${outletId}` : divisionContext;
    const outlet = workspace.navigationOutlets.find((entry) => entry.id === outletId);
    const canEdit = workspace.role === 'super_admin' || Boolean(workspace.can[masterEditPermission[table] ?? '']);
    const outlets = workspace.navigationOutlets.filter((entry) => entry.businessId === businessId);
    const scopeName = outlet?.name ?? workspace.business?.name ?? group;
    const recordURL = row?.id == null ? base : `${base}/${row.id}`;
    const editMode = mode === 'edit';
    const formMode = mode === 'create' || editMode;
    const divisionCatalog = outletId === 0 && businessId > 0;
    const productChild = ['ms_item_variants', 'ms_variant_prices'].includes(table);
    const divisionProduct = table === 'ms_items' && divisionCatalog;
    const pageTitle = divisionProduct
        ? {
              index: 'Katalog produk',
              create: 'Tambah produk',
              show: 'Detail produk',
              edit: 'Ubah produk',
          }[mode]
        : title;
    const pageURL = (number: number) => `${base}?${context}&search=${encodeURIComponent(search)}&page=${number}`;
    const visibleColumns = columns.filter(
        (column) =>
            !['business_id', 'created_at', 'updated_at'].includes(column.name) &&
            column.name !== 'division_id' &&
            (!outlet || column.name !== 'outlet_id'),
    );
    return (
        <WorkspaceLayout workspace={workspace} active="master" title={pageTitle} outletId={outletId}>
            {divisionCatalog && (
                <>
                    <ManagementNavigation can={workspace.can} businessId={businessId} active="master" />
                    <MasterMappingNavigation
                        businesses={workspace.businesses ?? (workspace.business ? [workspace.business] : [])}
                        can={workspace.can}
                        role={workspace.role}
                        selected={{ businessId, table }}
                    />
                </>
            )}
            <div id={divisionCatalog ? 'data-master-divisi' : undefined} className="mx-auto max-w-7xl space-y-6">
                {divisionProduct && mode !== 'index' && (
                    <nav aria-label="Lokasi halaman" className="flex flex-wrap items-center gap-2 text-sm">
                        <Link
                            href={`/dashboard?section=master&business_id=${businessId}`}
                            className="font-semibold text-work-forest underline"
                        >
                            Master
                        </Link>
                        <span aria-hidden="true">/</span>
                        <span>{scopeName}</span>
                        <span aria-hidden="true">/</span>
                        <Link href={base + '?' + context} className="font-semibold text-work-forest underline">
                            Katalog produk
                        </Link>
                    </nav>
                )}
                <header className="flex flex-wrap items-end justify-between gap-4">
                    <div>
                        {(!divisionProduct || mode === 'index') && (
                            <p className="text-[11px] font-bold tracking-[0.23em] text-work-forest uppercase">
                                Data master / {scopeName}
                            </p>
                        )}
                        <h1 className="mt-2 font-[Georgia,serif] text-4xl tracking-tight">{pageTitle}</h1>
                        <p className="mt-2 text-sm text-work-muted">
                            {kind === 'food_beverage' ? 'Makanan & minuman' : 'Retail'}
                        </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-3">
                        {mode === 'index' &&
                            canEdit &&
                            table === 'ms_items' &&
                            kind === 'food_beverage' &&
                            businessId > 0 && (
                                <Link
                                    href={`/menus/create?business_id=${businessId}${outletId ? `&outlet_id=${outletId}` : ''}`}
                                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold text-work-night"
                                >
                                    Tambah menu
                                </Link>
                            )}
                        {mode === 'index' && canEdit && (
                            <Link
                                href={`${base}/create?${context}`}
                                className={
                                    table === 'ms_items' && kind === 'food_beverage' && businessId > 0
                                        ? 'rounded-lg border border-work-line bg-white px-4 py-2 text-sm font-semibold text-work-forest'
                                        : 'rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold text-work-night'
                                }
                            >
                                Tambah {title}
                            </Link>
                        )}
                    </div>
                </header>
                {!divisionCatalog && (
                    <nav
                        aria-label={`Data master ${scopeName}`}
                        className="flex flex-wrap gap-2 rounded-xl border border-work-line bg-work-paper p-4"
                    >
                        {tables.map((name) => (
                            <Link
                                key={name}
                                href={`/master/${name}?${context}`}
                                aria-current={name === table ? 'page' : undefined}
                                className={`rounded-lg px-3 py-2 text-sm ${name === table ? 'bg-work-accent font-semibold text-work-night' : 'bg-work-mist text-work-forest hover:bg-work-line'}`}
                            >
                                {masterLabel(name)}
                            </Link>
                        ))}
                    </nav>
                )}
                {mode !== 'index' && !divisionProduct && (
                    <BackLink href={`${productChild ? '/master/ms_items' : base}?${context}`}>
                        {productChild ? 'Kembali ke produk' : undefined}
                    </BackLink>
                )}
                <ValidationErrors />
                {typeof flash?.menuSuccess === 'string' && (
                    <p role="status" className="text-sm font-semibold text-work-forest">
                        {flash.menuSuccess}
                    </p>
                )}
                {mode === 'index' && (
                    <>
                        <Form key={search} action={base} method="get" className="flex flex-wrap items-end gap-2">
                            <div className="min-w-0 flex-1 sm:flex-none">
                                <label htmlFor="master-search" className="mb-1 block text-sm font-medium">
                                    Cari {title}
                                </label>
                                <input
                                    id="master-search"
                                    type="search"
                                    name="search"
                                    defaultValue={search}
                                    placeholder={`Cari ${title.toLowerCase()}`}
                                    className="min-h-11 w-full rounded-lg border border-work-line bg-white px-3"
                                />
                            </div>
                            <input type="hidden" name="business_id" value={businessId} />
                            <input type="hidden" name="kind" value={kind} />
                            {outletId > 0 && <input type="hidden" name="outlet_id" value={outletId} />}
                            <button className="min-h-11 rounded-lg border border-work-line bg-white px-4 text-sm font-semibold">
                                Cari
                            </button>
                            {search && (
                                <Link
                                    href={`${base}?${context}`}
                                    className="inline-flex min-h-11 items-center px-3 text-sm font-semibold text-work-forest underline"
                                >
                                    Hapus pencarian
                                </Link>
                            )}
                        </Form>
                        <section
                            aria-label={`Daftar ${title}`}
                            tabIndex={0}
                            className="overflow-x-auto rounded-xl border border-work-line bg-work-paper focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-work-forest"
                        >
                            <table className="w-full min-w-max border-collapse text-left text-sm">
                                <thead className="bg-work-mist">
                                    <tr>
                                        {visibleColumns
                                            .filter((column) => !column.auto)
                                            .map((column) => (
                                                <th
                                                    key={column.name}
                                                    scope="col"
                                                    className="border-b border-work-line px-4 py-3 capitalize"
                                                >
                                                    {label(column.name)}
                                                </th>
                                            ))}
                                        <th scope="col" className="border-b border-work-line px-4 py-3">
                                            Tindakan
                                        </th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {rows.map((item, index) => (
                                        <tr
                                            key={String(item.id ?? index)}
                                            className="border-b border-work-line-light last:border-0"
                                        >
                                            {visibleColumns
                                                .filter((column) => !column.auto)
                                                .map((column) => (
                                                    <td
                                                        key={column.name}
                                                        className="max-w-56 wrap-break-word whitespace-normal px-4 py-3"
                                                    >
                                                        {masterFieldDisplay(column.name, item[column.name])}
                                                    </td>
                                                ))}
                                            <td className="px-4 py-3">
                                                <Link
                                                    href={`${base}/${masterFieldValue(item.id, 'undefined')}?${context}`}
                                                    className="font-semibold text-work-forest underline"
                                                >
                                                    Detail
                                                </Link>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                            {rows.length === 0 && (
                                <p className="p-6 text-sm text-work-muted">
                                    {search ? `Tidak ada hasil untuk “${search}”.` : 'Belum ada data.'}
                                </p>
                            )}
                        </section>
                        <nav aria-label="Halaman data" className="flex gap-3 text-sm">
                            <span>
                                {total === 0 ? 0 : (page - 1) * 100 + 1}–{Math.min(page * 100, total)} dari {total}
                            </span>
                            {page > 1 && (
                                <Link href={pageURL(page - 1)} className="text-work-forest underline">
                                    Sebelumnya
                                </Link>
                            )}
                            {page * 100 < total && (
                                <Link href={pageURL(page + 1)} className="text-work-forest underline">
                                    Berikutnya
                                </Link>
                            )}
                        </nav>
                    </>
                )}
                {formMode && (
                    <RecordForm
                        table={table}
                        title={title}
                        editMode={editMode}
                        action={editMode ? recordURL : base}
                        businessId={businessId}
                        kind={kind}
                        outletId={outletId}
                        outlets={outlets}
                        visibleColumns={visibleColumns}
                        categories={table === 'ms_items' ? (categories ?? []) : undefined}
                        row={row}
                    />
                )}
                {mode === 'show' && row && (
                    <>
                        {table === 'ms_items' ? (
                            <ProductDetail
                                product={row}
                                sections={sections}
                                categoryName={categoryName}
                                businessId={businessId}
                                recipe={recipe}
                                modifiers={modifiers}
                                outletId={outletId}
                                editURL={canEdit ? `${recordURL}/edit?${context}` : undefined}
                            />
                        ) : (
                            <>
                                <section className="rounded-xl border border-work-line bg-work-paper p-5">
                                    <div className="flex flex-wrap items-center justify-between gap-3">
                                        <h2 className="text-xl font-semibold">Detail {title}</h2>
                                        {canEdit && (
                                            <ActionLink href={`${recordURL}/edit?${context}`} icon="edit">
                                                Ubah
                                            </ActionLink>
                                        )}
                                    </div>
                                    <dl className="mt-5 grid gap-x-6 gap-y-4 sm:grid-cols-2 lg:grid-cols-3">
                                        {visibleColumns
                                            .filter((column) => !column.auto)
                                            .map((column) => (
                                                <div key={column.name}>
                                                    <dt className="text-xs capitalize text-work-muted">
                                                        {label(column.name)}
                                                    </dt>
                                                    <dd className="break-words text-sm font-semibold">
                                                        {masterFieldDisplay(column.name, row[column.name])}
                                                    </dd>
                                                </div>
                                            ))}
                                    </dl>
                                </section>
                                {sections.length > 0 && (
                                    <div className="space-y-4">
                                        <h2 className="font-[Georgia,serif] text-2xl">Data terkait</h2>
                                        {sections.map((section) => (
                                            <RecordDetailsSection key={section.table} section={section} />
                                        ))}
                                    </div>
                                )}
                            </>
                        )}
                        {canEdit && (
                            <div className="flex justify-end border-t border-work-line pt-4">
                                <DeleteAction action={`${recordURL}?${context}`} />
                            </div>
                        )}
                    </>
                )}
            </div>
        </WorkspaceLayout>
    );
}
