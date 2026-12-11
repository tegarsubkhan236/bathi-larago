import { Head, useForm } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';
import Brand from '../components/Brand';
import ScopePicker from '../components/ScopePicker';
import WorkspaceNavigation from '../components/WorkspaceNavigation';

import type { Workspace } from '../types/workspace';

export default function WorkspaceLayout({
    workspace,
    title,
    children,
}: {
    workspace: Workspace;
    title: string;
    children: ReactNode;
}) {
    const logout = useForm({});
    const [menuOpen, setMenuOpen] = useState(false);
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
                    className={`${menuOpen ? 'flex' : 'hidden'} max-h-[65dvh] flex-col gap-1 overflow-y-auto px-3 pb-4 lg:flex lg:max-h-none lg:min-h-0 lg:flex-1 lg:pt-2`}
                >
                    <WorkspaceNavigation workspace={workspace} />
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
                    <div className="flex min-w-0 flex-wrap items-center gap-x-6 gap-y-2 py-3">
                        <span className="truncate text-sm font-semibold text-work-ink">{title}</span>
                        <ScopePicker workspace={workspace} />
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
