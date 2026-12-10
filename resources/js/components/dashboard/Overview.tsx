import type { Business, Outlet } from '../../types/dashboard';
import { BusinessTable, OutletTable } from './DirectoryTables';

export default function Overview({
    business,
    outlet,
    visibleBusinesses,
    visibleOutlets,
    roleLabel,
    isAdmin,
}: {
    business?: Business;
    outlet?: Outlet;
    visibleBusinesses: Business[];
    visibleOutlets: Outlet[];
    roleLabel: string;
    isAdmin: boolean;
}) {
    return (
        <>
            <div className="grid gap-3 sm:grid-cols-3">
                <Metric label="Divisi" value={String(visibleBusinesses.length)} detail="Dalam jangkauan akun Anda" />
                <Metric
                    label="Outlet terlihat"
                    value={business ? String(visibleOutlets.length) : '—'}
                    detail={business ? business.name : 'Pilih divisi untuk melihat'}
                />
                <Metric
                    label="Peran akun"
                    value={roleLabel}
                    detail={isAdmin ? 'Akses pengelola' : 'Akses operasional'}
                />
            </div>
            <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_280px]">
                <div className="min-w-0">
                    {business ? (
                        <OutletTable outlets={visibleOutlets} businessName={business.name} />
                    ) : (
                        <BusinessTable businesses={visibleBusinesses} isAdmin={isAdmin} />
                    )}
                </div>
                <section className="overflow-hidden rounded-2xl bg-work-night-soft p-5 text-work-paper sm:p-6">
                    <p className="text-[11px] font-semibold tracking-[0.22em] text-work-accent uppercase">
                        Konteks kerja
                    </p>
                    <h2 className="mt-5 font-[Georgia,serif] text-3xl leading-tight tracking-tight">
                        {business ? business.name : 'Semua unit, satu tempat.'}
                    </h2>
                    <p className="mt-3 text-sm leading-6 text-work-light-sage">
                        {business
                            ? 'Kelola outlet dan anggota yang berada dalam cakupan divisi ini.'
                            : 'Buka satu unit divisi untuk melihat outlet dan mengelola akses tim.'}
                    </p>
                    <div className="mt-8 border-t border-white/15 pt-5 text-xs text-work-light-sage">
                        <span className="block uppercase tracking-[0.18em] text-work-sage">Akses saat ini</span>
                        <span className="mt-2 block text-sm font-semibold capitalize text-white">{roleLabel}</span>
                        {outlet && <span className="mt-1 block">{outlet.name}</span>}
                    </div>
                </section>
            </div>
        </>
    );
}

function Metric({ label, value, detail }: { label: string; value: string; detail: string }) {
    return (
        <section className="relative overflow-hidden rounded-2xl border border-work-line bg-work-paper p-5 sm:p-6">
            <p className="text-[11px] font-semibold tracking-[0.18em] text-work-muted uppercase">{label}</p>
            <p className="mt-5 truncate font-[Georgia,serif] text-4xl leading-none tracking-[-0.05em] text-work-ink capitalize">
                {value}
            </p>
            <p className="mt-3 truncate text-xs text-work-muted">{detail}</p>
        </section>
    );
}
