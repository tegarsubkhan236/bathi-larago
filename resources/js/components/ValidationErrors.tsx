import { usePage } from '@inertiajs/react';

export default function ValidationErrors({ dashboard = false }: { dashboard?: boolean }) {
    const errors = usePage().props.errors;
    if (!errors || !Object.keys(errors).length) return null;

    const styles = dashboard ? 'rounded-xl px-4 py-3 text-sm' : 'rounded-lg p-3';
    return (
        <div role="alert" className={`border border-work-error-line bg-work-error-bg text-work-error ${styles}`}>
            <ul className="list-disc space-y-1 pl-5">
                {Object.entries(errors).map(([field, message]) => (
                    <li key={field}>{message}</li>
                ))}
            </ul>
        </div>
    );
}
