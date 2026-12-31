<template>
    <v-dialog width="900" :persistent="busy || !!items.length" v-model="showState" @paste="onPaste">
        <one-column-dialog-layout content-class="pa-0" content-style="max-height: 70dvh; overflow: auto"
                                  :title="tt('AI Image Recognition')" :cancel-button-title="tt('Cancel')" :disabled="busy" @cancel="cancel">
            <template #toolbar>
                <v-btn v-if="!busy" :disabled="!items.length" @click="recognize">开始分析 {{ items.length }} 张</v-btn>
                <v-btn v-else @click="stop">停止分析</v-btn>
            </template>
            <template #content>
                <div @dragover.prevent @drop.prevent="onDrop">
                    <receipt-image-grid :items="items" :busy="busy" @add="choose" @remove="remove" />
                    <p class="px-4 pb-4">{{ tt('You can drag and drop, paste or click to select a receipt or transaction image') }}<br />{{ tt('Uploaded image and personal data will be sent to the large language model, please be aware of potential privacy risks.') }}</p>
                </div>
            </template>
        </one-column-dialog-layout>
    </v-dialog>
    <input ref="imageInput" type="file" hidden :accept="SUPPORTED_IMAGE_EXTENSIONS" multiple @change="onSelect" />
</template>
<script setup lang="ts">
import { ref, useTemplateRef } from 'vue';
import ReceiptImageGrid from '@/components/common/ReceiptImageGrid.vue';
import { useReceiptImageSelection, type ReceiptImageResult } from '@/lib/receiptImageSelection.ts';
import { useI18n } from '@/locales/helpers.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';
import { SUPPORTED_IMAGE_EXTENSIONS } from '@/consts/file.ts';
export type AIImageRecognitionResult = ReceiptImageResult;
const { tt } = useI18n();
const desktop = useDesktopPageStore();
const { items, busy, add, remove, clear, stop, analyze } = useReceiptImageSelection();
const showState = ref(false);
const imageInput = useTemplateRef<HTMLInputElement>('imageInput');
let resolve: ((result: ReceiptImageResult[]) => void) | undefined;
let reject: (() => void) | undefined;
function open(): Promise<ReceiptImageResult[]> { clear(); showState.value = true; return new Promise((done, canceled) => { resolve = done; reject = canceled; }); }
function choose(): void { if (!busy.value) imageInput.value?.click(); }
function onSelect(event: Event): void { const input = event.target as HTMLInputElement; add(Array.from(input.files || [])); input.value = ''; }
function onDrop(event: DragEvent): void { add(Array.from(event.dataTransfer?.files || []).filter(file => file.type.startsWith('image/'))); }
function onPaste(event: ClipboardEvent): void {
    if (busy.value) return;
    const files = Array.from(event.clipboardData?.items || []).filter(item => item.type.startsWith('image/')).map(item => item.getAsFile()).filter((file): file is File => !!file);
    if (files.length) { event.preventDefault(); add(files); }
}
async function recognize(): Promise<void> {
    try { const results = await analyze(); if (results) { showState.value = false; resolve?.(results); clear(); } }
    catch { desktop.addErrorToast('图片识别失败，可重试或删除失败图片后继续。'); }
}
function cancel(): void { if (busy.value) return; clear(); showState.value = false; reject?.(); }
defineExpose({ open });
</script>
