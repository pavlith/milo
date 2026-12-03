import type { Readable } from "svelte/store";
import type { SystemServices } from "./system";

export interface PreferenceStorage {
    getItem(key: string): string | null;
    setItem(key: string, value: string): void;
    removeItem(key: string): void;
}

export type ColorScheme = "light" | "dark";
export type ThemeMode = ColorScheme | "system";

export interface ThemePreferences extends Readable<ColorScheme> {
    setMode(mode: ThemeMode): void;
}

export interface DesktopLifecycle {
    requestQuit(): Promise<void>;
    connect(
        ready: (customTitlebar: boolean) => void,
        guardClose: (approve: () => Promise<void>) => Promise<boolean>
    ): () => void;
}

export interface WindowControls {
    minimize(): Promise<void>;
    toggleMaximize(): Promise<void>;
    close(): Promise<void>;
    observeMaximized(receive: (maximized: boolean) => void): () => void;
}

export interface RuntimeInfo {
    version: string;
    os: "android";
    arch: string;
    storageOK: boolean;
    storageError?: string;
}

export interface MobileDiagnostics {
    probe(signal: AbortSignal): Promise<RuntimeInfo>;
    testEvent(signal: AbortSignal): Promise<void>;
}

interface Platform {
    readonly system: SystemServices;
    readonly preferences: PreferenceStorage;
    readonly theme: ThemePreferences;
    readonly navigation: {
        readonly nativeBack: { subscribe(receive: () => void): () => void } | null;
    };
    dispose(): void;
}

export interface DesktopPlatform extends Platform {
    readonly kind: "desktop";
    readonly lifecycle: DesktopLifecycle;
    readonly window: WindowControls;
    readonly diagnostics: null;
}

export interface AndroidPlatform extends Platform {
    readonly kind: "android";
    readonly lifecycle: null;
    readonly window: null;
    readonly diagnostics: MobileDiagnostics;
}

export type AppPlatform = DesktopPlatform | AndroidPlatform;
