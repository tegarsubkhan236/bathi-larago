import type { DetailSection, RecordRow } from '../../types/master';
import {
    isTechnicalField,
    masterFieldDisplay,
    masterFieldLabel as label,
    masterFieldValue,
} from '../../lib/masterFields';

const rupiah = (value: unknown) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(
        Number(value),
    );
const dateTime = (value: string) => {
    const date = new Date(value);
    return Number.isNaN(date.getTime())
        ? value
        : date.toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
};
const display = (field: string, value: unknown) => {
    if (['amount', 'price_delta'].includes(field) && Number.isFinite(Number(value))) return rupiah(value);
    if (['valid_from', 'valid_until'].includes(field) && typeof value === 'string') return dateTime(value);
    return masterFieldDisplay(field, value);
};
const leading = ['name', 'code'];
const trailing = ['active', 'is_active'];

function columnsOf(rows: RecordRow[]) {
    const names = new Set<string>();
    rows.forEach((row) =>
        Object.entries(row).forEach(([field, value]) => {
            if (!isTechnicalField(field) && value != null && value !== '') names.add(field);
        }),
    );
    const middle = [...names].filter((name) => ![...leading, ...trailing].includes(name));
    return [...leading, ...middle, ...trailing].filter((name) => names.has(name));
}

const childSections = (row: RecordRow) =>
    Array.isArray(row._children) ? (row._children as DetailSection[]).filter((child) => child.rows.length > 0) : [];

export default function RecordDetailsSection({ section, depth = 0 }: { section: DetailSection; depth?: number }) {
    const columns = columnsOf(section.rows);
    const nested = section.rows.flatMap((row) =>
        childSections(row).map((child) => ({
            child,
            owner: masterFieldValue(row.name ?? row.code, ''),
            key: `${String(row.id)}:${child.table}`,
        })),
    );
    return (
        <section className="space-y-3">
            <h3 className={depth === 0 ? 'text-lg font-semibold' : 'text-sm font-semibold text-work-muted'}>
                {section.label} <span className="font-normal text-work-muted">({section.rows.length})</span>
            </h3>
            {section.rows.length === 0 ? (
                <p className="text-sm text-work-muted">Belum ada data.</p>
            ) : (
                <div className="overflow-x-auto rounded-xl border border-work-line bg-work-paper">
                    <table className="w-full min-w-max border-collapse text-left text-sm">
                        <thead className="bg-work-mist">
                            <tr>
                                {columns.map((column) => (
                                    <th key={column} scope="col" className="border-b border-work-line px-4 py-2.5">
                                        {label(column)}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {section.rows.map((row, index) => (
                                <tr
                                    key={String(row.id ?? index)}
                                    className="border-b border-work-line-light last:border-0"
                                >
                                    {columns.map((column) => (
                                        <td key={column} className="max-w-64 break-words px-4 py-2.5">
                                            {display(column, row[column])}
                                        </td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            {depth < 3 &&
                nested.map(({ child, owner, key }) => (
                    <div key={key} className="space-y-2">
                        {owner && <p className="text-xs text-work-muted">{owner}</p>}
                        <RecordDetailsSection section={child} depth={depth + 1} />
                    </div>
                ))}
        </section>
    );
}
