<template>
    <div class="receipt-category-picker">
        <button v-if="mobile" type="button" class="receipt-category-button" :disabled="disabled || !hasCategories" @click="showSheet = true">{{ label }} <span aria-hidden="true">›</span></button>
        <Teleport v-if="mobile" to="body">
            <category-selection-sheet :items="categories" :model-value="modelValue" v-model:show="showSheet" @update:model-value="selectCategory" />
        </Teleport>
        <select v-else :value="modelValue" :disabled="disabled" aria-label="分类" @change="selectCategory(($event.target as HTMLSelectElement).value)">
            <option value="">请选择分类</option>
            <option v-for="category in visibleCategories" :key="category.id" :value="category.id">{{ category.name }}</option>
        </select>
    </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import CategorySelectionSheet from '@/components/mobile/CategorySelectionSheet.vue';
import type { TransactionCategory } from '@/models/transaction_category.ts';
import { getFirstVisibleCategoryId, getTransactionPrimaryCategoryName, getTransactionSecondaryCategoryName, isSubCategoryIdAvailable } from '@/lib/category.ts';
const props = defineProps<{ modelValue: string; categories: TransactionCategory[]; disabled?: boolean; mobile?: boolean }>();
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>();
const showSheet = ref(false);
const hasCategories = computed(() => !!getFirstVisibleCategoryId(props.categories));
const visibleCategories = computed(() => props.categories.flatMap(category => category.subCategories ?? []).filter(category => isSubCategoryIdAvailable(props.categories, category.id)));
const label = computed(() => {
    const primary = getTransactionPrimaryCategoryName(props.modelValue, props.categories);
    const secondary = getTransactionSecondaryCategoryName(props.modelValue, props.categories);
    return primary && secondary ? primary + ' › ' + secondary : '请选择分类';
});
function selectCategory(value: unknown): void {
    if (!props.disabled && typeof value === 'string' && isSubCategoryIdAvailable(props.categories, value)) emit('update:modelValue', value);
}
</script>
<style scoped>
.receipt-category-button,select{font:inherit;border:1px solid #bbb;border-radius:6px;padding:8px 12px;background:#fff;color:#202124;min-height:38px;min-width:150px;width:100%;box-sizing:border-box}.receipt-category-button{display:flex;align-items:center;justify-content:space-between;gap:12px;text-align:left}.receipt-category-button:disabled{opacity:.5}
</style>
