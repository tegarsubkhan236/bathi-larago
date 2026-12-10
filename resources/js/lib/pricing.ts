import type { CheckoutProduct } from '../types/transactions';

// Highest tier whose minimum quantity is reached; otherwise the base price.
export function unitPrice(product: Pick<CheckoutProduct, 'amount' | 'tiers'>, quantity: number): number {
    const tier = (product.tiers ?? [])
        .filter((entry) => Number(entry.minQuantity) <= quantity)
        .sort((a, b) => Number(b.minQuantity) - Number(a.minQuantity))[0];
    return Number(tier?.amount ?? product.amount);
}
