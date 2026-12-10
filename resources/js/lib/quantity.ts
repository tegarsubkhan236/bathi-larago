export function nextQuantity(quantity: string, delta: number, min = 0, max = Infinity) {
    return String(Math.max(min, Math.min(max, Math.round((Number(quantity) + delta) * 1_000_000) / 1_000_000)));
}
export function formatStockQuantity(value: string) {
    const parts = /^(-?\d+)(?:\.(\d+))?\s+(.+)$/.exec(value);
    if (!parts) return value;

    const [, whole, decimals, unit] = parts;
    const integer = whole.replace(/\B(?=(\d{3})+(?!\d))/g, '.');
    const fraction = decimals?.replace(/0+$/, '');
    return `${integer}${fraction ? `,${fraction}` : ''} ${unit}`;
}
