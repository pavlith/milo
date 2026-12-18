export interface PreferenceStorage {
    getItem(key: string): string | null;
    setItem(key: string, value: string): void;
    removeItem(key: string): void;
}

export interface WindowControls {
    minimize(): Promise<void>;
    toggleMaximize(): Promise<void>;
    close(): Promise<void>;
    observeMaximized(receive: (maximized: boolean) => void): () => void;
}

export interface NativeBack {
    subscribe(receive: () => void): () => void;
}

/** Per-host storage for ephemeral shells, with the same contract as browser/native preferences. */
export function createMemoryStorage(): PreferenceStorage {
    const values = new Map<string, string>();
    return {
        getItem: key => values.get(key) ?? null,
        setItem: (key, value) => { values.set(key, value); },
        removeItem: key => { values.delete(key); },
    };
}
