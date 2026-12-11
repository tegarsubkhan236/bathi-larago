import MasterMappingNavigation from '../components/master/MasterMappingNavigation';
import type { NavigationOutlet } from '../types/workspace';
import ValidationErrors from '../components/ValidationErrors';
import TeamAdministration from '../components/dashboard/TeamAdministration';
import OutletDirectory from '../components/dashboard/OutletDirectory';
import BusinessDirectory from '../components/dashboard/BusinessDirectory';
import Overview from '../components/dashboard/Overview';
import { usePage } from '@inertiajs/react';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import { outletFromUrl } from '../lib/workspaceScope';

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
    const selectedOutlet = outletFromUrl(usePage().url);
    const listedOutlets = selectedOutlet
        ? visibleOutlets.filter((entry) => entry.id === selectedOutlet)
        : visibleOutlets;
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
            title={sectionTitle(section)}
        >
            <ValidationErrors dashboard />

            <div className="flex flex-wrap items-end justify-between gap-5">
                <div>
                    <p className="mb-2 text-[11px] font-bold tracking-[0.23em] text-work-forest uppercase">
                        {section === 'overview' ? 'Bathi / Ringkasan' : 'Data master / Organisasi'}
                    </p>
                    <h1 className="font-[Georgia,serif] text-4xl leading-tight tracking-[-0.045em] text-work-ink sm:text-5xl">
                        {section === 'overview' ? `Selamat datang, ${firstName}.` : sectionTitle(section)}
                    </h1>
                    <p className="mt-2 text-sm text-work-muted">{sectionDescription(section, business?.name)}</p>
                </div>
            </div>

            {section === 'overview' && (
                <Overview
                    business={business}
                    outlet={outlet}
                    visibleBusinesses={visibleBusinesses}
                    visibleOutlets={listedOutlets}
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
                    visibleOutlets={listedOutlets}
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
