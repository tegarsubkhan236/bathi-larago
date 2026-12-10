import type { OperationColumn, OperationRow } from '../../types/transactions';

const labels: Record<string, string> = {
    OPEN: 'Terbuka',
    CLOSED: 'Ditutup',
    CANCELLED: 'Dibatalkan',
    VOID: 'Dibatalkan',
    COMPLETED: 'Selesai',
    DRAFT: 'Draf',
    REQUESTED: 'Diajukan',
    APPROVED: 'Disetujui',
    SHIPPED: 'Dikirim',
    DESTROYED: 'Dimusnahkan',
    SETTLED: 'Diselesaikan',
    REJECTED: 'Ditolak',
    ORDERED: 'Dipesan',
    RECEIVED: 'Diterima',
    PARTIAL: 'Sebagian',
    POSTED: 'Dibukukan',
    SENT: 'Dikirim',
    CASH: 'Tunai',
    CASH_IN: 'Kas masuk',
    CASH_OUT: 'Kas keluar',
};

const rupiah = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 2 });

function display(column: OperationColumn, value: string | null) {
    if (value == null || value === '') return <span className="text-work-muted">–</span>;
    switch (column.kind) {
        case 'money': {
            const amount = Number(value);
            return <span className={amount < 0 ? 'text-work-error' : undefined}>{rupiah.format(amount)}</span>;
        }
        case 'status':
            return (
                <span className="inline-block rounded-full bg-work-mist px-3 py-1 text-xs font-semibold whitespace-nowrap">
                    {labels[value] ?? value.replaceAll('_', ' ')}
                </span>
            );
        default:
            return value;
    }
}

const alignRight = (column: OperationColumn) => column.kind === 'money' || column.kind === 'number';

export default function OperationTable({
    title,
    columns,
    rows,
    hasDivision,
}: {
    title: string;
    columns: OperationColumn[];
    rows: OperationRow[] | null;
    hasDivision: boolean;
}) {
    return (
        <section aria-labelledby="operation-records-title" className="rounded-xl border border-work-line bg-work-paper">
            <h2 id="operation-records-title" className="px-4 py-3 font-semibold">
                Daftar {title.toLowerCase()}
            </h2>
            {rows?.length ? (
                <div className="overflow-x-auto">
                    <table className="w-full min-w-max text-left text-sm">
                        <thead className="border-y border-work-line bg-work-mist text-work-forest">
                            <tr>
                                {columns.map((column) => (
                                    <th
                                        key={column.label}
                                        scope="col"
                                        className={`px-4 py-2.5 whitespace-nowrap ${alignRight(column) ? 'text-right' : ''}`}
                                    >
                                        {column.label}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-work-line">
                            {rows.map((row, index) => (
                                <tr key={index} className="even:bg-work-mist/35">
                                    {columns.map((column, cell) =>
                                        cell === 0 ? (
                                            <th key={column.label} scope="row" className="px-4 py-3 font-semibold">
                                                {display(column, row.cells[cell])}
                                            </th>
                                        ) : (
                                            <td
                                                key={column.label}
                                                className={`px-4 py-3 ${alignRight(column) ? 'text-right tabular-nums' : ''} ${column.kind === 'time' ? 'whitespace-nowrap text-work-muted tabular-nums' : ''}`}
                                            >
                                                {display(column, row.cells[cell])}
                                            </td>
                                        ),
                                    )}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            ) : (
                <p className="border-t border-work-line px-4 py-5 text-sm text-work-muted">
                    {hasDivision ? 'Belum ada catatan pada halaman ini.' : 'Pilih divisi untuk melihat catatan.'}
                </p>
            )}
        </section>
    );
}
