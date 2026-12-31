<template>
    <v-dialog width="800" :persistent="loading || recognizing || !!imageFile" v-model="showState" @paste="onPaste">
        <one-column-dialog-layout content-class="pa-0" content-style="height: 500px"
                                  :disabled="loading || recognizing" :loading="loading || recognizing"
                                  :title="tt('AI Image Recognition')"
                                  :cancel-button-title="tt('Cancel')"
                                  @cancel="cancel">
            <template #toolbar>
                <span v-if="batchFiles.length" class="mx-2">已分析 {{ batchResults.length }} / {{ batchFiles.length }} 张，完成后统一表格复核；中断后可再次点击识别继续</span>
                <v-btn class="mx-2" density="comfortable" variant="outlined"
                       :disabled="loading || recognizing || !imageFile" @click="recognize"
                       v-if="!recognizing">{{ tt('Recognize') }}
                </v-btn>
                <v-btn class="mx-2" density="comfortable" variant="outlined"
                       :disabled="loading"
                       @click="cancelRecognize" v-if="recognizing && cancelRecognizingUuid">{{ tt('Cancel Recognition') }}</v-btn>
            </template>

            <template #content>
                <div class="w-100 h-100 border position-relative"
                     @dragenter.prevent="onDragEnter"
                     @dragover.prevent
                     @dragleave.prevent="onDragLeave"
                     @drop.prevent="onDrop">
                    <div class="d-flex w-100 h-100 justify-center align-center justify-content-center text-center px-4"
                         :class="{ 'dropzone': true, 'dropzone-dark': isDarkMode, 'dropzone-blurry-bg': loading || isDragOver || recognizing, 'dropzone-dragover': isDragOver }">
                        <div class="d-inline-flex flex-column" v-if="!loading && !imageFile && !isDragOver">
                            <span class="text-title-medium font-weight-bold pa-2">{{ tt('You can drag and drop, paste or click to select a receipt or transaction image') }}</span>
                            <span class="text-body-large pa-2">{{ tt('Uploaded image and personal data will be sent to the large language model, please be aware of potential privacy risks.') }}</span>
                        </div>
                        <span class="text-title-medium font-weight-bold pa-2" v-else-if="!loading && isDragOver">{{ tt('Release to load image') }}</span>
                        <span class="text-title-medium font-weight-bold pa-2" v-else-if="loading">{{ tt('Loading image...') }}</span>
                        <span class="text-title-medium font-weight-bold pa-2" v-else-if="recognizing">{{ tt('AI can make mistakes. Check important info.') }}</span>
                    </div>
                    <v-img :class="{ 'cursor-pointer': !loading && !recognizing && !isDragOver, 'h-100': true }"
                           :src="imageSrc" @click="showOpenImageDialog">
                        <template #placeholder>
                            <div :class="{ 'w-100 h-100': true, 'bg-grey-200': !isDarkMode, 'bg-grey-50': isDarkMode }"></div>
                        </template>
                    </v-img>
                </div>
            </template>

        </one-column-dialog-layout>
    </v-dialog>

    <input ref="imageInput" type="file" style="display: none" :accept="SUPPORTED_IMAGE_EXTENSIONS" multiple @change="openImage($event)" />
</template>

<script setup lang="ts">
import { ref, computed, useTemplateRef } from 'vue';
import { useTheme } from 'vuetify';

import { useI18n } from '@/locales/helpers.ts';

import { useTransactionsStore } from '@/stores/transaction.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { ImageUploadQualityType } from '@/core/image.ts';
import { KnownFileType } from '@/core/file.ts';
import { ThemeType } from '@/core/theme.ts';
import { SUPPORTED_IMAGE_EXTENSIONS } from '@/consts/file.ts';

import type { RecognizedTransactionResponse } from '@/models/large_language_model.ts';

export interface AIImageRecognitionResult {
    response: RecognizedTransactionResponse;
    imageFile: File;
}

import { generateRandomUUID } from '@/lib/misc.ts';
import { compressJpgImageByQuality } from '@/lib/ui/common.ts';
import logger from '@/lib/logger.ts';

const theme = useTheme();

const { tt } = useI18n();

const transactionsStore = useTransactionsStore();
const desktopPageStore = useDesktopPageStore();

const imageInput = useTemplateRef<HTMLInputElement>('imageInput');

let resolveFunc: ((result: AIImageRecognitionResult[]) => void) | null = null;
let rejectFunc: ((reason?: unknown) => void) | null = null;

const batchFiles = ref<File[]>([]);
const batchResults = ref<AIImageRecognitionResult[]>([]);
let runId = 0;

function selectImages(files: File[]): void {
    if (loading.value || recognizing.value || !files.length) return;
    batchFiles.value = files;
    batchResults.value = [];
    loadImage(files[0]!);
}

const showState = ref<boolean>(false);
const loading = ref<boolean>(false);
const recognizing = ref<boolean>(false);
const cancelRecognizingUuid = ref<string | undefined>(undefined);
const imageFile = ref<File | null>(null);
const imageSrc = ref<string | undefined>(undefined);
const isDragOver = ref<boolean>(false);

const isDarkMode = computed<boolean>(() => theme.global.name.value === ThemeType.Dark);

function loadImage(file: File): void {
    loading.value = true;
    imageFile.value = null;
    imageSrc.value = undefined;

    compressJpgImageByQuality(file, ImageUploadQualityType.HD720P).then(blob => {
        imageFile.value = KnownFileType.JPG.createFileFromBlob(blob, "image");
        imageSrc.value = URL.createObjectURL(blob);
        loading.value = false;
    }).catch(error => {
        imageFile.value = null;
        imageSrc.value = undefined;
        loading.value = false;
        logger.error('failed to compress image', error);
        desktopPageStore.addErrorToast('Unable to load image');
    });
}

function open(): Promise<AIImageRecognitionResult[]> {
    batchFiles.value = [];
    batchResults.value = [];
    runId++;
    showState.value = true;
    loading.value = false;
    recognizing.value = false;
    cancelRecognizingUuid.value = undefined;
    imageFile.value = null;
    imageSrc.value = undefined;

    return new Promise((resolve, reject) => {
        resolveFunc = resolve;
        rejectFunc = reject;
    });
}

function showOpenImageDialog(): void {
    if (loading.value || recognizing.value || isDragOver.value) {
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

    el.value = '';

    selectImages(images);
}

async function recognize(): Promise<void> {
    if (loading.value || recognizing.value || !batchFiles.value.length) return;
    const currentRun = ++runId;
    recognizing.value = true;
    try {
        while (batchResults.value.length < batchFiles.value.length) {
            const file = batchFiles.value[batchResults.value.length]!;
            const blob = await compressJpgImageByQuality(file, ImageUploadQualityType.HD720P);
            if (currentRun !== runId) return;
            const image = KnownFileType.JPG.createFileFromBlob(blob, 'image');
            imageFile.value = image;
            if (imageSrc.value) URL.revokeObjectURL(imageSrc.value);
            imageSrc.value = URL.createObjectURL(blob);
            cancelRecognizingUuid.value = generateRandomUUID();
            const response = await transactionsStore.recognizeReceiptImage({
                imageFile: image,
                cancelableUuid: cancelRecognizingUuid.value
            });
            if (currentRun !== runId) return;
            batchResults.value.push({ response, imageFile: image });
            logger.info('Desktop image batch progress', { completed: batchResults.value.length, total: batchFiles.value.length });
        }
        resolveFunc?.([...batchResults.value]);
        showState.value = false;
    } catch (error) {
        if (currentRun !== runId) return;
        logger.error('Desktop image batch interrupted', { completed: batchResults.value.length, total: batchFiles.value.length });
        desktopPageStore.addErrorToast(error instanceof Error ? error.message : typeof error === 'string' ? error : tt('Unable to recognize image'));
    } finally {
        if (currentRun === runId) {
            recognizing.value = false;
            cancelRecognizingUuid.value = undefined;
        }
    }
}

function cancelRecognize(): void {
    runId++;
    if (cancelRecognizingUuid.value) transactionsStore.cancelRecognizeReceiptImage(cancelRecognizingUuid.value);
    recognizing.value = false;
    cancelRecognizingUuid.value = undefined;

    desktopPageStore.addToast('User Canceled');
}

function cancel(): void {
    runId++;
    batchFiles.value = [];
    batchResults.value = [];
    rejectFunc?.();
    showState.value = false;
    loading.value = false;
    recognizing.value = false;
    cancelRecognizingUuid.value = undefined;
    imageFile.value = null;
    imageSrc.value = undefined;
}

function onDragEnter(): void {
    if (loading.value || recognizing.value) {
        return;
    }

    isDragOver.value = true;
}

function onDragLeave(): void {
    isDragOver.value = false;
}

function onDrop(event: DragEvent): void {
    if (loading.value || recognizing.value) {
        return;
    }

    isDragOver.value = false;

    if (event.dataTransfer && event.dataTransfer.files && event.dataTransfer.files.length && event.dataTransfer.files[0]) {
        selectImages(Array.from(event.dataTransfer.files).filter(file => file.type.startsWith('image/')));
    }
}

function onPaste(event: ClipboardEvent) {
    if (!event.clipboardData) {
        event.preventDefault();
        return;
    }

    if (loading.value || recognizing.value) return;
    const files = Array.from(event.clipboardData.items)
        .filter(item => item.type.startsWith('image/'))
        .map(item => item.getAsFile()).filter((file): file is File => !!file);
    if (files.length) {
        selectImages(files);
        event.preventDefault();
    }
}

defineExpose({
    open
});
</script>
