import { Head, Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    const message =
        {
            403: 'Anda tidak memiliki akses ke halaman ini.',
            404: 'Halaman yang Anda cari tidak ditemukan.',
            419: 'Sesi Anda telah berakhir. Buka halaman utama untuk melanjutkan.',
        }[error.status] ?? 'Halaman tidak dapat dibuka saat ini. Coba lagi nanti.';

    return (
        <main className="grid min-h-screen place-items-center bg-work-canvas p-5 text-work-ink">
            <Head title={`Halaman tidak tersedia (${error.status})`} />
            <div className="w-full max-w-md space-y-4 rounded-2xl border border-work-line bg-work-paper p-6 sm:p-8">
                <p className="text-sm font-semibold text-work-muted">Kode kesalahan {error.status}</p>
                <h1 className="font-[Georgia,serif] text-3xl">Halaman tidak tersedia</h1>
                <p className="text-work-muted">{message}</p>
                <Link
                    href="/dashboard"
                    className="inline-flex min-h-11 items-center rounded-lg bg-work-accent px-4 font-semibold hover:bg-work-accent-hover"
                >
                    Ke halaman utama
                </Link>
            </div>
        </main>
    );
}
