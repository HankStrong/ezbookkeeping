<template>
    <f7-sheet :swipe-to-close="!busy" swipe-handler=".swipe-handler" style="height:auto;max-height:85dvh" :opened="show" @sheet:closed="onClosed">
        <f7-toolbar class="toolbar-with-swipe-handler">
            <div class="swipe-handler"></div>
            <div class="left"><f7-link v-if="!busy" @click="cancel">取消</f7-link><f7-link v-else @click="stop">停止分析</f7-link></div>
            <div class="right"><f7-button fill :disabled="busy || !items.length" @click="confirm">分析 {{ items.length }} 张</f7-button></div>
        </f7-toolbar>
        <div style="max-height:70dvh;overflow:auto">
            <receipt-image-grid :items="items" :busy="busy" @add="choose" @remove="remove" />
            <p class="padding-horizontal">{{ tt('Uploaded image and personal data will be sent to the large language model, please be aware of potential privacy risks.') }}</p>
            <f7-link class="padding-horizontal padding-bottom" @click="downloadDiagnostics">下载图片处理日志</f7-link>
        </div>
        <input ref="imageInput" type="file" hidden :accept="SUPPORTED_IMAGE_EXTENSIONS" multiple @change="onSelect" />
    </f7-sheet>
</template>
<script setup lang="ts">
import { useTemplateRef } from 'vue';
import ReceiptImageGrid from '@/components/common/ReceiptImageGrid.vue';
import { useReceiptImageSelection, type ReceiptImageResult } from '@/lib/receiptImageSelection.ts';
import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { SUPPORTED_IMAGE_EXTENSIONS } from '@/consts/file.ts';
export type AIImageRecognitionResult = ReceiptImageResult;
defineProps<{ show: boolean }>();
const emit = defineEmits<{ (e: 'update:show', value: boolean): void; (e: 'recognition:change', value: ReceiptImageResult[]): void }>();
const { tt } = useI18n();
const { showToast } = useI18nUIComponents();
const { items, busy, add, remove, clear, stop, analyze } = useReceiptImageSelection();
const imageInput = useTemplateRef<HTMLInputElement>('imageInput');
let completed: ReceiptImageResult[] | undefined;
function choose(): void { if (!busy.value) imageInput.value?.click(); }
function openPicker(): void { emit('update:show', true); choose(); }
function loadImage(image: Blob): void { clear(); add([image instanceof File ? image : new File([image], 'shared-image', { type: image.type })]); }
function onSelect(event: Event): void { const input = event.target as HTMLInputElement; add(Array.from(input.files || [])); input.value = ''; emit('update:show', true); }
async function confirm(): Promise<void> {
    try { const results = await analyze(); if (results) { completed = results; emit('update:show', false); } }
    catch { showToast('图片识别失败，可重试或删除失败图片后继续。'); }
}
function cancel(): void { if (busy.value) return; completed = undefined; clear(); emit('update:show', false); }
function onClosed(): void { const results = completed; completed = undefined; clear(); emit('update:show', false); if (results) emit('recognition:change', results); }
function downloadDiagnostics(): void {
    const blob = new Blob([JSON.stringify({ time: new Date().toISOString(), version: 'thumbnail-grid', items: items.value.map((item, index) => ({ index: index + 1, status: item.status })), history: JSON.parse(localStorage.getItem('ebk-image-queue-log') || '[]') })], { type: 'application/json' });
    const url = URL.createObjectURL(blob), link = document.createElement('a'); link.href = url; link.download = 'image-queue-log.json'; link.click(); setTimeout(() => URL.revokeObjectURL(url), 10000);
}
defineExpose({ loadImage, openPicker });
</script>
