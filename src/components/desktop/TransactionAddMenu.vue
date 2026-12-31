<template>
    <v-menu location="bottom start" max-height="500">
        <template #activator="{ props: menuProps }">
            <v-btn v-bind="menuProps" color="primary" variant="flat" :append-icon="mdiChevronDown" :disabled="disabled">
                {{ tt('Add') }}
            </v-btn>
        </template>
        <v-list>
            <v-list-item :title="tt('Add Transaction')" :prepend-icon="mdiPlus" @click="emit('select', { type: 'manual' })" />
            <v-list-item :title="tt('Add Multiple Transactions')" :prepend-icon="mdiTablePlus" @click="emit('select', { type: 'multiple' })" />
            <v-divider v-if="isUserAIImageRecognitionEnabled() || isTransactionFromAITextRecognitionEnabled()" />
            <v-list-item v-if="isUserAIImageRecognitionEnabled()" :title="tt('AI Image Recognition')"
                         :subtitle="tt('Select multiple images for AI analysis')" :prepend-icon="mdiMagicStaff"
                         @click="emit('select', { type: 'image' })" />
            <v-list-item v-if="isTransactionFromAITextRecognitionEnabled()" :title="tt('AI Clipboard Text Recognition')"
                         :prepend-icon="mdiMagicStaff" @click="emit('select', { type: 'text' })" />
            <v-divider v-if="templates.length" />
            <v-list-item v-for="template in templates" :key="template.id" :title="template.name" :prepend-icon="mdiTextBoxOutline"
                         @click="emit('select', { type: 'template', template })" />
        </v-list>
    </v-menu>
</template>
<script setup lang="ts">
import { computed, onMounted } from 'vue';
import { mdiPlus, mdiChevronDown, mdiTablePlus, mdiMagicStaff, mdiTextBoxOutline } from '@mdi/js';
import { useI18n } from '@/locales/helpers.ts';
import { isUserAIImageRecognitionEnabled } from '@/lib/userAIModels.ts';
import { isTransactionFromAITextRecognitionEnabled } from '@/lib/server_settings.ts';
import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';
import type { TransactionAddAction } from '@/stores/desktopPage.ts';
import logger from '@/lib/logger.ts';
defineProps<{ disabled?: boolean }>();
const emit = defineEmits<{ (e: 'select', action: TransactionAddAction): void }>();
const { tt } = useI18n();
const store = useTransactionTemplatesStore();
const templates = computed(() => store.allVisibleNormalTemplates);
onMounted(() => { store.loadAllNormalTemplates({ force: false }).catch(error => logger.warn('Unable to load transaction templates', error)); });
</script>
