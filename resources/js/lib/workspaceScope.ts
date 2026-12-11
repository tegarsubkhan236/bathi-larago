import type { Workspace } from '../types/workspace';

export type Division = NonNullable<Workspace['business']>;
export type Scope = { division?: Division; outletId: number };

const pageParams = ['page', 'search', 'location_id', 'parent_column', 'parent_id'];

export function divisionsOf(workspace: Pick<Workspace, 'business' | 'businesses'>): Division[] {
    const divisions = workspace.businesses?.length ? workspace.businesses : [];
    if (workspace.business && !divisions.some((division) => division.id === workspace.business?.id)) {
        return [workspace.business, ...divisions];
    }
    return divisions;
}

export const outletFromUrl = (url: string) =>
    Number(new URLSearchParams(url.split('#')[0].split('?')[1] ?? '').get('outlet_id') ?? 0) || 0;

export function currentScope(workspace: Pick<Workspace, 'business' | 'businesses'>, url: string): Scope {
    const params = new URLSearchParams(url.split('?')[1] ?? '');
    const divisions = divisionsOf(workspace);
    const requested = Number(params.get('business_id') ?? 0);
    const division =
        workspace.business ??
        divisions.find((entry) => entry.id === requested) ??
        (divisions.length === 1 ? divisions[0] : undefined);
    return { division, outletId: outletFromUrl(url) };
}

export function scopedLink(path: string, scope: Scope, extra: Record<string, string> = {}) {
    const params = new URLSearchParams();
    if (scope.division) params.set('business_id', String(scope.division.id));
    for (const [key, value] of Object.entries(extra)) params.set(key, value);
    if (scope.outletId) params.set('outlet_id', String(scope.outletId));
    const query = params.toString();
    return query ? `${path}?${query}` : path;
}

// Keeps the visitor on the same kind of page while the header scope changes.
export function rescopedUrl(url: string, scope: Scope) {
    const [path, query = ''] = url.split('#')[0].split('?');
    const params = new URLSearchParams(query);
    for (const name of pageParams) params.delete(name);
    params.delete('outlet_id');
    params.delete('business_id');
    const extra = Object.fromEntries(params);
    const master = path.match(/^\/master\/([^/]+)/);
    if (master) {
        const table = ['ms_item_variants', 'ms_variant_prices'].includes(master[1]) ? 'ms_items' : master[1];
        return scopedLink(`/master/${table}`, scope, scope.division ? { kind: scope.division.kind } : extra);
    }
    if (path.startsWith('/transactions/sales')) return scopedLink('/transactions/sales', scope);
    if (path === '/menus/create') return scopedLink(path, scope);
    return scopedLink(path, scope, extra);
}
