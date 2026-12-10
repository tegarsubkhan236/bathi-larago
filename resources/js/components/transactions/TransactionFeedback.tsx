import { usePage } from '@inertiajs/react';

export default function TransactionFeedback({
    operation,
}: {
    operation: 'cash' | 'checkout' | 'purchase' | 'return' | 'transfer' | 'stock';
}) {
    const { flash } = usePage();
    const error = flash?.[operation + 'Error'];
    const success = flash?.[operation + 'Success'];

    return (
        <>
            {typeof error === 'string' && error && (
                <p role="alert" className="text-sm text-work-error">
                    {error}
                </p>
            )}
            {typeof success === 'string' && success && (
                <p role="status" className="text-sm text-work-forest">
                    {success}
                </p>
            )}
        </>
    );
}
