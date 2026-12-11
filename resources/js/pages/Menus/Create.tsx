import { Link } from '@inertiajs/react';
import MenuForm from '../../components/master/MenuForm';
import ValidationErrors from '../../components/ValidationErrors';
import WorkspaceLayout from '../../layouts/WorkspaceLayout';
import type { MasterCategory, MenuStockItem } from '../../types/master';
import type { Workspace } from '../../types/workspace';

type Props = {
    businessId: number;
    outletId: number;
    categories: MasterCategory[];
    stockItems: MenuStockItem[];
    workspace: Workspace;
};

export default function MenusCreate({ businessId, outletId, categories, stockItems, workspace }: Props) {
    const outlets = workspace.navigationOutlets.filter((outlet) => outlet.businessId === businessId);
    const context = `business_id=${businessId}&kind=food_beverage${outletId ? `&outlet_id=${outletId}` : ''}`;
    return (
        <WorkspaceLayout workspace={workspace} title="Tambah menu">
            <div className="mx-auto max-w-5xl space-y-6">
                <header>
                    <Link
                        href={`/master/ms_items?${context}`}
                        className="text-sm font-semibold text-work-forest underline"
                    >
                        Kembali ke katalog produk
                    </Link>
                    <h1 className="mt-2 font-[Georgia,serif] text-4xl tracking-tight">Tambah menu</h1>
                    <p className="mt-2 text-sm text-work-muted">
                        Isi nama, ukuran, harga, dan resep dalam satu halaman. Kode dibuat otomatis.
                    </p>
                </header>
                <ValidationErrors />
                <MenuForm
                    businessId={businessId}
                    outletId={outletId}
                    outlets={outlets}
                    categories={categories}
                    stockItems={stockItems}
                />
            </div>
        </WorkspaceLayout>
    );
}
