<template>
    <section class="wallet-groups" :aria-label="tr('Wallet groups', '钱包分组')">
        <div class="wallet-heading">
            <h2>{{ tr('Wallet groups', '钱包分组') }}</h2>
            <button type="button" class="wallet-action" @click="editing ? close() : edit()">
                {{ editing ? tr('Cancel', '取消') : tr('Manage groups', '管理分组') }}
            </button>
            <button v-if="groups.length && !editing" type="button" class="wallet-action" @click="$emit('toggle')">
                {{ visible ? tr('By account type', '按账户类型') : tr('By wallet group', '按钱包分组') }}
            </button>
        </div>

        <form v-if="editing" class="wallet-edit" @submit.prevent="save">
            <label v-for="(group, index) in draft" :key="index">
                {{ tr('Group name', '分组名称') }}
                <input v-model.trim="group.name" required maxlength="40" :disabled="saving">
            </label>
            <button class="wallet-action" type="button" :disabled="draft.length >= 20 || saving" @click="draft.push({name: '', accountIds: []})">
                {{ tr('Add group', '新增分组') }}
            </button>
            <label v-for="account in accounts" :key="account.id">
                {{ account.name }}<small v-if="account.comment"> · {{ account.comment }}</small>
                <select :value="assignedIndex(account.id)" :disabled="saving" @change="assign(account.id, $event)">
                    <option :value="-1">{{ tr('Ungrouped', '未分组') }}</option>
                    <option v-for="(group, index) in draft" :key="index" :value="index">{{ group.name }}</option>
                </select>
            </label>
            <p v-if="error" role="alert">{{ error }}</p>
            <button class="wallet-action" type="submit" :disabled="saving">{{ tr('Save groups', '保存分组') }}</button>
        </form>

        <template v-else-if="visible && groups.length">
            <details v-for="(group, index) in sections" :key="index" :open="index === 0">
                <summary>{{ group.name }} <small>{{ group.accounts.length }}</small></summary>
                <p v-if="!group.accounts.length" class="wallet-empty">{{ tr('No accounts', '暂无账户') }}</p>
                <button v-for="account in group.accounts" :key="account.id" class="wallet-row" type="button" @click="$emit('account', account.id)">
                    <span>{{ groupAccountName(group.name, account.name) }}</span><span>{{ account.balance }}</span>
                </button>
            </details>
        </template>
    </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';

import services from '@/lib/services.ts';
import type { WalletGroup } from '@/lib/walletGroups.ts';
import { useUserStore } from '@/stores/user.ts';

interface GroupAccount { id: string; name: string; comment: string; balance: string | null | undefined }

const props = defineProps<{ groups: WalletGroup[]; accounts: GroupAccount[]; visible: boolean }>();
const emit = defineEmits<{ toggle: []; account: [id: string]; saved: [groups: WalletGroup[]] }>();
const user = useUserStore();
const editing = ref(false);
const saving = ref(false);
const error = ref('');
const draft = ref<WalletGroup[]>([]);

function tr(en: string, zh: string): string {
    return /^zh/i.test(user.currentUserLanguage) ? zh : en;
}

const sections = computed(() => {
    const byId = new Map(props.accounts.map(account => [account.id, account]));
    const groups = props.groups.map(group => ({
        name: group.name,
        accounts: group.accountIds.flatMap(id => {
            const account = byId.get(id);
            return account ? [account] : [];
        })
    }));
    const assigned = new Set(props.groups.flatMap(group => group.accountIds));
    const ungrouped = props.accounts.filter(account => !assigned.has(account.id));
    if (ungrouped.length) {
        groups.push({ name: tr('Ungrouped accounts', '未分组账户'), accounts: ungrouped });
    }
    return groups;
});

function groupAccountName(group: string, name: string): string {
    const prefix = group + ' · ';
    return name.startsWith(prefix) ? name.slice(prefix.length) : name;
}

function edit(): void {
    draft.value = props.groups.map(group => ({ name: group.name, accountIds: [...group.accountIds] }));
    editing.value = true;
}

function close(): void {
    if (!saving.value) {
        editing.value = false;
        error.value = '';
    }
}

function assignedIndex(id: string): number {
    return draft.value.findIndex(group => group.accountIds.includes(id));
}

function assign(id: string, event: Event): void {
    const index = Number((event.target as HTMLSelectElement).value);
    for (const group of draft.value) {
        group.accountIds = group.accountIds.filter(accountId => accountId !== id);
    }
    draft.value[index]?.accountIds.push(id);
}

async function save(): Promise<void> {
    saving.value = true;
    error.value = '';
    try {
        const { data } = await services.updateWalletGroups(draft.value);
        if (!data.success || !data.result) {
            throw new Error('Could not save groups');
        }
        emit('saved', data.result);
        editing.value = false;
    } catch {
        error.value = tr('Could not save. Check that group names are unique and the accounts still exist.', '保存失败。请检查分组名称是否重复，账户是否仍然存在。');
    } finally {
        saving.value = false;
    }
}
</script>

<style scoped>
.wallet-groups { padding: 12px 16px; max-width: 900px; }
.wallet-heading { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; margin-bottom: 8px; }
.wallet-heading h2 { font-size: 1rem; margin: 0; }
.wallet-action { color: var(--f7-theme-color, currentColor); text-decoration: underline; cursor: pointer; }
.wallet-groups details { border-bottom: 1px solid currentColor; }
.wallet-groups summary { padding: 10px 0; cursor: pointer; }
.wallet-groups summary small { margin-inline-start: 6px; opacity: .7; }
.wallet-row { color: inherit; padding: 9px 12px; cursor: pointer; display: flex; justify-content: space-between; gap: 8px; text-align: start; width: 100%; }
.wallet-empty { margin: 0; padding: 8px 12px; opacity: .7; }
.wallet-edit { display: grid; gap: 10px; max-width: 34rem; }
.wallet-edit label { display: grid; gap: 4px; }
.wallet-edit input, .wallet-edit select { border: 1px solid currentColor; border-radius: 4px; color: inherit; min-height: 38px; padding: 6px; width: 100%; }

.wallet-groups { margin: 16px; padding: 20px; border-radius: 12px; background: var(--f7-card-bg-color, rgb(var(--v-theme-surface))); box-shadow: 0 2px 8px rgb(0 0 0 / 5%); }
.wallet-heading h2 { margin-inline-end: auto; font-weight: 600; }
.wallet-action { border: 0; border-radius: 6px; padding: 8px 12px; background: transparent; color: var(--f7-theme-color, rgb(var(--v-theme-primary))); text-decoration: none; font: inherit; font-size: .875rem; }
.wallet-action:hover, .wallet-row:hover { background: rgb(128 128 128 / 8%); }
.wallet-groups details { margin-top: 12px; border: 1px solid rgb(128 128 128 / 18%); border-radius: 8px; overflow: hidden; }
.wallet-groups summary { padding: 14px 16px; background: rgb(128 128 128 / 5%); }
.wallet-row { border: 0; border-top: 1px solid rgb(128 128 128 / 12%); background: transparent; padding: 14px 16px; font: inherit; }
.wallet-edit { margin-top: 20px; gap: 16px; }
.wallet-edit input, .wallet-edit select { box-sizing: border-box; border: 1px solid rgb(128 128 128 / 35%); background: transparent; border-radius: 8px; min-height: 44px; padding: 10px 12px; font: inherit; }
@media (max-width: 600px) { .wallet-groups { margin: 12px; padding: 16px; } .wallet-heading h2 { flex-basis: 100%; } }
</style>
