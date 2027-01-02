<template>
    <two-column-list-item-selection-sheet
        primary-key-field="category" primary-value-field="category"
        primary-title-field="name" primary-footer-field="displayBalance"
        primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="account"
        primary-sub-items-field="accounts" :primary-title-i18n="primaryTitleI18n"
        secondary-key-field="id" secondary-value-field="id"
        secondary-title-field="name" secondary-footer-field="displayBalance"
        secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="account" secondary-color-field="color"
        :enable-filter="true" :filter-placeholder="tt('Find account')" :filter-no-items-text="tt('No available account')"
        :items="items as Record<string, unknown>[]" :show="show" :model-value="modelValue"
        @update:show="emit('update:show', $event)" @update:model-value="emit('update:modelValue', $event)" />
</template>
<script setup lang="ts">
import TwoColumnListItemSelectionSheet from './TwoColumnListItemSelectionSheet.vue';
import { useI18n } from '@/locales/helpers.ts';
defineProps<{ items: object[]; show: boolean; modelValue: unknown; primaryTitleI18n?: boolean }>();
const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'update:modelValue', value: unknown): void;
}>();
const { tt } = useI18n();
</script>
