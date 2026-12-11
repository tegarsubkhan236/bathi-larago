import { usePage } from '@inertiajs/react';

export default function FlashMessage() {
    const { flash } = usePage();
    const message = flash?.success;
    if (typeof message !== 'string' || message === '') return null;
    return (
        <p
            role="status"
            className="rounded-xl border border-work-forest/30 bg-work-positive-bg px-4 py-3 text-sm font-medium text-work-positive"
        >
            {message}
        </p>
    );
}
