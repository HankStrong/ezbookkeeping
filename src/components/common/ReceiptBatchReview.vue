<template>
    <Teleport to="body">
        <div v-if="visible" class="receipt-review-backdrop">
            <section class="receipt-review" role="dialog" aria-modal="true" aria-labelledby="receipt-review-title">
                <header><h2 id="receipt-review-title">AI 识图 · 统一复核</h2><button :disabled="saving" @click="close">关闭</button></header>
                <p>共 {{ rows.length }} 张，已保存 {{ rows.filter(row => row.saved).length }} 笔。直接修改表格，取消勾选可跳过；点击图片查看原图。</p>
                <div class="receipt-review-scroll"><table>
                    <thead><tr><th>入账</th><th>图片</th><th>时间</th><th>类型</th><th>分类</th><th>账户</th><th>金额</th><th>转入账户 / 金额</th><th>备注</th><th>状态</th></tr></thead>
                    <tbody><tr v-for="(row, index) in rows" :key="row.session" :class="{ 'receipt-saved': row.saved }">
                        <td><input v-model="row.selected" type="checkbox" :disabled="saving || row.saved" :aria-label="'选择第' + (index + 1) + '行'" /></td>
                        <td><a :href="row.preview" target="_blank" rel="noopener"><img :src="row.preview" :alt="'图片 ' + (index + 1)" /></a><small>{{ index + 1 }}</small></td>
                        <td><input v-model="row.date" type="datetime-local" :disabled="saving || row.saved" /></td>
                        <td><select v-model.number="row.transaction.type" :disabled="saving || row.saved" @change="row.category = ''"><option :value="3">支出</option><option :value="2">收入</option><option :value="4">转账</option></select></td>
                        <td><receipt-category-picker v-model="row.category" :mobile="mobile" :categories="categories(row.transaction.type)" :disabled="saving || row.saved" /></td>
                        <td><receipt-account-picker v-model="row.transaction.sourceAccountId" :mobile="mobile" :accounts="accounts.allVisiblePlainAccounts" :groups="walletGroups" :disabled="saving || row.saved" /></td>
                        <td><input v-model="row.amount" type="number" step="0.01" min="0.01" :disabled="saving || row.saved" /></td>
                        <td><template v-if="row.transaction.type === 4"><receipt-account-picker v-model="row.transaction.destinationAccountId" :mobile="mobile" :accounts="accounts.allVisiblePlainAccounts" :groups="walletGroups" :disabled="saving || row.saved" /><input v-model="row.destinationAmount" type="number" step="0.01" min="0.01" :disabled="saving || row.saved" /></template><span v-else>—</span></td>
                        <td><input v-model="row.transaction.comment" :disabled="saving || row.saved" /></td>
                        <td role="status">{{ row.saved ? '已保存' : row.error || '待确认' }}</td>
                    </tr></tbody>
                </table></div>
                <footer><span>{{ selectedRows.length }} 笔待保存<span v-if="saving"> · 正在保存…</span></span><button :disabled="saving || !selectedRows.length" @click="save">确认并保存 {{ selectedRows.length }} 笔</button></footer>
            </section>
        </div>
    </Teleport>
</template>
<script setup lang="ts">
import { computed, ref, onBeforeUnmount } from 'vue';
import ReceiptCategoryPicker from '@/components/common/ReceiptCategoryPicker.vue';
import { transactionTypeToCategoryType, isSubCategoryIdAvailable } from '@/lib/category.ts';
import ReceiptAccountPicker from '@/components/common/ReceiptAccountPicker.vue';
import { useWalletGroups } from '@/lib/walletGroups.ts';
import { Decimal } from 'decimal.js';
import { Transaction } from '@/models/transaction.ts';
import type { RecognizedTransactionResponse } from '@/models/large_language_model.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useUserStore } from '@/stores/user.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { setTransactionModelByTransaction } from '@/lib/transaction.ts';
import { getTimezoneOffsetMinutes } from '@/lib/datetime.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
defineProps<{ mobile?: boolean }>();
interface Result { response: RecognizedTransactionResponse; imageFile: File }
interface Row { transaction: Transaction; file: File; preview: string; selected: boolean; saved: boolean; error: string; session: string; date: string; amount: string; destinationAmount: string; category: string }
const accounts = useAccountsStore(), categoryStore = useTransactionCategoriesStore(), tags = useTransactionTagsStore();
const store = useTransactionsStore(), user = useUserStore(), settings = useSettingsStore();
const { walletGroups } = useWalletGroups();
const visible = ref(false), saving = ref(false), rows = ref<Row[]>([]);
const selectedRows = computed(() => rows.value.filter(row => row.selected && !row.saved));
let resolve: ((changed: boolean) => void) | undefined;
function categories(type: number) {
    const categoryType = transactionTypeToCategoryType(type);
    return categoryType === null ? [] : categoryStore.allTransactionCategories[categoryType] ?? [];
}
function dateText(time: number): string {
    const date = new Date(time * 1000);
    return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
}
function release(): void { rows.value.forEach(row => URL.revokeObjectURL(row.preview)); }
async function open(results: Result[]): Promise<boolean> {
    await Promise.all([accounts.loadAllAccounts({ force: false }), categoryStore.loadAllCategories({ force: false }), tags.loadAllTags({ force: false })]);
    release();
    rows.value = results.map(result => {
        const r = result.response, time = r.time || Math.floor(Date.now() / 1000), timezone = settings.appSettings.timeZone;
        const transaction = Transaction.createNewTransaction(r.type || 3, time, timezone, getTimezoneOffsetMinutes(time, timezone));
        setTransactionModelByTransaction(transaction, null, categoryStore.allTransactionCategories, categoryStore.allTransactionCategoriesMap,
            accounts.allVisiblePlainAccounts, accounts.allAccountsMap, tags.allTransactionTagsMap, user.currentUserDefaultAccountId, accounts.fallbackDefaultAccountId,
            { type: r.type, time, categoryId: r.categoryId, accountId: r.sourceAccountId, destinationAccountId: r.destinationAccountId, amount: r.sourceAmount, destinationAmount: r.destinationAmount, tagIds: r.tagIds?.join(','), comment: r.comment }, false);
        return { transaction, file: result.imageFile, preview: URL.createObjectURL(result.imageFile), selected: true, saved: false, error: '', session: generateRandomUUID(), date: dateText(transaction.time), amount: new Decimal(transaction.sourceAmount).div(100).toString(), destinationAmount: new Decimal(transaction.destinationAmount).div(100).toString(), category: transaction.categoryId };
    });
    visible.value = true;
    return new Promise<boolean>(done => { resolve = done; });
}
function validate(row: Row): void {
    const amount = new Decimal(row.amount).mul(100);
    if (!amount.isFinite() || !amount.isInteger() || !amount.greaterThan(0) || !Number.isSafeInteger(amount.toNumber())) throw new Error('请输入有效金额（最多两位小数）');
    if (!row.category || !isSubCategoryIdAvailable(categories(row.transaction.type), row.category)) throw new Error('请选择有效分类');
    if (!accounts.allAccountsMap[row.transaction.sourceAccountId]) throw new Error('请选择账户');
    const time = new Date(row.date).getTime() / 1000;
    if (!Number.isFinite(time)) throw new Error('请输入有效时间');
    row.transaction.time = time;
    row.transaction.utcOffset = getTimezoneOffsetMinutes(time, row.transaction.timeZone);
    row.transaction.sourceAmount = amount.toNumber();
    row.transaction.setCategoryId(row.category);
    if (row.transaction.type === 4) {
        if (!accounts.allAccountsMap[row.transaction.destinationAccountId] || row.transaction.destinationAccountId === row.transaction.sourceAccountId) throw new Error('请选择不同的转入账户');
        const destination = new Decimal(row.destinationAmount).mul(100);
        if (!destination.isFinite() || !destination.isInteger() || !destination.greaterThan(0) || !Number.isSafeInteger(destination.toNumber())) throw new Error('请输入有效转入金额');
        row.transaction.destinationAmount = destination.toNumber();
    }
}
async function save(): Promise<void> {
    if (saving.value) return;
    const selected = [...selectedRows.value];
    let valid = true;
    for (const row of selected) { row.error = ''; try { validate(row); } catch (error) { row.error = error instanceof Error ? error.message : '请检查本行'; valid = false; } }
    if (!valid) return;
    saving.value = true;
    for (const row of selected) {
        try {
            if (settings.appSettings.autoUploadTransactionPictureForAIRecognition && !row.transaction.pictures?.length) {
                row.transaction.addPicture(await store.uploadTransactionPicture({ pictureFile: row.file, clientSessionId: row.session }));
            }
            await store.saveTransaction({ transaction: row.transaction as Transaction, defaultCurrency: user.currentUserDefaultCurrency, isEdit: false, clientSessionId: row.session });
            row.saved = true;
            row.selected = false;
        } catch (error) { row.error = error && typeof error === 'object' && 'message' in error ? String(error.message) : '保存失败，请检查后重试'; }
    }
    saving.value = false;
}
function close(): void {
    if (saving.value) return;
    if (rows.value.some(row => !row.saved) && !window.confirm('关闭会放弃尚未保存的识别结果，确定关闭？')) return;
    visible.value = false;
    resolve?.(rows.value.some(row => row.saved));
    release(); rows.value = [];
}
onBeforeUnmount(release);
defineExpose({ open });
</script>
<style scoped>
.receipt-review-backdrop{position:fixed;inset:0;z-index:10500;background:#0008;display:flex;align-items:center;justify-content:center;padding:16px;color:#202124;font:14px system-ui}
.receipt-review{background:#fff;border-radius:16px;width:min(1500px,100%);max-height:94dvh;display:flex;flex-direction:column;box-shadow:0 12px 48px #0004;overflow:hidden}
header,footer{display:flex;align-items:center;justify-content:space-between;gap:16px;padding:16px}h2{font-size:20px;margin:0}p{padding:0 16px;margin:0 0 12px}.receipt-review-scroll{overflow:auto;flex:1;min-height:0}table{border-collapse:collapse;min-width:1220px;width:100%}th,td{padding:10px;border-bottom:1px solid #ddd;text-align:left;vertical-align:middle}th{position:sticky;top:0;background:#f5f6f8;z-index:1;white-space:nowrap}input,select{font:inherit;border:1px solid #bbb;border-radius:6px;padding:8px;background:#fff;color:#202124;min-height:38px;width:100%;box-sizing:border-box}input[type=checkbox]{width:20px;min-height:20px}input[type=number]{width:110px}input[type=datetime-local]{width:200px}select{min-width:130px}td img{width:48px;height:58px;object-fit:contain}small{display:block}button{border:1px solid #ccc;border-radius:8px;padding:10px 16px;cursor:pointer;font:inherit;background:#f5f6f8}footer button{background:#2563eb;color:white;border:0}button:disabled{opacity:.5;cursor:default}.receipt-saved{opacity:.6}td:last-child{min-width:140px;color:#a33}footer{border-top:1px solid #ddd;flex-wrap:wrap}@media(max-width:600px){.receipt-review-backdrop{padding:0}.receipt-review{height:100dvh;max-height:100dvh;border-radius:0}h2{font-size:18px}header,footer{padding:12px}}
</style>
