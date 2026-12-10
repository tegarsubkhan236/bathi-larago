export type OperationRecord = {
    reference: string;
    subject: string;
    detail: string;
    status: string;
};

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
    CASH_IN: 'Kas masuk',
    CASH_OUT: 'Kas keluar',
    SALE: 'Penjualan',
    PO_RECEIPT: 'Penerimaan pembelian',
    PURCHASE_RETURN: 'Retur pemasok',
    TRANSFER_OUT: 'Transfer keluar',
    TRANSFER_IN: 'Transfer masuk',
    ADJUSTMENT: 'Penyesuaian',
};

export default function OperationRecords({
    rows,
    hasDivision,
}: {
    rows: OperationRecord[] | null;
    hasDivision: boolean;
}) {
    return (
        <>
            {rows?.length ? (
                <ul className="divide-y divide-work-line rounded-xl border border-work-line bg-work-paper">
                    {rows.map((row, index) => (
                        <li key={index} className="flex flex-wrap items-start justify-between gap-3 p-4">
                            <div>
                                <p className="font-semibold">{row.reference}</p>
                                <p className="mt-1 text-sm">{row.subject}</p>
                                <p className="mt-1 text-sm text-work-muted">{row.detail}</p>
                            </div>
                            {row.status && (
                                <span className="rounded-full bg-work-mist px-3 py-1 text-sm">
                                    {labels[row.status] ?? row.status.replaceAll('_', ' ')}
                                </span>
                            )}
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="rounded-xl border border-work-line bg-work-paper p-5 text-sm text-work-muted">
                    {hasDivision ? 'Belum ada catatan pada halaman ini.' : 'Pilih divisi untuk melihat catatan.'}
                </p>
            )}
        </>
    );
}
