import { transactionFieldClass } from '../../lib/transactionStyles';
import TransactionFeedback from './TransactionFeedback';
import type { Register } from '../../types/transactions';
import { Form } from '@inertiajs/react';
import { useState } from 'react';

export default function CashEntry({
    division,
    registers,
    movement,
}: {
    division: number;
    registers: Register[];
    movement: boolean;
}) {
    const [registerId, setRegisterId] = useState('');
    const register = registers.find((entry) => String(entry.id) === registerId);
    const action = register?.shiftId ? 'close' : 'open';
    return (
        <section className="space-y-3 rounded-xl border border-work-line bg-work-paper p-5">
            <h2 className="font-semibold">{movement ? 'Catat arus kas' : 'Buka atau tutup shift'}</h2>
            <TransactionFeedback operation="cash" />
            {registers.length === 0 ? (
                <p className="text-sm text-work-muted">
                    {movement
                        ? 'Buka shift sebelum mencatat arus kas.'
                        : 'Tidak ada mesin kas aktif di outlet yang dapat Anda akses.'}
                </p>
            ) : (
                <Form action="/transactions/cash-movements" method="post" className="grid gap-3 sm:grid-cols-2">
                    {({ processing }) => (
                        <>
                            <input type="hidden" name="business_id" value={division} />
                            <input type="hidden" name="shift_id" value={register?.shiftId ?? 0} />
                            <label className="grid gap-1 text-sm">
                                Mesin kas
                                <select
                                    required
                                    name="register_id"
                                    value={registerId}
                                    onChange={(event) => setRegisterId(event.target.value)}
                                    className={transactionFieldClass}
                                >
                                    <option value="">Pilih mesin kas</option>
                                    {registers.map((entry) => (
                                        <option key={entry.id} value={entry.id}>
                                            {entry.name} · {entry.shiftId ? 'Shift terbuka' : 'Shift belum dibuka'}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            {movement ? (
                                <label className="grid gap-1 text-sm">
                                    Jenis arus kas
                                    <select name="action" className={transactionFieldClass}>
                                        <option value="CASH_IN">Kas masuk</option>
                                        <option value="CASH_OUT">Kas keluar</option>
                                    </select>
                                </label>
                            ) : (
                                <input type="hidden" name="action" value={action} />
                            )}
                            <label className="grid gap-1 text-sm">
                                {movement
                                    ? 'Nominal (Rp)'
                                    : register?.shiftId
                                      ? 'Uang fisik saat tutup (Rp)'
                                      : 'Modal awal (Rp)'}
                                <input
                                    required
                                    name="amount"
                                    type="number"
                                    min={movement ? '0.01' : '0'}
                                    step="0.01"
                                    className={transactionFieldClass}
                                />
                            </label>
                            {movement && (
                                <label className="grid gap-1 text-sm">
                                    Alasan
                                    <input required name="reason" maxLength={255} className={transactionFieldClass} />
                                </label>
                            )}
                            <div className="sm:col-span-2">
                                <button
                                    disabled={processing || !register}
                                    className="rounded-lg bg-work-accent px-4 py-2 text-sm font-semibold text-work-night disabled:opacity-50"
                                >
                                    {movement ? 'Simpan arus kas' : register?.shiftId ? 'Tutup shift' : 'Buka shift'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}
