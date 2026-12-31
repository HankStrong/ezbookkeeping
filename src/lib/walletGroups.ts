import { ref, watch } from 'vue';

import type { CategorizedAccountWithDisplayBalance } from '@/models/account.ts';
import { useUserStore } from '@/stores/user.ts';
import services from '@/lib/services.ts';

export interface WalletGroup {
    name: string;
    accountIds: string[];
}

export function useWalletGroups() {
    const user = useUserStore();
    const walletGroups = ref<WalletGroup[]>([]);
    const walletGroupsLoaded = ref(false);
    let revision = 0;

    watch(() => user.currentUserBasicInfo?.username, async owner => {
        const request = ++revision;
        walletGroups.value = [];
        walletGroupsLoaded.value = false;
        if (!owner) {
            return;
        }
        try {
            const { data } = await services.getWalletGroups();
            if (request === revision && data.success && data.result) {
                walletGroups.value = data.result;
                walletGroupsLoaded.value = true;
            }
        } catch {
            // The category view continues to work while grouping is unavailable.
        }
    }, { immediate: true });

    return { walletGroups, walletGroupsLoaded };
}

export function groupAccountsForPicker(
    categories: CategorizedAccountWithDisplayBalance[],
    groups: WalletGroup[],
    ungroupedName: string
): CategorizedAccountWithDisplayBalance[] {
    if (!groups.length) {
        return categories;
    }

    const accounts = categories.flatMap(category => category.accounts);
    const byId = new Map(accounts.map(account => [account.id, account]));
    const assigned = new Set(groups.flatMap(group => group.accountIds));
    const grouped = groups.map((group, index) => ({
        category: 1000 + index,
        name: group.name,
        icon: categories[0]?.icon ?? '',
        displayBalance: '',
        accounts: group.accountIds.flatMap(id => {
            const account = byId.get(id);
            return account ? [account] : [];
        })
    })).filter(group => group.accounts.length);

    const ungrouped = accounts.filter(account => !assigned.has(account.id));
    if (ungrouped.length) {
        grouped.push({ category: 1000 + groups.length, name: ungroupedName, icon: '', displayBalance: '', accounts: ungrouped });
    }
    return grouped.length ? grouped : categories;
}
