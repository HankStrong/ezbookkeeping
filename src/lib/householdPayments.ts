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
