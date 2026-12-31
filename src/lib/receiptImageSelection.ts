import { ref, onBeforeUnmount } from 'vue';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { compressJpgImageByQuality } from '@/lib/ui/common.ts';
import { ImageUploadQualityType } from '@/core/image.ts';
import { KnownFileType } from '@/core/file.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import type { RecognizedTransactionResponse } from '@/models/large_language_model.ts';
export interface ReceiptImageResult { response: RecognizedTransactionResponse; imageFile: File }
export interface ReceiptImageItem {
    id: string; file: File; preview: string;
    status: 'waiting' | 'processing' | 'success' | 'error';
    result?: ReceiptImageResult;
}
export function useReceiptImageSelection() {
    const items = ref<ReceiptImageItem[]>([]);
    const busy = ref(false);
    const store = useTransactionsStore();
    let generation = 0;
    let requestId: string | undefined;
    function trace(event: string): void {
        try {
            const entries = JSON.parse(localStorage.getItem('ebk-image-queue-log') || '[]');
            entries.push({ time: new Date().toISOString(), version: 'thumbnail-grid', event, total: items.value.length, states: items.value.map(item => item.status) });
            localStorage.setItem('ebk-image-queue-log', JSON.stringify(entries.slice(-100)));
        } catch { /* Diagnostics must not interrupt recognition. */ }
    }
    function add(files: File[]): void {
        if (busy.value) return;
        for (const file of files) items.value.push({ id: generateRandomUUID(), file, preview: URL.createObjectURL(file), status: 'waiting' });
        trace('images-added');
    }
    function remove(id: string): void {
        if (busy.value) return;
        const index = items.value.findIndex(item => item.id === id);
        if (index < 0) return;
        URL.revokeObjectURL(items.value[index]!.preview);
        items.value.splice(index, 1);
        trace('image-removed');
    }
    function stop(): void {
        generation++;
        if (requestId) store.cancelRecognizeReceiptImage(requestId);
        requestId = undefined;
        for (const item of items.value) if (item.status === 'processing') item.status = 'waiting';
        busy.value = false;
        trace('stopped');
    }
    function clear(): void {
        stop();
        for (const item of items.value) URL.revokeObjectURL(item.preview);
        items.value = [];
    }
    async function analyze(): Promise<ReceiptImageResult[] | undefined> {
        if (busy.value || !items.value.length) return;
        const run = ++generation;
        busy.value = true;
        try {
            for (const item of items.value) {
                if (item.result) continue;
                item.status = 'processing';
                trace('recognition-start');
                const blob = await compressJpgImageByQuality(item.file, ImageUploadQualityType.HD720P);
                if (run !== generation) return;
                const image = KnownFileType.JPG.createFileFromBlob(blob, 'image');
                requestId = generateRandomUUID();
                const response = await store.recognizeReceiptImage({ imageFile: image, cancelableUuid: requestId });
                if (run !== generation) return;
                item.result = { response, imageFile: image };
                item.status = 'success';
                trace('recognition-success');
                requestId = undefined;
            }
            return items.value.map(item => item.result!);
        } catch (error) {
            if (run !== generation) return;
            for (const item of items.value) if (item.status === 'processing') item.status = 'error';
            trace('recognition-error');
            throw error;
        } finally {
            if (run === generation) { busy.value = false; requestId = undefined; }
        }
    }
    onBeforeUnmount(clear);
    return { items, busy, add, remove, clear, stop, analyze };
}
