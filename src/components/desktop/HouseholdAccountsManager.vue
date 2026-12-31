<template>
    <v-card class="w-100 mb-4" variant="flat">
        <v-card-title class="d-flex align-center flex-wrap ga-3 pa-5">
            <span>人员与付款账户</span><v-spacer />
            <v-btn color="primary" :disabled="busy" @click="openPerson()">新增人员</v-btn>
            <v-btn variant="text" @click="$emit('toggle')">{{ visible ? '按账户类型查看' : '按人员查看' }}</v-btn>
        </v-card-title>
        <v-card-text v-if="visible">
            <v-alert v-if="error" type="error" variant="tonal" closable class="mb-4" @click:close="error = ''">{{ error }}</v-alert>
            <p class="text-medium-emphasis mb-5">每个人拥有独立的付款账户。这里的姓名和顺序同步用于手机付款选择及家庭开支统计。</p>
            <v-alert v-if="!groups.length" variant="tonal" type="info">先新增人员，再添加或分配付款账户。</v-alert>
            <v-card v-for="(person, index) in groups" :key="person.name" variant="outlined" class="mb-4">
                <v-card-title class="d-flex align-center flex-wrap ga-2">
                    <span>{{ person.name }}</span><v-chip size="small">{{ person.accountIds.length }} 个账户</v-chip><v-spacer />
                    <v-btn size="small" variant="text" :disabled="busy || index === 0" @click="movePerson(index, -1)">上移</v-btn>
                    <v-btn size="small" variant="text" :disabled="busy || index === groups.length - 1" @click="movePerson(index, 1)">下移</v-btn>
                    <v-btn size="small" variant="text" :disabled="busy" @click="openPerson(index)">改名</v-btn>
                    <v-btn size="small" variant="text" color="error" :disabled="busy || !!person.accountIds.length" @click="deletePerson(index)">删除人员</v-btn>
                    <v-btn size="small" variant="tonal" color="primary" :disabled="busy" @click="openAccount(index)">新增账户</v-btn>
                </v-card-title>
                <v-table>
                    <thead><tr><th>付款方式</th><th>状态</th><th>管理</th></tr></thead>
                    <tbody>
                        <tr v-for="(account, position) in personAccounts(person)" :key="account.id">
                            <td>{{ paymentTypeName(account.name, person.name) }}</td>
                            <td><v-chip size="small" :color="account.hidden ? 'default' : 'success'">{{ account.hidden ? '已停用' : '使用中' }}</v-chip></td>
                            <td class="py-2">
                                <v-btn size="small" variant="text" :disabled="busy || !position" @click="moveAccount(index, position, -1)">上移</v-btn>
                                <v-btn size="small" variant="text" :disabled="busy || position === person.accountIds.length - 1" @click="moveAccount(index, position, 1)">下移</v-btn>
                                <v-btn size="small" variant="text" :disabled="busy" @click="$emit('edit', account)">编辑</v-btn>
                                <v-btn size="small" variant="text" @click="$emit('transactions', account.id)">账目</v-btn>
                                <v-btn size="small" variant="text" :disabled="busy" @click="toggleAccount(account)">{{ account.hidden ? '启用' : '停用' }}</v-btn>
                                <v-btn size="small" variant="text" color="error" :disabled="busy" @click="pendingDelete = account">删除</v-btn>
                            </td>
                        </tr>
                        <tr v-if="!person.accountIds.length"><td colspan="3" class="text-medium-emphasis">暂无付款账户。新增账户后即可在手机中选择；删除人员前须先处理其名下账户。</td></tr>
                    </tbody>
                </v-table>
            </v-card>
            <v-expansion-panels v-if="unassigned.length" variant="accordion">
                <v-expansion-panel title="未分配账户">
                    <v-expansion-panel-text>
                        <p class="text-medium-emphasis mb-3">旧账户保留在这里，不会自动归到任何人。分配已有账户会同步改变其历史账目的人员统计。</p>
                        <div v-for="account in unassigned" :key="account.id" class="d-flex align-center ga-3 mb-3">
                            <span>{{ account.name }}</span>
                            <v-btn size="small" variant="text" @click="$emit('edit', account)">编辑</v-btn>
                            <v-select label="分配给人员" :items="groups.map(group => group.name)" hide-details density="compact" style="max-width: 240px"
                                      :disabled="busy" @update:model-value="assign(account.id, $event)" />
                        </div>
                    </v-expansion-panel-text>
                </v-expansion-panel>
            </v-expansion-panels>
        </v-card-text>
    </v-card>
    <v-dialog :model-value="!!pendingDelete" max-width="460" :persistent="busy" @update:model-value="!$event && (pendingDelete = null)">
        <v-card title="删除账户">
            <v-card-text>确认删除“{{ pendingDelete?.name }}”？有历史交易的账户无法删除，请改用停用，以保留账目与统计。<v-alert v-if="error" type="error" variant="tonal" class="mt-3">{{ error }}</v-alert></v-card-text>
            <v-card-actions><v-spacer /><v-btn :disabled="busy" @click="pendingDelete = null">取消</v-btn><v-btn color="error" :loading="busy" @click="deleteAccount">删除</v-btn></v-card-actions>
        </v-card>
    </v-dialog>
    <v-dialog v-model="personDialog"  max-width="460" :persistent="busy">
        <v-card title="人员">
            <v-card-text>
                <v-text-field v-model.trim="personName" label="姓名" maxlength="40" autofocus :disabled="busy" />
                <p v-if="personIndex < 0" class="text-medium-emphasis">保存后，在该人员下新增支付宝、微信、银行卡和现金账户。</p>
                <v-alert v-if="error" type="error" variant="tonal">{{ error }}</v-alert>
            </v-card-text>
            <v-card-actions><v-spacer /><v-btn :disabled="busy" @click="personDialog = false">取消</v-btn><v-btn color="primary" :loading="busy" @click="savePerson">保存</v-btn></v-card-actions>
        </v-card>
    </v-dialog>
    <v-dialog v-model="accountDialog" max-width="480" :persistent="busy">
        <v-card title="新增付款账户">
            <v-card-text>
                <v-select v-model="method" label="付款方式" :items="['支付宝', '微信', '银行卡', '现金']" :disabled="busy" />
                <v-text-field v-model.trim="accountLabel" label="显示名称（可选）" placeholder="同类账户有多个时填写，例如工资卡" :disabled="busy" />
                <p class="text-medium-emphasis">新账户初始余额为零，使用默认币种；创建后可通过编辑调整。</p>
                <v-alert v-if="error" type="error" variant="tonal" class="mt-3">{{ error }}</v-alert>
            </v-card-text>
            <v-card-actions><v-spacer /><v-btn :disabled="busy" @click="accountDialog = false">取消</v-btn><v-btn color="primary" :loading="busy" @click="saveAccount">创建</v-btn></v-card-actions>
        </v-card>
    </v-dialog>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import type { Account } from '@/models/account.ts';
import type { WalletGroup } from '@/lib/walletGroups.ts';
import { paymentTypeName } from '@/lib/householdPayments.ts';
import services from '@/lib/services.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useUserStore } from '@/stores/user.ts';

const props = defineProps<{ groups: WalletGroup[]; accounts: Account[]; visible: boolean }>();
const emit = defineEmits<{ saved: [groups: WalletGroup[]]; toggle: []; edit: [account: Account]; transactions: [id: string] }>();
const store = useAccountsStore();
const user = useUserStore();
const busy = ref(false);
const pendingDelete = ref<Account | null>(null);
const error = ref('');
const personDialog = ref(false);
const personIndex = ref(-1);
const personName = ref('');
const accountDialog = ref(false);
const accountOwner = ref(-1);
const method = ref('支付宝');
const accountLabel = ref('');
const unassigned = computed(() => {
    const assigned = new Set(props.groups.flatMap(group => group.accountIds));
    return props.accounts.filter(account => !assigned.has(account.id));
});
function copy(): WalletGroup[] { return props.groups.map(group => ({ ...group, accountIds: [...group.accountIds] })); }
function personAccounts(person: WalletGroup): Account[] {
    const byId = new Map(props.accounts.map(account => [account.id, account]));
    return person.accountIds.flatMap(id => byId.has(id) ? [byId.get(id)!] : []);
}
async function persist(groups: WalletGroup[]): Promise<void> {
    const available = new Set(store.allPlainAccounts.map(account => account.id));
    const cleaned = groups.map(group => ({ ...group, accountIds: group.accountIds.filter(id => available.has(id)) }));
    const { data } = await services.updateWalletGroups(cleaned);
    if (!data.success || !data.result) throw new Error('保存失败，请重试');
    emit('saved', data.result);
}
async function run(action: () => Promise<void>): Promise<void> {
    if (busy.value) return;
    busy.value = true; error.value = '';
    try { await action(); } catch (e) { error.value = e instanceof Error ? e.message : (e as { message?: string })?.message || '操作失败，请刷新后重试'; }
    finally { busy.value = false; }
}
function openPerson(index = -1): void {
    personIndex.value = index; personName.value = props.groups[index]?.name ?? ''; error.value = ''; personDialog.value = true;
}
async function savePerson(): Promise<void> {
    if (!personName.value || props.groups.some((g, i) => i !== personIndex.value && g.name.toLowerCase() === personName.value.toLowerCase())) {
        error.value = '请输入不重复的姓名'; return;
    }
    await run(async () => {
        const groups = copy();
        if (personIndex.value < 0) groups.push({ name: personName.value, accountIds: [] });
        else groups[personIndex.value]!.name = personName.value;
        await persist(groups); personDialog.value = false;
    });
}
async function deletePerson(index: number): Promise<void> {
    if (props.groups[index]?.accountIds.length) return;
    await run(async () => { const groups = copy(); groups.splice(index, 1); await persist(groups); });
}
async function movePerson(index: number, delta: number): Promise<void> {
    await run(async () => { const groups = copy(); const item = groups.splice(index, 1)[0]!; groups.splice(index + delta, 0, item); await persist(groups); });
}
async function moveAccount(index: number, position: number, delta: number): Promise<void> {
    await run(async () => { const groups = copy(); const ids = groups[index]!.accountIds; const id = ids.splice(position, 1)[0]!; ids.splice(position + delta, 0, id); await persist(groups); });
}
async function assign(id: string, owner: string | null): Promise<void> {
    if (!owner) return;
    await run(async () => { const groups = copy(); groups.find(group => group.name === owner)!.accountIds.push(id); await persist(groups); });
}
function openAccount(index: number): void { accountOwner.value = index; method.value = '支付宝'; accountLabel.value = ''; error.value = ''; accountDialog.value = true; }
async function saveAccount(): Promise<void> {
    await run(async () => {
        const owner = props.groups[accountOwner.value]!;
        const label = accountLabel.value || method.value;
        if (personAccounts(owner).some(account => paymentTypeName(account.name, owner.name) === label)) throw new Error('该人员已有同名账户');
        const category = method.value === '现金' ? 1 : method.value === '银行卡' ? 2 : 4;
        const { data } = await services.addAccount({
            name: label, category, type: 1, icon: category === 1 ? '1' : category === 2 ? '100' : '500',
            iconType: 0, color: method.value === '微信' ? '07c160' : '1677ff', currency: user.currentUserDefaultCurrency,
            balance: '0', balanceTime: Math.floor(Date.now() / 1000), comment: ''
        });
        if (!data.success || !data.result) throw new Error('创建账户失败');
        await store.loadAllAccounts({ force: true }).catch(e => { if (!e?.isUpToDate) throw e; });
        const groups = copy(); groups[accountOwner.value]!.accountIds.push(data.result.id);
        try { await persist(groups); } catch { throw new Error('账户已创建但人员分配失败，请在未分配账户中重新分配'); }
        accountDialog.value = false;
    });
}
async function toggleAccount(account: Account): Promise<void> {
    await run(async () => { await store.hideAccount({ account, hidden: !account.hidden }); });
}
async function deleteAccount(): Promise<void> {
    const account = pendingDelete.value;
    if (!account) return;
    await run(async () => {
        const previous = copy();
        const next = copy().map(group => ({ ...group, accountIds: group.accountIds.filter(id => id !== account.id) }));
        await persist(next);
        try {
            if (account.parentId && account.parentId !== '0') await store.deleteSubAccount({ subAccount: account });
            else await store.deleteAccount({ account });
        } catch {
            await persist(previous);
            throw new Error('无法删除此账户。已有历史交易时请使用停用，保留账目和统计。');
        }
        pendingDelete.value = null;
    });
}
</script>

