import { onMounted, onUnmounted, ref, watch } from 'vue';

import { isTransactionFromAIImageRecognitionEnabled } from '@/lib/server_settings.ts';

export interface UserAIModel {
    id: string;
    name: string;
    url: string;
    model: string;
    hasKey: boolean;
    tested: boolean;
}

export interface UserAIModelSettings {
    available: boolean;
    imageEnabled: boolean;
    selection: string;
    models: UserAIModel[];
    testFailure?: 'connection' | 'authentication' | 'unavailable' | 'rateLimit' | 'response' | 'timeout' | 'receipt';
    test?: { amount: string; time: string; description: string };
}

export interface UserAIModelUpdate {
    action: 'save' | 'test' | 'select' | 'disable' | 'default' | 'delete';
    id?: string;
    name?: string;
    url?: string;
    model?: string;
    apiKey?: string;
}

const imageEnabled = ref<boolean>();

export function setUserAIImageRecognitionEnabled(enabled?: boolean): void {
    imageEnabled.value = enabled;
}

export function isUserAIImageRecognitionEnabled(): boolean {
    return imageEnabled.value ?? isTransactionFromAIImageRecognitionEnabled();
}

export function watchUserAIImageCapability(currentOwner: () => string | undefined, load: () => Promise<boolean | undefined>): void {
    let revision = 0;

    async function refresh(clear = false): Promise<void> {
        const request = ++revision;
        if (clear) {
            setUserAIImageRecognitionEnabled();
        }
        if (!currentOwner()) {
            return;
        }
        try {
            const enabled = await load();
            if (request === revision && enabled !== undefined) {
                setUserAIImageRecognitionEnabled(enabled);
            }
        } catch {
            // Keep the last capability while the server is unavailable.
        }
    }

    function onVisibilityChange(): void {
        if (!document.hidden) {
            void refresh();
        }
    }

    watch(currentOwner, () => void refresh(true), { immediate: true });
    onMounted(() => document.addEventListener('visibilitychange', onVisibilityChange));
    onUnmounted(() => {
        revision++;
        document.removeEventListener('visibilitychange', onVisibilityChange);
    });
}
