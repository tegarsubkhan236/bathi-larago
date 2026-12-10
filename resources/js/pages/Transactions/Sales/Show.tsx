import BackLink from '../../../components/BackLink';
import SaleDetail from '../../../components/transactions/SaleDetail';
import WorkspaceLayout from '../../../layouts/WorkspaceLayout';
import { salesUrl } from '../../../lib/sales';
import type { Sale, SaleLine, SalePayment } from '../../../types/transactions';
import type { Workspace } from '../../../types/workspace';

type Props = {
    workspace: Workspace;
    sale: Sale;
    lines: SaleLine[] | null;
    payments: SalePayment[] | null;
};

export default function SaleShow({ workspace, sale, lines, payments }: Props) {
    const title = sale.invoice ?? sale.code;
    return (
        <WorkspaceLayout workspace={workspace} active="transactions" title={title}>
            <div className="mx-auto max-w-4xl space-y-6">
                <BackLink href={salesUrl(workspace.business?.id ?? 0)}>Kembali ke riwayat penjualan</BackLink>
                <header>
                    <h1 className="font-[Georgia,serif] text-4xl tracking-tight">{title}</h1>
                    {workspace.business && <p className="mt-2 text-sm text-work-muted">{workspace.business.name}</p>}
                </header>
                <SaleDetail sale={sale} lines={lines} payments={payments} />
            </div>
        </WorkspaceLayout>
    );
}
