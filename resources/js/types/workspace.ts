import type { BusinessKind } from '../lib/masterGroups';

export type NavigationOutlet = {
    id: number;
    name: string;
    businessId: number;
    kind: BusinessKind;
};

export type Workspace = {
    user: { name: string; email: string };
    role: string;
    navigationOutlets: NavigationOutlet[];
    can: Record<string, boolean>;
    business?: { id: number; name: string; kind: 'food_beverage' | 'retail' };
    businesses?: { id: number; name: string; kind: 'food_beverage' | 'retail' }[];
};
