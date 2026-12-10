import { Link } from '@inertiajs/react';
import NavIcon from './NavIcon';
import { masterLanding } from '../lib/masterGroups';
import type { Workspace } from '../types/workspace';

const linkClass =
    'flex max-w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition hover:bg-white/10 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-accent lg:mb-1';

export default function DataMasterNavigation({
    workspace,
    managementActive = false,
    outletId = 0,
}: {
    workspace: Pick<Workspace, 'business' | 'businesses' | 'role' | 'can' | 'navigationOutlets'>;
    managementActive?: boolean;
    outletId?: number;
}) {
    const table = masterLanding(workspace.can, workspace.role);
    const outlets = table ? workspace.navigationOutlets : [];
    const division = workspace.business?.id ?? workspace.businesses?.[0]?.id ?? 0;
    const appearance = (active: boolean) =>
        `${linkClass} ${active ? 'bg-work-accent text-work-night' : 'text-work-light-sage hover:text-white'}`;

    return (
        <>
            <p className="hidden px-3 pb-3 pt-7 text-[10px] font-semibold tracking-[0.24em] text-work-sage uppercase lg:block">
                Data master
            </p>
            <Link
                href={`/dashboard?section=master&business_id=${division}`}
                aria-current={managementActive ? 'page' : undefined}
                className={appearance(managementActive)}
            >
                <NavIcon name="building" />
                Data master
            </Link>
            {outlets.map((outlet) => (
                <Link
                    key={outlet.id}
                    href={`/master/${table}?business_id=${outlet.businessId}&kind=${outlet.kind}&outlet_id=${outlet.id}`}
                    aria-current={outlet.id === outletId ? 'page' : undefined}
                    className={appearance(outlet.id === outletId)}
                >
                    <NavIcon name={outlet.kind === 'food_beverage' ? 'receipt' : 'pin'} />
                    <span className="wrap-anywhere">{outlet.name}</span>
                </Link>
            ))}
        </>
    );
}
