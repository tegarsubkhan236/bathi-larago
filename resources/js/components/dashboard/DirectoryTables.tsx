import { Link } from '@inertiajs/react';
import type { Business, Outlet } from '../../types/dashboard';
import DashboardIcon from './DashboardIcon';

export function BusinessTable({ businesses, isAdmin }: { businesses: Business[]; isAdmin: boolean }) {
    return (
        <section className="min-w-0 overflow-hidden rounded-2xl border border-work-line bg-work-paper">
            <TableHeading title="Divisi" count={businesses.length} />
            {businesses.length === 0 ? (
                <EmptyTable message="Belum ada unit divisi dalam jangkauan akun ini." />
            ) : (
                <div
                    role="region"
                    aria-label="Daftar divisi"
                    tabIndex={0}
                    className="overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-work-forest"
                >
                    <table className="w-full min-w-[580px] border-collapse text-left text-sm">
                        <thead className="bg-work-mist text-[11px] font-semibold tracking-[0.12em] text-work-muted uppercase">
                            <tr>
                                <th scope="col" className="px-5 py-3.5">
                                    Divisi
                                </th>
                                <th scope="col" className="px-5 py-3.5">
                                    Jenis
                                </th>
                                <th scope="col" className="px-5 py-3.5">
                                    Status
                                </th>
                                <th scope="col" className="px-5 py-3.5 text-right">
                                    Akses
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-work-line-light">
                            {businesses.map((item) => (
                                <tr key={item.id} className="transition hover:bg-work-mist">
                                    <td className="px-5 py-4 font-semibold text-work-ink">{item.name}</td>
                                    <td className="px-5 py-4 text-work-muted">
                                        {item.kind === 'retail' ? 'Retail' : 'Makanan & minuman'}
                                    </td>
                                    <td className="px-5 py-4">
                                        <Status />
                                    </td>
                                    <td className="px-5 py-4 text-right">
                                        {isAdmin ? (
                                            <Link
                                                href={`/dashboard?business_id=${item.id}`}
                                                className="inline-flex items-center gap-1 font-semibold text-work-forest underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-work-forest"
                                            >
                                                Buka <DashboardIcon name="arrow" />
                                            </Link>
                                        ) : (
                                            <span className="text-xs text-work-muted">Unit saya</span>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    );
}

export function OutletTable({ outlets, businessName }: { outlets: Outlet[]; businessName: string }) {
    return (
        <section className="min-w-0 overflow-hidden rounded-2xl border border-work-line bg-work-paper">
            <TableHeading title="Outlet" count={outlets.length} />
            {outlets.length === 0 ? (
                <EmptyTable message="Belum ada outlet yang dapat ditampilkan untuk unit ini." />
            ) : (
                <div
                    role="region"
                    aria-label="Daftar outlet"
                    tabIndex={0}
                    className="overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-work-forest"
                >
                    <table className="w-full min-w-[520px] border-collapse text-left text-sm">
                        <thead className="bg-work-mist text-[11px] font-semibold tracking-[0.12em] text-work-muted uppercase">
                            <tr>
                                <th scope="col" className="px-5 py-3.5">
                                    Outlet
                                </th>
                                <th scope="col" className="px-5 py-3.5">
                                    Divisi
                                </th>
                                <th scope="col" className="px-5 py-3.5">
                                    Status
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-work-line-light">
                            {outlets.map((item) => (
                                <tr key={item.id} className="transition hover:bg-work-mist">
                                    <td className="px-5 py-4 font-semibold text-work-ink">{item.name}</td>
                                    <td className="px-5 py-4 text-work-muted">{businessName}</td>
                                    <td className="px-5 py-4">
                                        <Status />
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    );
}

function TableHeading({ title, count }: { title: string; count: number }) {
    return (
        <div className="flex items-end justify-between gap-4 px-5 py-5 sm:px-6">
            <h2 className="mt-1 font-[Georgia,serif] text-2xl tracking-tight text-work-ink">{title}</h2>
            <span className="rounded-full border border-work-line bg-work-mist px-3 py-1 text-xs font-semibold text-work-forest">
                {count} terdaftar
            </span>
        </div>
    );
}

function Status() {
    return (
        <span className="inline-flex items-center gap-1.5 rounded-full bg-work-positive-bg px-2.5 py-1 text-xs font-semibold text-work-positive">
            <span aria-hidden="true" className="size-1.5 rounded-full bg-work-positive" />
            Aktif
        </span>
    );
}

function EmptyTable({ message }: { message: string }) {
    return <p className="border-t border-work-line-light px-5 py-12 text-center text-sm text-work-muted">{message}</p>;
}
