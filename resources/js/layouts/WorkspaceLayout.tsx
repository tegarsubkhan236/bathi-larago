import DataMasterNavigation from '../components/DataMasterNavigation';
import OperationsNavigation from '../components/OperationsNavigation';
import { Head, Link, useForm } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';
import Brand from '../components/Brand';
import NavIcon from '../components/NavIcon';

import type { Workspace } from '../types/workspace';

const linkClass =
    'flex shrink-0 items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition hover:bg-white/10 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-accent lg:mb-1';

export default function WorkspaceLayout({
    workspace,
    active,
    title,
    outletId,
    children,
    overview = false,
}: {
    workspace: Workspace;
    active?: 'roles' | 'master' | 'transactions';
    overview?: boolean;
    title: string;
    outletId?: number;
    children: ReactNode;
}) {
    const logout = useForm({});
    const [menuOpen, setMenuOpen] = useState(false);
    const businessId = workspace.business?.id ?? workspace.businesses?.[0]?.id ?? 0;
    return (
        <div className="min-h-screen bg-work-canvas text-work-ink lg:grid lg:grid-cols-[250px_minmax(0,1fr)]">
            <Head title={title} />
            <a
                href="#main-content"
                className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-lg focus:bg-work-paper focus:px-4 focus:py-3"
            >
                Langsung ke konten utama
            </a>
            <aside className="flex flex-col bg-work-night text-work-paper lg:sticky lg:top-0 lg:h-screen">
                <div className="flex items-center justify-between px-5 py-5 lg:px-6 lg:py-7">
                    <Brand inverse />
                    <button
                        type="button"
                        aria-expanded={menuOpen}
                        aria-controls="workspace-navigation"
                        onClick={() => setMenuOpen(!menuOpen)}
                        className="min-h-11 rounded-lg border border-work-sage px-3 text-sm font-semibold lg:hidden"
                    >
                        {menuOpen ? 'Tutup menu' : 'Menu'}
                    </button>
                </div>
                <nav
                    id="workspace-navigation"
                    aria-label="Navigasi utama"
                    onClick={(event) => {
                        if (event.target instanceof Element && event.target.closest('a[href]')) setMenuOpen(false);
                    }}
                    className={`${menuOpen ? 'flex' : 'hidden'} max-h-[65dvh] flex-col gap-1 overflow-y-auto px-3 pb-4 lg:block lg:max-h-none lg:min-h-0 lg:flex-1 lg:pt-5`}
                >
                    <p className="hidden px-3 pb-3 text-[10px] font-semibold tracking-[0.24em] text-work-sage uppercase lg:block">
                        Workspace
                    </p>
                    <Link
                        href={businessId ? `/dashboard?business_id=${businessId}` : '/dashboard'}
                        aria-current={overview ? 'page' : undefined}
                        className={`${linkClass} ${overview ? 'bg-work-accent text-work-night' : 'text-work-light-sage hover:text-white'}`}
                    >
                        <NavIcon name="grid" />
                        Ringkasan
                    </Link>
                    <OperationsNavigation businessId={businessId} can={workspace.can} />
                    <DataMasterNavigation
                        workspace={workspace}
                        managementActive={active === 'roles' || (active === 'master' && !outletId)}
                        outletId={outletId}
                    />
                </nav>
                <div className="hidden border-t border-white/10 p-4 lg:block">
                    <div className="flex items-center gap-3 rounded-xl bg-white/5 p-3">
                        <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-work-accent text-sm font-bold text-work-night">
                            {workspace.user.name.slice(0, 1).toUpperCase()}
                        </span>
                        <div className="min-w-0">
                            <p className="truncate text-sm font-semibold">{workspace.user.name}</p>
                            <p className="truncate text-xs capitalize text-work-sage">
                                {workspace.role.replaceAll('_', ' ')}
                            </p>
                        </div>
                    </div>
                </div>
            </aside>
            <div className="min-w-0">
                <header className="flex min-h-16 items-center justify-between gap-4 border-b border-work-line bg-work-paper px-5 sm:px-8 lg:px-10">
                    <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 py-2 text-xs font-medium text-work-muted sm:text-sm">
                        <span className="hidden sm:inline">Workspace</span>
                        <span aria-hidden="true" className="hidden text-work-sage sm:inline">
                            /
                        </span>
                        <span className="truncate font-semibold text-work-ink">{title}</span>
                        {workspace.business && (
                            <span className="max-w-full wrap-anywhere rounded-lg bg-work-mist px-2.5 py-1 text-xs text-work-forest">
                                {workspace.business.name}
                            </span>
                        )}
                    </div>
                    <div className="flex shrink-0 items-center gap-3">
                        <span className="hidden text-right sm:block">
                            <span className="block text-xs font-semibold text-work-ink">{workspace.user.name}</span>
                            <span className="block max-w-40 truncate text-[11px] text-work-muted">
                                {workspace.user.email}
                            </span>
                        </span>
                        <button
                            type="button"
                            onClick={() => logout.post('/logout')}
                            disabled={logout.processing}
                            className="rounded-lg border border-work-line bg-white px-3.5 py-2 text-xs font-semibold text-work-forest hover:bg-work-mist disabled:opacity-60"
                        >
                            {logout.processing ? 'Sedang keluar…' : 'Keluar'}
                        </button>
                    </div>
                </header>
                <main
                    id="main-content"
                    tabIndex={-1}
                    className="mx-auto max-w-[1500px] space-y-7 px-5 py-7 sm:px-8 lg:px-10 lg:py-9"
                >
                    {children}
                </main>
            </div>
        </div>
    );
}
