import type { TransactionCreateRequest } from '@/models/transaction.ts';

export interface OfflineChoice {
    id: string;
    name: string;
}

export interface OfflineOptions {
    accounts: OfflineChoice[];
    categories: Record<number, OfflineChoice[]>;
    tags: OfflineChoice[];
}

export interface OfflineDraft {
    owner: string;
    id: string;
    transaction: TransactionCreateRequest;
    picture?: File;
}

type OfflineStore = 'drafts' | 'options';

async function useStore<T>(name: OfflineStore, mode: IDBTransactionMode, operation: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
    const database = await new Promise<IDBDatabase>((resolve, reject) => {
        const request = indexedDB.open('ezbookkeeping-offline-transactions', 1);
        request.onupgradeneeded = () => {
            request.result.createObjectStore('drafts', { keyPath: ['owner', 'id'] }).createIndex('owner', 'owner');
            request.result.createObjectStore('options');
        };
        request.onsuccess = () => resolve(request.result);
        request.onerror = () => reject(request.error);
        request.onblocked = () => reject(new Error('Offline database upgrade is blocked'));
    });

    try {
        return await new Promise<T>((resolve, reject) => {
            const transaction = database.transaction(name, mode);
            const request = operation(transaction.objectStore(name));
            transaction.oncomplete = () => resolve(request.result);
            transaction.onabort = () => reject(transaction.error ?? request.error ?? new Error('Offline storage operation aborted'));
        });
    } finally {
        database.close();
    }
}

export function listOfflineDrafts(owner: string): Promise<OfflineDraft[]> {
    return useStore('drafts', 'readonly', store => store.index('owner').getAll(owner));
}

export async function storeOfflineDraft(draft: OfflineDraft): Promise<void> {
    await useStore('drafts', 'readwrite', store => store.put(draft));
}

export async function removeOfflineDraft(owner: string, id: string): Promise<void> {
    await useStore('drafts', 'readwrite', store => store.delete([owner, id]));
}

export function getOfflineOptions(owner: string): Promise<OfflineOptions | undefined> {
    return useStore('options', 'readonly', store => store.get(owner));
}

export async function cacheOfflineOptions(owner: string, options: OfflineOptions): Promise<void> {
    await useStore('options', 'readwrite', store => store.put(options, owner));
}
