<template>
    <div class="receipt-account-picker">
        <button v-if="mobile" type="button" :disabled="disabled || !accounts.length" class="receipt-account-button" @click="showSheet = true">{{ selectedLabel }} <span aria-hidden="true">›</span></button>
        <Teleport v-if="mobile" to="body">
            <account-selection-sheet :items="availableGroups" :model-value="modelValue" v-model:show="showSheet"
                @update:model-value="selectAccount" />
        </Teleport>
        <template v-else>
        <select :value="selectedGroup?.name ?? ''" :disabled="disabled" aria-label="账户姓名" @change="selectOwner">
            <option value="" disabled>请选择姓名</option>
            <option v-for="group in availableGroups" :key="group.name" :value="group.name">{{ group.name }}</option>
        </select>
        <select :value="modelValue" :disabled="disabled || !selectedGroup" aria-label="账户类型" @change="emit('update:modelValue', ($event.target as HTMLSelectElement).value)">
            <option value="" disabled>请选择类型</option>
            <option v-for="account in selectedGroup?.accounts ?? []" :key="account.id" :value="account.id">{{ paymentTypeName(account.name, selectedGroup?.name ?? '') }} ({{ account.currency }})</option>
        </select>
        </template>
    </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import AccountSelectionSheet from '@/components/mobile/AccountSelectionSheet.vue';
import type { WalletGroup } from '@/lib/walletGroups.ts';
import { buildPaymentAccountGroups, paymentTypeName } from '@/lib/householdPayments.ts';
const props = defineProps<{
    modelValue: string;
    accounts: { id: string; name: string; currency: string }[];
    groups: WalletGroup[];
    disabled?: boolean;
    mobile?: boolean;
}>();
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>();
const availableGroups = computed(() => buildPaymentAccountGroups(props.accounts, props.groups, '未分组账户'));
const selectedGroup = computed(() => availableGroups.value.find(group => group.accounts.some(account => account.id === props.modelValue)));
const showSheet = ref(false);
const selectedLabel = computed(() => {
    const account = props.accounts.find(account => account.id === props.modelValue);
    if (!account) return '请选择账户';
    const group = selectedGroup.value;
    return group && group.name !== '未分组账户'
        ? group.name + ' · ' + paymentTypeName(account.name, group.name)
        : account.name;
});
function selectAccount(value: unknown): void {
    if (!props.disabled && typeof value === 'string') emit('update:modelValue', value);
}

function selectOwner(event: Event): void {
    const group = availableGroups.value.find(group => group.name === (event.target as HTMLSelectElement).value);
    if (!group) return;
    const current = props.accounts.find(account => account.id === props.modelValue);
    const type = current ? paymentTypeName(current.name, selectedGroup.value?.name ?? '') : '';
    const matching = group.accounts.find(account => paymentTypeName(account.name, group.name) === type);
    emit('update:modelValue', (matching ?? group.accounts[0])!.id);
}
</script>
<style scoped>
.receipt-account-picker{display:flex;gap:6px}select{font:inherit;border:1px solid #bbb;border-radius:6px;padding:8px;background:#fff;color:#202124;min-height:38px;min-width:110px;box-sizing:border-box}
.receipt-account-button{display:flex;align-items:center;justify-content:space-between;gap:12px;font:inherit;border:1px solid #bbb;border-radius:6px;padding:8px 12px;background:#fff;color:#202124;min-height:38px;min-width:150px;width:100%;text-align:left}.receipt-account-button:disabled{opacity:.5}
</style>
