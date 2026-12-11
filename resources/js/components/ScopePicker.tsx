import { router, usePage } from '@inertiajs/react';
import { currentScope, divisionsOf, rescopedUrl } from '../lib/workspaceScope';
import type { Workspace } from '../types/workspace';

const selectClass =
    'min-h-10 max-w-48 rounded-lg border border-work-line bg-white px-2.5 text-xs font-semibold text-work-forest focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-forest sm:text-sm';
const labelClass = 'text-[10px] font-semibold tracking-[0.18em] text-work-muted uppercase';

export default function ScopePicker({ workspace }: { workspace: Workspace }) {
    const { url } = usePage();
    const divisions = divisionsOf(workspace);
    const scope = currentScope(workspace, url);
    const outlets = workspace.navigationOutlets.filter(
        (outlet) => !scope.division || outlet.businessId === scope.division.id,
    );
    if (divisions.length === 0 && outlets.length === 0) return null;
    const visit = (divisionId: number, outletId: number) => {
        const division = divisions.find((entry) => entry.id === divisionId);
        router.visit(rescopedUrl(url, { division, outletId }));
    };

    return (
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2" role="group" aria-label="Cakupan data">
            <label className="flex items-center gap-2">
                <span className={labelClass}>Divisi</span>
                {divisions.length > 1 ? (
                    <select
                        value={scope.division?.id ?? 0}
                        onChange={(event) => visit(Number(event.target.value), 0)}
                        className={selectClass}
                    >
                        <option value={0} disabled>
                            Pilih divisi
                        </option>
                        {divisions.map((division) => (
                            <option key={division.id} value={division.id}>
                                {division.name}
                            </option>
                        ))}
                    </select>
                ) : (
                    <span className="text-sm font-semibold text-work-forest">{scope.division?.name ?? '—'}</span>
                )}
            </label>
            {outlets.length > 0 && (
                <label className="flex items-center gap-2">
                    <span className={labelClass}>Outlet</span>
                    <select
                        value={scope.outletId}
                        onChange={(event) => {
                            const outlet = outlets.find((entry) => entry.id === Number(event.target.value));
                            visit(outlet?.businessId ?? scope.division?.id ?? 0, outlet?.id ?? 0);
                        }}
                        className={selectClass}
                    >
                        <option value={0}>Semua outlet</option>
                        {outlets.map((outlet) => (
                            <option key={outlet.id} value={outlet.id}>
                                {outlet.name}
                            </option>
                        ))}
                    </select>
                </label>
            )}
        </div>
    );
}
