<template>
    <f7-block v-if="drafts.length" class="offline-pending">
        <button class="button button-outline" type="button" @click="open(true)">
            {{ drafts.length }} {{ tr('pending sync · View', '笔待同步 · 查看') }}
        </button>
    </f7-block>
    <f7-popup :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar :title="queueOnly ? tr('Pending sync', '待同步') : tr('Add offline transaction', '离线添加交易')">
                <f7-nav-right><f7-link @click="opened = false">{{ tr('Close', '关闭') }}</f7-link></f7-nav-right>
            </f7-navbar>
            <f7-block v-if="message"><p role="status" aria-live="polite">{{ message }}</p></f7-block>
            <f7-block v-if="!queueOnly">
                <form v-if="options" class="offline-form" @submit.prevent="save">
                    <label>{{ tr('Amount', '金额') }}<input v-model.trim="amount" required inputmode="decimal" autocomplete="off" /></label>
                    <label>{{ tr('Type', '类型') }}
                        <select v-model.number="type" @change="categoryId = ''">
                            <option :value="3">{{ tr('Expense', '支出') }}</option>
                            <option :value="2">{{ tr('Income', '收入') }}</option>
                        </select>
                    </label>
                    <label>{{ tr('Account', '付款或收款账户') }}
                        <select v-model="accountId" required>
                            <option disabled value="">—</option>
                            <option v-for="account in options.accounts" :key="account.id" :value="account.id">{{ account.name }}</option>
                        </select>
                    </label>
                    <label>{{ tr('Category', '开支或收入分类') }}
                        <select v-model="categoryId" required>
                            <option disabled value="">—</option>
                            <option v-for="category in options.categories[type]" :key="category.id" :value="category.id">{{ category.name }}</option>
                        </select>
                    </label>
                    <label>{{ tr('Member or tag', '成员或标签') }}
                        <select v-model="tagId">
                            <option value="">—</option>
                            <option v-for="tag in options.tags" :key="tag.id" :value="tag.id">{{ tag.name }}</option>
                        </select>
                    </label>
                    <details>
                        <summary>{{ tr('Time, notes or screenshot', '时间、备注或截图') }}</summary>
                        <label>{{ tr('Date and time', '交易时间') }}<input v-model="dateTime" required type="datetime-local" /></label>
                    <label>{{ tr('Description', '备注') }}<input v-model.trim="comment" maxlength="255" /></label>
                    <label>{{ tr('Screenshot attachment', '付款截图（附件）') }}<input ref="pictureInput" type="file" accept="image/*" /></label>
                    </details>
                    <button class="button button-fill" :disabled="busy">{{ tr('Save on this phone', '保存到手机') }}</button>
                </form>
            </f7-block>
            <f7-block v-if="queueOnly">
                <p>{{ drafts.length }} {{ tr('pending sync', '笔待同步') }}</p>
                <ul v-if="drafts.length">
                    <li v-for="draft in drafts" :key="draft.id">
                        {{ new Date(draft.transaction.time * 1000).toLocaleString() }} · {{ (draft.transaction.sourceAmount / 100).toFixed(2) }}
                        {{ draft.transaction.comment }}
                        <button type="button" :disabled="busy" @click="discard(draft)">
                            {{ tr('Discard', '移除草稿') }}
                        </button>
                    </li>
                </ul>
                <button class="button button-fill" :disabled="busy || !drafts.length" @click="sync">
                    {{ tr('Sync now', '立即同步') }}
                </button>
            </f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';

import type { AccountInfoResponse } from '@/models/account.ts';
import type { TransactionCategoryInfoResponse } from '@/models/transaction_category.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { getCurrentUserInfo, isUserUnlocked } from '@/lib/userstate.ts';
import services from '@/lib/services.ts';
import {
    cacheOfflineOptions, getOfflineOptions, listOfflineDrafts, removeOfflineDraft, storeOfflineDraft
} from '@/lib/offlineTransactions.ts';
import type { OfflineChoice, OfflineDraft, OfflineOptions } from '@/lib/offlineTransactions.ts';

const props = defineProps<{ owner: string; language: string }>();
const transactions = useTransactionsStore();
const opened = ref(false);
const queueOnly = ref(false);
let refreshingOptions = false;
const busy = ref(false);
const message = ref('');
const drafts = ref<OfflineDraft[]>([]);
const options = ref<OfflineOptions>();
const type = ref(3);
const amount = ref('');
const accountId = ref('');
const categoryId = ref('');
const tagId = ref('');
const comment = ref('');
const pictureInput = ref<HTMLInputElement>();
const dateTime = ref('');

function tr(en: string, zh: string): string {
    return /^zh/i.test(props.language) ? zh : en;
}

function sameUser(owner: string): boolean {
    return props.owner === owner && getCurrentUserInfo()?.username === owner && isUserUnlocked();
}

function updateDateTime(): void {
    const now = new Date();
    dateTime.value = new Date(now.getTime() - now.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
}

function selectable(items: (AccountInfoResponse | TransactionCategoryInfoResponse)[], parent = ''): OfflineChoice[] {
    return items.filter(item => !item.hidden).flatMap(item => {
        const children = 'balance' in item ? item.subAccounts : item.subCategories;
        const name = parent + item.name;
        return children?.length ? selectable(children, name + ' / ') : [{ id: item.id, name }];
    });
}

async function open(showQueue = false): Promise<void> {
    const owner = props.owner;
    if (!sameUser(owner)) {
        return;
    }

    queueOnly.value = showQueue;
    opened.value = true;
    message.value = '';
    if (!amount.value) {
        updateDateTime();
    }

    try {
        options.value = await getOfflineOptions(owner);
        drafts.value = await listOfflineDrafts(owner);
    } catch {
        message.value = tr('Local storage is unavailable.', '无法访问手机存储。');
        return;
    }

    if (!showQueue && !options.value) {
        await refreshOptions();
        if (!options.value) {
            message.value = tr('Connect to your home network once to download accounts and categories.', '请先连一次家庭网络，加载账户和分类。');
        }
    }
}

async function refreshOptions(): Promise<void> {
    const owner = props.owner;
    if (refreshingOptions || !sameUser(owner) || !navigator.onLine) {
        return;
    }
    refreshingOptions = true;
    try {
        const [accounts, categories, tags] = await Promise.all([
            services.getAllAccounts({ visibleOnly: true }),
            services.getAllTransactionCategories(),
            services.getAllTransactionTags()
        ]);

        if (!sameUser(owner) || !accounts.data.result || !categories.data.result || !tags.data.result) {
            return;
        }

        const updated = {
            accounts: selectable(accounts.data.result),
            categories: {
                2: selectable(categories.data.result[1] ?? []),
                3: selectable(categories.data.result[2] ?? [])
            },
            tags: tags.data.result.filter(tag => !tag.hidden).map(({ id, name }) => ({ id, name }))
        };
        await cacheOfflineOptions(owner, updated);
        options.value = updated;
    } catch {
        // Keep the last local snapshot when the server is unavailable.
    } finally {
        refreshingOptions = false;
    }
}

async function save(): Promise<void> {
    const owner = props.owner;
    if (busy.value || !sameUser(owner) || !options.value) {
        return;
    }

    const parts = /^(\d+)(?:[.,](\d{1,2}))?$/.exec(amount.value);
    const cents = parts ? Number(parts[1]) * 100 + Number((parts[2] || '').padEnd(2, '0')) : NaN;
    const time = new Date(dateTime.value);
    const picture = pictureInput.value?.files?.[0];

    if (!Number.isSafeInteger(cents) || cents <= 0 || !Number.isFinite(time.getTime())
        || !options.value.accounts.some(account => account.id === accountId.value)
        || !options.value.categories[type.value]?.some(category => category.id === categoryId.value)) {
        message.value = tr('Check the amount, date, account and category.', '请检查金额、日期、账户和分类。');
        return;
    }

    busy.value = true;
    try {
        const id = crypto.randomUUID();
        await storeOfflineDraft({
            owner, id, picture,
            transaction: {
                type: type.value, categoryId: categoryId.value, sourceAccountId: accountId.value,
                time: Math.floor(time.getTime() / 1000), utcOffset: -time.getTimezoneOffset(),
                sourceAmount: cents, destinationAccountId: '0', destinationAmount: 0, hideAmount: false,
                tagIds: tagId.value ? [tagId.value] : [], pictureIds: [], comment: comment.value, notes: '',
                clientSessionId: id, offlineDraftId: id
            }
        });
        amount.value = '';
        comment.value = '';
        if (pictureInput.value) {
            pictureInput.value.value = '';
        }
        message.value = tr('Saved on this phone. Pending sync.', '已保存到手机，等待同步。');
        drafts.value = await listOfflineDrafts(owner);
        opened.value = false;
    } catch {
        message.value = tr('Could not save to this phone.', '保存失败，请检查手机存储。');
    } finally {
        busy.value = false;
    }
}

async function discard(draft: OfflineDraft): Promise<void> {
    if (busy.value || !sameUser(draft.owner) || !window.confirm(tr(
        'Remove this draft from this phone? Any previously synced transaction will stay in your ledger.',
        '从手机移除这条草稿？如果它已经同步，账本里的交易会保留。'
    ))) {
        return;
    }
    busy.value = true;
    try {
        await removeOfflineDraft(draft.owner, draft.id);
        drafts.value = await listOfflineDrafts(draft.owner);
    } catch {
        message.value = tr('Could not remove the local draft.', '无法移除这条草稿。');
    } finally {
        busy.value = false;
    }
}

async function sync(): Promise<void> {
    const owner = props.owner;
    if (busy.value || !sameUser(owner)) {
        return;
    }

    busy.value = true;
    let synced = 0;
    try {
        for (const draft of await listOfflineDrafts(owner)) {
            if (!sameUser(owner)) {
                break;
            }
            if (draft.picture && !draft.transaction.pictureIds.length) {
                const uploaded = await services.uploadTransactionPicture({ pictureFile: draft.picture, clientSessionId: draft.id });
                if (!uploaded.data.result?.pictureId) {
                    throw new Error('Picture upload failed');
                }

                draft.transaction.pictureIds.push(uploaded.data.result.pictureId);
                await storeOfflineDraft(draft);
            }
            if (!sameUser(owner)) {
                break;
            }

            const response = await services.addTransaction(draft.transaction);
            if (!response.data.success || !response.data.result) {
                throw new Error('Transaction submission failed');
            }

            await removeOfflineDraft(owner, draft.id);
            synced++;
        }

        message.value = tr('Synced: ', '已同步：') + synced;
    } catch {
        message.value = tr('Sync paused. Unsynced entries are still on this phone.', '同步暂停，未同步的记录仍保存在手机。请检查家庭 Wi-Fi、登录状态或交易设置后重试。');
    } finally {
        if (synced) {
            transactions.updateTransactionListInvalidState(true);
        }
        try {
            drafts.value = await listOfflineDrafts(owner);
        } catch {
            message.value = tr('Could not read local drafts.', '无法读取手机里的待同步记录。');
        }
        busy.value = false;
    }
}

onMounted(async () => {
    try {
        if (sameUser(props.owner)) {
            drafts.value = await listOfflineDrafts(props.owner);
            options.value = await getOfflineOptions(props.owner);
            void refreshOptions();
        }
    } catch {
        // Opening the panel reports storage failures.
    }
});
defineExpose({ open });
</script>

<style scoped>
.offline-pending {
    margin-top: 12px;
    margin-bottom: 12px;
}
.offline-form {
    display: grid;
    gap: 12px;
}
.offline-form label {
    display: grid;
    gap: 4px;
}
.offline-form :is(input, select) {
    box-sizing: border-box;
    width: 100%;
    padding: 8px;
    border: 1px solid var(--f7-theme-color);
    border-radius: 6px;
    font: inherit;
    color: inherit;
}
</style>
