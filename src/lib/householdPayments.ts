import type { WalletGroup } from '@/lib/walletGroups.ts';

export function paymentTypeName(name: string, owner: string): string {
    const prefix = owner + ' · ';
    const label = name.startsWith(prefix) ? name.slice(prefix.length)
        : name.replace(/^[^·]+ · (微信零钱|支付宝余额|银行卡|现金)$/, '$1');
    if (label === '微信零钱') return '微信';
    if (label === '支付宝余额') return '支付宝';
    return label;
}

export function paymentOwner(accountId: string, groups: WalletGroup[]): string {
    return groups.find(group => group.accountIds.includes(accountId))?.name ?? '';
}

/** Shared person/payment-type groups for manual entry and receipt review. */
export function buildPaymentAccountGroups<T extends { id: string; name: string }>(
    accounts: T[], groups: WalletGroup[], ungroupedName?: string
) {
    const byId = new Map(accounts.map(account => [account.id, account]));
    const items = groups.map(group => ({
        category: group.name, name: group.name, icon: '', displayBalance: '',
        accounts: group.accountIds.flatMap(id => {
            const account = byId.get(id);
            return account ? [{ ...account, name: paymentTypeName(account.name, group.name) }] : [];
        })
    })).filter(group => group.accounts.length);
    if (ungroupedName) {
        const assigned = new Set(groups.flatMap(group => group.accountIds));
        const ungrouped = accounts.filter(account => !assigned.has(account.id));
        if (ungrouped.length) items.push({ category: ungroupedName, name: ungroupedName, icon: '', displayBalance: '', accounts: ungrouped });
    }
    return items;
}
