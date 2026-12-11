const currency = new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 2,
    minimumFractionDigits: 0,
});
const quantity = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 4 });

export const rupiah = (amount: string) => currency.format(Number(amount));
export const saleQuantity = (value: string) => quantity.format(Number(value));

export const saleStatuses: Record<string, string> = {
    COMPLETED: 'Selesai',
    DRAFT: 'Draf',
    VOID: 'Dibatalkan',
};
export const saleChannels: Record<string, string> = {
    WALK_IN: 'Pembelian langsung',
    DINE_IN: 'Makan di tempat',
    TAKEAWAY: 'Bawa pulang',
    DELIVERY: 'Pengantaran',
};
export const paymentMethods: Record<string, string> = {
    CASH: 'Tunai',
    QRIS: 'QRIS',
    CARD: 'Kartu',
    TRANSFER: 'Transfer',
};

export const salesUrl = (businessId: number, page?: number, outletId?: number) =>
    `/transactions/sales?business_id=${businessId}${page && page > 1 ? `&page=${page}` : ''}${outletId ? `&outlet_id=${outletId}` : ''}`;
export const saleUrl = (businessId: number, saleId: number) =>
    `/transactions/sales/${saleId}?business_id=${businessId}`;

export const salePanelClass = 'rounded-xl border border-work-line bg-work-paper';
export const saleLinkClass = 'font-semibold text-work-forest underline underline-offset-4';
