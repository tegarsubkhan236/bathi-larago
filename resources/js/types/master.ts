export type Column = {
    name: string;
    type: string;
    nullable: boolean;
    primary: boolean;
    auto: boolean;
    default: string | null;
    reference: string;
};
export type RecordRow = Record<string, unknown> & {
    id?: number | string | null;
};
export type DetailSection = { table: string; label: string; rows: RecordRow[] };
export type RecipeIngredient = { stockItemId: number; quantity: string };
export type RecipeData = {
    components: (RecipeIngredient & { variantId: number })[];
    stockItems: { id: number; name: string; unit: string }[];
};
export type MasterCategory = {
    id: number;
    outletId: number;
    name: string;
    code: string;
};
export type MenuStockItem = { id: number; outletId: number; name: string; unit: string };
export type ModifierOption = {
    id: number;
    name: string;
    price: string;
    stockItemId: number;
    quantity: string;
    stockName?: string;
    stockUnit?: string;
};
export type ModifierGroup = {
    id: number;
    variantId: number;
    name: string;
    min: number;
    max: number;
    options: ModifierOption[];
};
