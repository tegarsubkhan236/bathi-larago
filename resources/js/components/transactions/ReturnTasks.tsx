import { transactionFieldClass } from '../../lib/transactionStyles';
import type { Register, ReturnTask } from '../../types/transactions';
import { Form } from '@inertiajs/react';

type Props = {
    division: number;
    module: string;
    tasks: ReturnTask[];
    registers: Register[];
};
const button = 'rounded-lg border border-work-line bg-work-mist px-3 py-2 text-sm font-semibold disabled:opacity-50';

export default function ReturnTasks({ division, module, tasks, registers }: Props) {
    const supplier = module === 'supplier-returns';
    const open = registers.filter((register) => register.shiftId != null);
    return (
        <section className="space-y-3 rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="font-semibold">Tindakan retur</h2>
            {tasks.map((task) => (
                <Form
                    key={task.id}
                    action="/transactions/return-actions"
                    method="post"
                    className="space-y-3 rounded-lg border border-work-line p-4"
                >
                    {({ processing }) => (
                        <>
                            <input type="hidden" name="business_id" value={division} />
                            <input type="hidden" name="module" value={module} />
                            <input type="hidden" name="return_id" value={task.id} />
                            <p className="font-semibold">{task.name}</p>
                            <div className="flex flex-wrap items-end gap-2">
                                {task.status === 'REQUESTED' ? (
                                    <>
                                        <button className={button} name="action" value="approve" disabled={processing}>
                                            Setujui
                                        </button>
                                        <button className={button} name="action" value="reject" disabled={processing}>
                                            Tolak
                                        </button>
                                    </>
                                ) : task.status === 'APPROVED' && supplier ? (
                                    <>
                                        <label className="grid gap-1 text-sm">
                                            Bukti pengiriman atau pemusnahan
                                            <input
                                                className={transactionFieldClass}
                                                required
                                                name="evidence"
                                                maxLength={255}
                                            />
                                        </label>
                                        <button className={button} name="action" value="ship" disabled={processing}>
                                            Catat pengiriman
                                        </button>
                                        {task.reasonCode === 'EXPIRED' && (
                                            <button
                                                className={button}
                                                name="action"
                                                value="destroy"
                                                disabled={processing}
                                            >
                                                Catat pemusnahan
                                            </button>
                                        )}
                                    </>
                                ) : task.status === 'APPROVED' ? (
                                    <>
                                        <label className="grid gap-1 text-sm">
                                            Shift kasir
                                            <select
                                                className={transactionFieldClass}
                                                name="shift_id"
                                                defaultValue=""
                                                required
                                            >
                                                <option value="">Pilih shift kasir</option>
                                                {open.map((register) => (
                                                    <option key={register.id} value={register.shiftId ?? ''}>
                                                        {register.name}
                                                    </option>
                                                ))}
                                            </select>
                                        </label>
                                        <label className="grid gap-1 text-sm">
                                            Metode pengembalian
                                            <select className={transactionFieldClass} name="method">
                                                <option value="CASH">Tunai</option>
                                                <option value="QRIS">QRIS</option>
                                            </select>
                                        </label>
                                        <label className="grid gap-1 text-sm">
                                            Bukti pengembalian (wajib untuk QRIS)
                                            <input className={transactionFieldClass} name="evidence" maxLength={255} />
                                        </label>
                                        <button
                                            className={button}
                                            name="action"
                                            value="complete"
                                            disabled={processing || !open.length}
                                        >
                                            Catat uang dikembalikan
                                        </button>
                                        <label className="flex items-center gap-2 text-sm">
                                            <input type="checkbox" name="restock" value="1" />
                                            Kembalikan barang retail yang layak jual ke stok asal
                                        </label>
                                    </>
                                ) : (
                                    <>
                                        <label className="grid gap-1 text-sm">
                                            Penyelesaian dari pemasok
                                            <select className={transactionFieldClass} name="settlement">
                                                <option value="CASH">Pengembalian dana</option>
                                                <option value="CREDIT">Nota kredit</option>
                                                <option value="REPLACEMENT">Barang pengganti</option>
                                            </select>
                                        </label>
                                        <button className={button} name="action" value="settle" disabled={processing}>
                                            Catat penyelesaian
                                        </button>
                                    </>
                                )}
                            </div>
                        </>
                    )}
                </Form>
            ))}
        </section>
    );
}
