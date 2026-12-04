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
