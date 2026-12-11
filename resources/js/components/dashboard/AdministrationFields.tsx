import { Link } from '@inertiajs/react';
import type { Business } from '../../types/dashboard';
import { fieldClass, secondaryButtonClass } from '../../lib/dashboardStyles';
import DashboardIcon from './DashboardIcon';

export function EmptyContext({ businesses }: { businesses: Business[] }) {
    return (
        <section className="rounded-2xl border border-dashed border-work-line bg-work-paper px-6 py-10">
            <span className="grid size-11 place-items-center rounded-xl bg-work-mist text-work-forest">
                <DashboardIcon name="building" />
            </span>
            <h2 className="mt-5 font-[Georgia,serif] text-2xl text-work-ink">Pilih unit divisi dulu</h2>
            <p className="mt-2 max-w-lg text-sm leading-6 text-work-muted">
                Data outlet dan pengelolaan tim selalu mengikuti unit divisi yang Anda pilih.
            </p>
            <div className="mt-5 flex flex-wrap gap-2">
                {businesses.map((item) => (
                    <Link key={item.id} href={`/dashboard?business_id=${item.id}`} className={secondaryButtonClass}>
                        {item.name} <DashboardIcon name="arrow" />
                    </Link>
                ))}
            </div>
        </section>
    );
}

export function Panel({
    eyebrow,
    title,
    description,
    children,
}: {
    eyebrow: string;
    title: string;
    description: string;
    children: React.ReactNode;
}) {
    return (
        <section className="rounded-2xl border border-work-line bg-work-paper p-5 sm:p-6">
            <p className="text-[10px] font-semibold tracking-[0.2em] text-work-muted uppercase">{eyebrow}</p>
            <h2 className="mt-1 font-[Georgia,serif] text-2xl tracking-tight text-work-ink">{title}</h2>
            <p className="mb-6 mt-2 text-sm leading-6 text-work-muted">{description}</p>
            {children}
        </section>
    );
}

export function Field({
    label,
    name,
    type = 'text',
    placeholder,
    required,
}: {
    label: string;
    name: string;
    type?: string;
    placeholder: string;
    required?: boolean;
}) {
    return (
        <label className="block text-xs font-semibold text-work-forest">
            {label}
            <input
                name={name}
                type={type}
                required={required}
                placeholder={placeholder}
                className={`${fieldClass} mt-1.5`}
            />
        </label>
    );
}
