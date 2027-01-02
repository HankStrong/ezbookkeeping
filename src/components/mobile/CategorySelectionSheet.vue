<template>
    <tree-view-selection-sheet
        primary-key-field="id" primary-title-field="name"
        primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
        primary-hidden-field="hidden" primary-sub-items-field="subCategories"
        secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
        secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
        secondary-hidden-field="hidden"
        :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
        :items="(items ?? []) as Record<string, unknown>[]" :show="show" :model-value="modelValue"
        @update:show="emit('update:show', $event)" @update:model-value="emit('update:modelValue', $event)" />
</template>
<script setup lang="ts">
import TreeViewSelectionSheet from './TreeViewSelectionSheet.vue';
import { useI18n } from '@/locales/helpers.ts';
defineProps<{ items?: object[]; show: boolean; modelValue: unknown }>();
const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'update:modelValue', value: unknown): void;
}>();
const { tt } = useI18n();
</script>
