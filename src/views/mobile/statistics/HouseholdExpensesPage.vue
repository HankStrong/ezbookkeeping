<template>
    <f7-page ptr @ptr:refresh="refresh">
        <f7-navbar :title="tr('Household expenses', '家庭开支')" :back-link="tt('Back')">
            <f7-nav-right>
                <f7-link href="/statistic/transaction">{{ tr('More statistics', '更多统计') }}</f7-link>
            </f7-nav-right>
        </f7-navbar>

        <div class="household-report">
            <div v-if="members.length" class="household-filters" role="group" :aria-label="tr('Spending attribution', '开支归属')">
                <button type="button" :aria-pressed="scope === ''" @click="scope = ''">{{ tr('All', '全家') }}</button>
                <button v-for="member in visibleMembers" :key="member.id" type="button"
                        :aria-pressed="scope === member.id" @click="scope = member.id">{{ member.name }}</button>
            </div>

            <div class="household-total">
                <div class="household-period">
                    <span>{{ tr('Total expenses', '支出合计') }}</span>
                    <select v-model="period" :aria-label="tr('Period', '统计期间')">
                        <option value="current">{{ tr('This month', '本月') }}</option>
                        <option value="previous">{{ tr('Last month', '上月') }}</option>
                    </select>
                </div>
                <div class="household-total-amount" aria-live="polite">{{ loading || failed ? '—' : displayAmount(total) }}</div>
            </div>

            <section class="household-categories">
                <div class="household-categories-heading">
                    <select v-model="dimension" :aria-label="tr('Breakdown', '统计维度')">
                        <option value="payment">{{ tr('By payment method', '按付款方式') }}</option>
                        <option value="person">{{ tr('By person', '按人员') }}</option>
                        <option value="category">{{ tr('By category', '按消费分类') }}</option>
                    </select>
                    <button v-if="members.length" type="button" class="unassigned-button"
                            :aria-pressed="scope === 'unassigned'"
                            @click="scope = scope === 'unassigned' ? '' : 'unassigned'">
                        {{ tr('Unassigned', '未归属') }}
                    </button>
                </div>
                <p v-if="loading" role="status">{{ tr('Loading…', '正在加载…') }}</p>
                <p v-else-if="failed" role="alert">{{ tr('Could not load expenses.', '暂时无法加载开支。') }}
                    <button type="button" class="unassigned-button" @click="load">{{ tr('Retry', '重试') }}</button>
                </p>
                <template v-else>
                    <p v-if="missingExchangeRate" role="status">
                        {{ tr('Some expenses are omitted because an exchange rate is unavailable.', '部分外币开支缺少汇率，未计入合计。') }}
                    </p>
                    <p v-if="!rows.length">{{ tr('No expenses in this period.', '这段时间没有开支。') }}</p>
                    <details v-for="row in rows" :key="row.id" class="household-category">
                        <summary>
                            <span>{{ row.name }}</span>
                            <span class="household-bar" aria-hidden="true"><span :style="{ width: barWidth(row.amount) }"></span></span>
                            <span>{{ displayAmount(row.amount) }}</span>
                        </summary>
                        <div v-for="[id, item] in row.children" :key="id" class="household-child">
                            <span>{{ item.name }}</span><span>{{ displayAmount(item.amount) }}</span>
                        </div>
                    </details>
                </template>
            </section>
        </div>
    </f7-page>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { CategoryType } from '@/core/category.ts';

import { TimezoneTypeForStatistics } from '@/core/timezone.ts';
import type { BigDecimal } from '@/core/numeral.ts';
import { type TransactionStatisticResponseItem } from '@/models/transaction.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useUserStore } from '@/stores/user.ts';
import { paymentOwner, paymentTypeName } from '@/lib/householdPayments.ts';
import { useWalletGroups } from '@/lib/walletGroups.ts';
import { useHouseholdMembers } from '@/lib/householdMembers.ts';
import { BIG_DECIMAL_ZERO, parseBigDecimal } from '@/lib/numeral.ts';
import services from '@/lib/services.ts';

interface BreakdownItem { name: string; amount: BigDecimal }
interface CategoryRow extends BreakdownItem { id: string; children: Map<string, BreakdownItem> }

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();
const accounts = useAccountsStore();
const categories = useTransactionCategoriesStore();
const rates = useExchangeRatesStore();
const settings = useSettingsStore();
const user = useUserStore();
const { walletGroups } = useWalletGroups();
const { members, loadMembers } = useHouseholdMembers();
const visibleMembers = computed(() => members.value.filter(member => !member.hidden));
const period = ref('current');
const dimension = ref('payment');
const scope = ref('');
const items = ref<TransactionStatisticResponseItem[]>([]);
const loading = ref(true);
const failed = ref(false);
let requestNumber = 0;

function tr(en: string, zh: string): string {
    return /^zh/i.test(user.currentUserLanguage) ? zh : en;
}

function displayAmount(amount: BigDecimal): string {
    return formatAmountToLocalizedNumeralsWithCurrency(amount, user.currentUserDefaultCurrency);
}

const breakdown = computed(() => {
    const result = new Map<string, CategoryRow>();
    let missingRate = false;
    for (const item of items.value) {
        const category = categories.allTransactionCategoriesMap[item.categoryId];
        const account = accounts.allAccountsMap[item.accountId];
        if (!category || category.type !== CategoryType.Expense || !account) {
            continue;
        }
        const owner = paymentOwner(account.id, walletGroups.value);
        const selectedMember = members.value.find(member => member.id === scope.value);
        if (scope.value === 'unassigned' ? !!owner : selectedMember && owner !== selectedMember.name) continue;
        const original = parseBigDecimal(item.amount);
        const amount = account.currency === user.currentUserDefaultCurrency
            ? original : rates.getExchangedAmount(original, account.currency, user.currentUserDefaultCurrency);
        if (!amount) {
            missingRate = true;
            continue;
        }
        const method = paymentTypeName(account.name, owner);
        const parent = dimension.value === 'payment' ? { id: method, name: method }
            : dimension.value === 'person' ? { id: owner || 'unassigned', name: owner || tr('Unassigned', '未归属') }
            : categories.allTransactionCategoriesMap[category.parentId] ?? category;
        const detail = dimension.value === 'payment' ? { id: owner, name: owner || tr('Unassigned', '未归属') }
            : dimension.value === 'person' ? { id: method, name: method } : category;
        let row = result.get(parent.id);
        if (!row) {
            row = { id: parent.id, name: parent.name, amount: BIG_DECIMAL_ZERO, children: new Map() };
            result.set(parent.id, row);
        }
        row.amount = row.amount.add(amount);
        const child = row.children.get(detail.id);
        row.children.set(detail.id, { name: detail.name, amount: (child?.amount ?? BIG_DECIMAL_ZERO).add(amount) });
    }
    return {
        rows: [...result.values()].sort((a, b) => b.amount.greaterThan(a.amount) ? 1 : a.amount.greaterThan(b.amount) ? -1 : 0),
        missingRate
    };
});
const rows = computed(() => breakdown.value.rows);
const missingExchangeRate = computed(() => breakdown.value.missingRate);
const total = computed(() => rows.value.reduce((amount, row) => amount.add(row.amount), BIG_DECIMAL_ZERO));

function barWidth(amount: BigDecimal): string {
    const max = Number(rows.value[0]?.amount.toString()) || 0;
    return max > 0 ? Math.max(0, Number(amount.toString()) / max * 100) + '%' : '0%';
}

async function load(): Promise<void> {
    const request = ++requestNumber;
    loading.value = true;
    failed.value = false;
    try {
        await Promise.all([loadMembers(), accounts.loadAllAccounts({ force: false }), categories.loadAllCategories({ force: false })]);
        if (request !== requestNumber) {
            return;
        }

        const now = new Date();
        const month = now.getMonth() - (period.value === 'previous' ? 1 : 0);
        const startTime = Math.floor(new Date(now.getFullYear(), month, 1).getTime() / 1000);
        const endTime = Math.floor(new Date(now.getFullYear(), month + 1, 1).getTime() / 1000) - 1;

        const { data } = await services.getTransactionStatistics({
            startTime, endTime, tagFilter: '',
            keyword: '', matchMode: 0,
            useTransactionTimezone: settings.appSettings.statistics.defaultTimezoneType === TimezoneTypeForStatistics.TransactionTimezone.type
        });
        if (!data.success || !data.result) {
            throw new Error('Unable to load expenses');
        }
        if (request === requestNumber) {
            items.value = data.result.items;
        }
    } catch {
        if (request === requestNumber) {
            failed.value = true;
        }
    } finally {
        if (request === requestNumber) {
            loading.value = false;
        }
    }
}

async function refresh(done?: () => void): Promise<void> {
    await load();
    done?.();
}

watch([scope, period], load);
onMounted(load);
</script>

<style scoped>
.household-report { padding: 16px; margin: auto; max-width: 660px; }
.household-filters { display: flex; flex-wrap: wrap; gap: 6px; }
.household-filters button, .household-period select {
    min-height: 42px;
    color: inherit;
    border: 1px solid var(--f7-list-item-border-color, #d5ddd4);
    border-radius: 8px;
    background: transparent;
    padding: 7px 8px;
    font: inherit;
}
.household-filters button { flex: 1 1 auto; }
.household-filters button[aria-pressed=true] { background: #355e39; border-color: #355e39; color: white; }
.household-period, .household-categories-heading, .household-child { display: flex; justify-content: space-between; align-items: center; gap: 10px; }
.household-total { padding: 18px 0; border-bottom: 1px solid var(--f7-list-item-border-color, #d5ddd4); }
.household-total-amount { font-size: clamp(2.2rem, 9vw, 3.4rem); font-weight: 700; overflow-wrap: anywhere; }
.household-categories-heading h2 { font-size: 1.12rem; }
.unassigned-button { color: inherit; background: transparent; border: 0; text-decoration: underline; font: inherit; }
.unassigned-button[aria-pressed=true] { font-weight: 700; }
.household-category summary {
    cursor: pointer;
    display: grid;
    grid-template-columns: minmax(3.5em, auto) minmax(2em, 1fr) auto;
    align-items: center;
    gap: 10px;
    padding: 12px 0;
}
.household-bar { height: 8px; overflow: hidden; border-radius: 6px; background: #8da18735; }
.household-bar span { display: block; height: 100%; background: #517d50; border-radius: inherit; }
.household-child { padding: 5px 0 5px 12px; opacity: 0.8; }
</style>
