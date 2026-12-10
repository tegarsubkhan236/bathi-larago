export type Role = {
    id: number;
    name: string;
    slug: string;
    is_system: boolean;
    is_active: boolean;
};
export type Permission = { id: number; name: string; slug: string };
export type Grant = { role_id: number; permission_id: number };
