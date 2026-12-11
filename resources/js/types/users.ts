export type UserEntry = {
    id: number;
    name: string;
    email: string;
    role_id: number;
    role_id_label: string;
    role_slug: string;
    is_admin: boolean;
    is_active: boolean;
    outlet_id: number;
    outlet_id_label: string;
    outlets: string[];
    is_self: boolean;
};

export type Choice = { id: number; name: string; slug?: string };
