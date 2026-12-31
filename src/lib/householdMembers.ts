import { computed } from 'vue';

import { useWalletGroups } from '@/lib/walletGroups.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

export function useHouseholdMembers() {
    const tags = useTransactionTagsStore();
    const householdGroup = computed(() => tags.allTransactionTagGroups.find(group =>
        group.name === '家庭成员' || group.name === 'Household members'
    ));
    const { walletGroups } = useWalletGroups();
    const members = computed(() => walletGroups.value.map(group => ({
        id: group.name, name: group.name, hidden: false
    })));
    const memberIds = computed(() => new Set(
        (tags.allTransactionTagsByGroupMap[householdGroup.value?.id ?? ''] ?? []).map(tag => tag.id)
    ));

    async function loadMembers(): Promise<void> {
        await Promise.all([tags.loadAllTagGroups({ force: false }), tags.loadAllTags({ force: false })]);
    }

    return { members, memberIds, loadMembers };
}
