<template>
    <f7-sheet swipe-to-close swipe-handler=".swipe-handler" style="height:auto"
              :opened="show" @sheet:closed="onSheetClosed">
        <f7-toolbar class="toolbar-with-swipe-handler">
            <div class="swipe-handler"></div>
            <div class="left">
                <f7-link icon-f7="xmark" :class="{ 'disabled': loading || recognizing }"
                         :aria-label="tt('Cancel')"
                         @click="cancel"></f7-link>
            </div>
            <div class="right">
                <f7-button round fill icon-f7="checkmark_alt"
                           :class="{ 'disabled': loading || recognizing || !imageFile }"
                           :aria-label="tt('Confirm')"
                           @click="confirm"></f7-button>
            </div>
        </f7-toolbar>
        <f7-page-content class="no-margin-vertical no-padding-vertical">
            <f7-link @click="downloadDiagnostics">下载图片处理日志（v3）</f7-link>
            <div class="image-container display-flex justify-content-center" @click="showOpenImage">
                <img :src="imageSrc" v-if="imageSrc" />
                <span v-if="totalCount > 0" class="padding">图片 {{ completedCount + 1 }} / {{ totalCount }} · 已识别 {{ completedCount }} · v3</span>
                <div class="image-container-background display-flex justify-content-center align-items-center text-align-center padding-horizontal" v-if="!imageSrc">
                    <div class="display-inline-flex flex-direction-column" v-if="!loading">
                        <span>{{ tt('Click here to select a receipt or transaction image') }}</span>
                        <small class="margin-top-half">{{ tt('Uploaded image and personal data will be sent to the large language model, please be aware of potential privacy risks.') }}</small>
                    </div>
                    <span v-else-if="loading">{{ tt('Loading image...') }}</span>
                </div>
            </div>
        </f7-page-content>

        <input ref="imageInput" type="file" style="display: none" :accept="SUPPORTED_IMAGE_EXTENSIONS" multiple @change="openImage($event)" />
    </f7-sheet>
</template>


<script setup lang="ts">
import { ref, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, closeAllDialog } from '@/lib/ui/mobile.ts';

import { useTransactionsStore } from '@/stores/transaction.ts';

import { ImageUploadQualityType } from '@/core/image.ts';
import { KnownFileType } from '@/core/file.ts';
import { SUPPORTED_IMAGE_EXTENSIONS } from '@/consts/file.ts';

import type { RecognizedTransactionResponse } from '@/models/large_language_model.ts';

import { generateRandomUUID } from '@/lib/misc.ts';
import { compressJpgImageByQuality } from '@/lib/ui/common.ts';
import logger from '@/lib/logger.ts';

export interface AIImageRecognitionResult {
    response: RecognizedTransactionResponse;
    imageFile: File;
}

defineProps<{
    show: boolean;
}>();

const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'recognition:change', value: AIImageRecognitionResult): void;
}>();

const { tt } = useI18n();
const { showCancelableLoading, showToast } = useI18nUIComponents();

const transactionsStore = useTransactionsStore();

const imageInput = useTemplateRef<HTMLInputElement>('imageInput');

const pendingImages: File[] = [];
const selectedCount = ref(0);
const completedCount = ref(0);
const totalCount = ref(0);
let awaitingReturn = false;
let pendingResult: AIImageRecognitionResult | undefined;
let loadRevision = 0;

function trace(event: string): void {
    const entry = { time: new Date().toISOString(), version: 'image-queue-v3', event,
        total: totalCount.value, completed: completedCount.value, pending: pendingImages.length,
        loading: loading.value, recognizing: recognizing.value, awaitingReturn };
    logger.info('Image recognition queue', entry);
    try {
        const entries = JSON.parse(localStorage.getItem('ebk-image-queue-log') || '[]');
        entries.push(entry);
        localStorage.setItem('ebk-image-queue-log', JSON.stringify(entries.slice(-100)));
    } catch { /* Diagnostics must not interrupt recognition. */ }
}

const loading = ref<boolean>(false);
const recognizing = ref<boolean>(false);
const cancelRecognizingUuid = ref<string | undefined>(undefined);
const imageFile = ref<File | null>(null);
const imageSrc = ref<string | undefined>(undefined);

function loadImage(image: Blob): void {
    const revision = ++loadRevision;
    trace('load-start');
    loading.value = true;
    imageFile.value = null;
    imageSrc.value = undefined;

    compressJpgImageByQuality(image, ImageUploadQualityType.HD720P).then(blob => {
        if (revision !== loadRevision) return;
        trace('load-success');
        imageFile.value = KnownFileType.JPG.createFileFromBlob(blob, "image");
        imageSrc.value = URL.createObjectURL(blob);
        loading.value = false;
    }).catch(error => {
        imageFile.value = null;
        imageSrc.value = undefined;
        loading.value = false;
        trace('load-error');
        logger.error('failed to compress image', error);
        showToast('Unable to load image');
    });
}

function downloadDiagnostics(): void {
    const blob = new Blob([localStorage.getItem('ebk-image-queue-log') || '[]'], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = 'image-queue-log.json';
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 10000);
}

function showOpenImage(): void {
    if (loading.value || recognizing.value) {
        return;
    }

    imageInput.value?.click();
}

function openImage(event: Event): void {
    if (!event || !event.target) {
        return;
    }

    const el = event.target as HTMLInputElement;

    if (!el.files || !el.files.length || !el.files[0]) {
        return;
    }

    const images = Array.from(el.files);
    pendingImages.splice(0, pendingImages.length, ...images);
    selectedCount.value = pendingImages.length;
    completedCount.value = 0;
    totalCount.value = images.length;
    awaitingReturn = false;
    trace('selected');
    emit('update:show', true);
    const image = images[0]!;

    el.value = '';

    loadImage(image);
}

function confirm(): void {
    if (loading.value || recognizing.value || !imageFile.value) {
        return;
    }

    const currentImageFile = imageFile.value;
    trace('recognition-start');
    cancelRecognizingUuid.value = generateRandomUUID();
    recognizing.value = true;
    showCancelableLoading('Recognizing', 'AI can make mistakes. Check important info.', 'Cancel Recognition', cancelRecognize);

    transactionsStore.recognizeReceiptImage({
        imageFile: imageFile.value,
        cancelableUuid: cancelRecognizingUuid.value
    }).then(response => {
        pendingImages.shift();
        completedCount.value++;
        selectedCount.value = pendingImages.length;
        awaitingReturn = true;
        trace('recognition-success');
        recognizing.value = false;
        cancelRecognizingUuid.value = undefined;
        closeAllDialog();
        pendingResult = { response, imageFile: currentImageFile };
        emit('update:show', false);
    }).catch(error => {
        trace('recognition-error');
        if (error.canceled) {
            return;
        }

        recognizing.value = false;
        cancelRecognizingUuid.value = undefined;
        closeAllDialog();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function cancelRecognize(): void {
    if (!cancelRecognizingUuid.value) {
        return;
    }

    transactionsStore.cancelRecognizeReceiptImage(cancelRecognizingUuid.value);
    recognizing.value = false;
    cancelRecognizingUuid.value = undefined;
    closeAllDialog();

    showToast('User Canceled');
}

function cancel(): void {
    trace('cancel');
    awaitingReturn = false;
    pendingImages.length = 0;
    selectedCount.value = 0;
    close();
}

function close(): void {
    emit('update:show', false);
    loading.value = false;
    recognizing.value = false;
    cancelRecognizingUuid.value = undefined;
    imageFile.value = null;
    imageSrc.value = undefined;
}

function onSheetClosed(): void {
    trace('sheet-closed');
    if (!awaitingReturn) {
        cancel();
        return;
    }
    close();
    if (pendingResult) {
        const result = pendingResult;
        pendingResult = undefined;
        emit('recognition:change', result);
    }
}

function openPicker(): void {
    emit('update:show', true);
    showOpenImage();
}

function resumePending(): void {
    trace('page-return');
    if (!awaitingReturn || loading.value || recognizing.value) return;
    awaitingReturn = false;
    const image = pendingImages[0];
    selectedCount.value = pendingImages.length;
    if (image) {
        emit('update:show', true);
        loadImage(image);
    }
}

defineExpose({ loadImage, openPicker, resumePending });
</script>

<style>
.image-container {
    --ebk-ai-image-recognition-height: 310px;
    height: var(--ebk-ai-image-recognition-height);
    border: 1px solid var(--f7-page-master-border-color);

    > img {
        height: var(--ebk-ai-image-recognition-height);
    }

    @media (min-height: 630px) {
        --ebk-ai-image-recognition-height: 525px;
    }
}

.image-container-background {
    width: 100%;
    height: 100%;

    > div {
        font-size: var(--f7-input-font-size);
    }
}
</style>
