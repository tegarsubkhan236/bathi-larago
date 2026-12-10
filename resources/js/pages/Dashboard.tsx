import MasterMappingNavigation from '../components/master/MasterMappingNavigation';
import ManagementNavigation from '../components/ManagementNavigation';
import type { NavigationOutlet } from '../types/workspace';
import ValidationErrors from '../components/ValidationErrors';
import TeamAdministration from '../components/dashboard/TeamAdministration';
import OutletDirectory from '../components/dashboard/OutletDirectory';
import BusinessDirectory from '../components/dashboard/BusinessDirectory';
import Overview from '../components/dashboard/Overview';
import { Link } from '@inertiajs/react';
import WorkspaceLayout from '../layouts/WorkspaceLayout';

import type { Business, Outlet, Role } from '../types/dashboard';
type Props = {
    initialSection?: string;
    navigationOutlets: NavigationOutlet[];
    user: { name: string; email: string };
    role: string;
    isAdmin: boolean;
    can: Record<string, boolean>;
    business?: Business;
    outlet?: Outlet;
    staffRoles?: Role[];
    adminRoles?: Role[];
    businesses?: Business[];
    outlets?: Outlet[];
};

type Section = 'overview' | 'master' | 'businesses' | 'outlets' | 'team';

export default function Dashboard({
    initialSection,
    navigationOutlets,
    user,
    role,
    isAdmin,
    can,
    business,
    outlet,
    staffRoles = [],
    adminRoles = [],
    businesses = [],
    outlets = [],
}: Props) {
    const section = ['master', 'businesses', 'outlets', 'team'].includes(initialSection ?? '')
        ? (initialSection as Section)
        : 'overview';
    const visibleBusinesses = isAdmin ? businesses : business ? [business] : [];
    const visibleOutlets = isAdmin ? outlets : outlet ? [outlet] : [];
    const canManageTeam = isAdmin && (can['admin.create'] || can['admin.assign'] || can['staff.create']);
    const roleLabel = role.replaceAll('_', ' ');
    const firstName = user.name.trim().split(/\s+/)[0] || user.name;
    return (
        <WorkspaceLayout
            workspace={{
                user,
                role,
                business,
                businesses: visibleBusinesses,
                can,
                navigationOutlets,
            }}
            active={section === 'overview' ? undefined : 'master'}
            overview={section === 'overview'}
            title={sectionTitle(section)}
        >
            <ValidationErrors dashboard />

            <div className="flex flex-wrap items-end justify-between gap-5">
                <div>
                    <p className="mb-2 text-[11px] font-bold tracking-[0.23em] text-work-forest uppercase">
                        {section === 'overview' ? 'Bathi / Ringkasan' : 'Data master / Master'}
                    </p>
                    <h1 className="font-[Georgia,serif] text-4xl leading-tight tracking-[-0.045em] text-work-ink sm:text-5xl">
                        {section === 'overview' ? `Selamat datang, ${firstName}.` : sectionTitle(section)}
                    </h1>
                    <p className="mt-2 text-sm text-work-muted">{sectionDescription(section, business?.name)}</p>
                </div>
                {isAdmin && section !== 'master' && section !== 'businesses' && visibleBusinesses.length > 0 && (
                    <div className="flex max-w-full items-center gap-2 overflow-x-auto rounded-xl border border-work-line bg-work-paper p-1.5">
                        {visibleBusinesses.map((item) => (
                            <Link
                                key={item.id}
                                href={`/dashboard?business_id=${item.id}&section=${section}`}
                                aria-current={business?.id === item.id ? 'page' : undefined}
                                className={`whitespace-nowrap rounded-lg px-3 py-2 text-xs font-semibold transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-forest ${business?.id === item.id ? 'bg-work-night-soft text-white' : 'text-work-forest hover:bg-work-mist'}`}
                            >
                                {item.name}
                            </Link>
                        ))}
                    </div>
                )}
            </div>

            {section !== 'overview' && (
                <ManagementNavigation
                    can={can}
                    businessId={business?.id ?? visibleBusinesses[0]?.id ?? 0}
                    active={section}
                />
            )}

            {section === 'overview' && (
                <Overview
                    business={business}
                    outlet={outlet}
                    visibleBusinesses={visibleBusinesses}
                    visibleOutlets={visibleOutlets}
                    roleLabel={roleLabel}
                    isAdmin={isAdmin}
                />
            )}
            {section === 'master' && <MasterMappingNavigation businesses={visibleBusinesses} can={can} role={role} />}
            {section === 'businesses' && (
                <BusinessDirectory visibleBusinesses={visibleBusinesses} isAdmin={isAdmin} can={can} />
            )}
            {section === 'outlets' && (
                <OutletDirectory
                    business={business}
                    visibleBusinesses={visibleBusinesses}
                    visibleOutlets={visibleOutlets}
                    can={can}
                />
            )}
            {section === 'team' && canManageTeam && (
                <TeamAdministration
                    business={business}
                    visibleBusinesses={visibleBusinesses}
                    visibleOutlets={visibleOutlets}
                    can={can}
                    adminRoles={adminRoles}
                    staffRoles={staffRoles}
                />
            )}
        </WorkspaceLayout>
    );
}

function sectionTitle(section: Section) {
    return {
        overview: 'Ringkasan',
        master: 'Master',
        businesses: 'Divisi',
        outlets: 'Outlet',
        team: 'Pengguna',
    }[section];
}

function sectionDescription(section: Section, businessName?: string) {
    switch (section) {
        case 'overview':
            return 'Gambaran singkat unit usaha dan outlet yang dapat Anda akses.';
        case 'businesses':
            return 'Pilih unit untuk membuka konteks kerja dan melihat outletnya.';
        case 'outlets':
            return businessName
                ? `Daftar outlet yang tersedia di ${businessName}.`
                : 'Pilih unit divisi untuk menampilkan daftar outlet.';
        case 'team':
            return businessName
                ? `Kelola anggota dan cakupan akses di ${businessName}.`
                : 'Pilih unit divisi sebelum mengelola anggota.';
    }
}
