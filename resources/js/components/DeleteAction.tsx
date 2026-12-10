import { Form } from '@inertiajs/react';

export default function DeleteAction({
    action,
    label = 'Hapus data',
    confirm = 'Hapus atau nonaktifkan data ini?',
}: {
    action: string;
    label?: string;
    confirm?: string;
}) {
    return (
        <Form
            action={action}
            method="delete"
            disableWhileProcessing
            onSubmit={(event) => {
                if (!window.confirm(confirm)) event.preventDefault();
            }}
        >
            <button className="inline-flex min-h-10 items-center gap-2 rounded-lg border border-red-200 bg-red-50 px-3.5 text-sm font-semibold text-red-700 transition-colors hover:bg-red-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-700 disabled:opacity-50">
                <svg
                    aria-hidden="true"
                    viewBox="0 0 20 20"
                    className="size-4"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.8"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                >
                    <path d="M4 6h12M8 6V4h4v2m-6 0 .7 10h6.6L14 6M8.5 9v4m3-4v4" />
                </svg>
                {label}
            </button>
        </Form>
    );
}
