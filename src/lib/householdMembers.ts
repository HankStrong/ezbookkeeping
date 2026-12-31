import { computed } from 'vue';

import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

export function useHouseholdMembers() {
    const tags = useTransactionTagsStore();
    const householdGroup = computed(() => tags.allTransactionTagGroups.find(group =>
        group.name === '家庭成员' || group.name === 'Household members'
    ));
    const members = computed(() => {
        const id = householdGroup.value?.id;
        return id ? [...(tags.allTransactionTagsByGroupMap[id] ?? [])].sort((a, b) => a.displayOrder - b.displayOrder) : [];
    });
    const memberIds = computed(() => new Set(members.value.map(member => member.id)));

    async function loadMembers(): Promise<void> {
        await Promise.all([tags.loadAllTagGroups({ force: false }), tags.loadAllTags({ force: false })]);
    }

    return { members, memberIds, loadMembers };
}
