export type Register = {
    id: number;
    name: string;
    outletId: number;
    shiftId: number | null;
    salesLocation?: string | null;
    mine?: boolean;
};

export type CheckoutOption = {
    id: number | null;
    variantId: number;
    groupId: number;
    groupName: string;
    min: number;
    max: number;
    name: string;
    amount: string;
};

export type ReceiptLine = StockChoice & {
    remaining: string;
    documentId?: number;
};

export type ReturnTask = {
    id: number;
    name: string;
    status: string;
    reasonCode: string;
};

export type StockChoice = {
    id: number;
    name: string;
    outletId?: number;
    code?: string;
    category?: string;
    barcode?: string | null;
};

export type CheckoutProduct = StockChoice & {
    outletId: number;
    channel: string;
    amount: string;
    barcode: string | null;
    tiers: PriceTier[];
};

export type PriceTier = { minQuantity: string; amount: string };

export type Sale = {
    id: number;
    code: string;
    invoice: string | null;
    outlet: string;
    channel: string;
    ordered: string;
    status: string;
    total: string;
};

export type SaleLine = {
    name: string;
    variant: string | null;
    quantity: string;
    unitPrice: string;
    extras: string | null;
    total: string;
};

export type SalePayment = { method: string; amount: string };

export type OperationColumn = {
    label: string;
    kind?: 'money' | 'number' | 'time' | 'status';
};

export type OperationRow = { cells: (string | null)[] };

export type StockRecord = {
    reference: string;
    subject: string;
    detail: string;
    status: string;
};
