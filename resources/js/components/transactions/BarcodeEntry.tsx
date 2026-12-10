import { useEffect, useId, useRef, useState } from 'react';
import { transactionFieldClass } from '../../lib/transactionStyles';
import type { CardItem } from './ProductCards';

export default function BarcodeEntry({
    items,
    autoFocus,
    disabled,
    itemDisabled,
    onAdd,
}: {
    items: CardItem[];
    autoFocus?: boolean;
    disabled: boolean;
    itemDisabled?: (id: number) => boolean;
    onAdd: (id: number) => void;
}) {
    const id = useId();
    const input = useRef<HTMLInputElement>(null);
    const [feedback, setFeedback] = useState<{ text: string; error: boolean }>();

    useEffect(() => {
        if (autoFocus && !disabled) input.current?.focus();
    }, [autoFocus, disabled]);

    function scan() {
        const field = input.current;
        const code = field?.value.trim();
        if (!field || !code || disabled) return;

        const matches = items.filter(
            (item) => item.barcode === code || item.code?.toLowerCase() === code.toLowerCase(),
        );
        const [match] = matches;
        if (!match) {
            setFeedback({
                text: 'Barcode atau kode barang tidak ditemukan dalam pilihan transaksi ini.',
                error: true,
            });
        } else if (matches.length > 1) {
            setFeedback({
                text: 'Kode ini cocok dengan beberapa baris. Pilih barang dari dokumen yang sesuai.',
                error: true,
            });
        } else if (itemDisabled?.(match.id)) {
            setFeedback({
                text: 'Barang sudah mencapai batas jumlah atau keranjang penuh.',
                error: true,
            });
        } else {
            onAdd(match.id);
            setFeedback({ text: `${match.name} ditambahkan.`, error: false });
        }
        field.value = '';
        field.focus();
    }

    return (
        <div className="grid min-w-0 content-start gap-1">
            <label htmlFor={id} className="text-sm font-medium">
                Pindai barcode
            </label>
            <div className="flex gap-2">
                <input
                    ref={input}
                    id={id}
                    type="text"
                    autoComplete="off"
                    autoCapitalize="none"
                    spellCheck={false}
                    maxLength={100}
                    disabled={disabled}
                    placeholder="Barcode atau kode barang"
                    className={`${transactionFieldClass} w-full disabled:opacity-60`}
                    onKeyDown={(event) => {
                        if (event.key !== 'Enter' || event.nativeEvent.isComposing) return;
                        event.preventDefault();
                        scan();
                    }}
                />
                <button
                    type="button"
                    onClick={scan}
                    disabled={disabled}
                    className="shrink-0 rounded-lg bg-work-accent px-3 text-sm font-semibold text-work-night disabled:opacity-50"
                >
                    Tambah
                </button>
            </div>
            <p
                role="status"
                className={`text-sm ${feedback ? '' : 'sr-only'} ${feedback?.error ? 'text-work-error' : 'text-work-forest'}`}
            >
                {feedback?.text}
            </p>
        </div>
    );
}
