import { Form } from '@inertiajs/react';

const input =
    'min-h-11 w-full rounded-lg border border-work-line bg-white px-3 text-work-ink focus-visible:outline-2 focus-visible:outline-work-forest';

export default function CreateRoleForm() {
    return (
        <section className="rounded-2xl border border-work-line bg-work-paper p-5">
            <h2 className="font-[Georgia,serif] text-2xl">Buat peran kustom</h2>
            <Form action="/roles" method="post" resetOnSuccess className="mt-3">
                {({ processing }) => (
                    <div className="grid gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
                        <label className="grid gap-1 text-sm font-medium">
                            Nama peran
                            <input name="name" required className={input} />
                        </label>
                        <label className="grid gap-1 text-sm font-medium">
                            Kode peran
                            <input name="slug" required className={input} aria-describedby="role-code-help" />
                        </label>
                        <button
                            disabled={processing}
                            className="min-h-11 rounded-lg bg-work-accent px-4 font-semibold text-work-night hover:bg-work-accent-hover focus-visible:outline-2 focus-visible:outline-work-forest disabled:opacity-60"
                        >
                            {processing ? 'Membuat…' : 'Buat peran'}
                        </button>
                        <p id="role-code-help" className="text-sm text-work-muted sm:col-span-3">
                            Contoh kode peran: supervisor_outlet.
                        </p>
                    </div>
                )}
            </Form>
        </section>
    );
}
