export type Business = {
    id: number;
    name: string;
    kind: 'food_beverage' | 'retail';
};
export type Outlet = { id: number; name: string };
export type Role = { id: number; name: string; slug: string };
