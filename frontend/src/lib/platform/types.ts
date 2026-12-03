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

export interface MobileLifecycle {
    readonly visible: Readable<boolean>;
    onResume(receive: () => void): () => void;
}

export interface SelectedDocument {
    readonly name: string;
    readonly mediaType: string;
    readonly size: number;
    read(signal: AbortSignal): Promise<Uint8Array<ArrayBuffer>>;
}

export interface DocumentContent {
    name: string;
    mediaType: string;
    bytes: Uint8Array<ArrayBuffer>;
}

export interface SystemBarInsets {
    top: number;
    right: number;
    bottom: number;
    left: number;
}

export interface MobileNative {
    readonly clipboard: { writeText(text: string, signal: AbortSignal): Promise<void> } | null;
    readonly selectDocument: (signal: AbortSignal) => Promise<SelectedDocument | null>;
    readonly exportDocument: ((file: DocumentContent, signal: AbortSignal) => Promise<void>) | null;
    readonly share:
        ((value: { text: string } | { file: DocumentContent }, signal: AbortSignal) => Promise<void>) | null;
    readonly network:
        | ((signal: AbortSignal) => Promise<{
              connected: boolean;
              type: "wifi" | "cellular" | "ethernet" | "none" | "unknown";
          }>)
        | null;
    readonly notifications: null;
    readonly systemBarInsets: (signal: AbortSignal) => Promise<SystemBarInsets | null>;
    readonly setStatusBarTheme: (theme: ColorScheme, signal: AbortSignal) => Promise<void>;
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
    readonly lifecycle: MobileLifecycle | null;
    readonly native: MobileNative | null;
    readonly window: null;
    readonly diagnostics: MobileDiagnostics;
}

export type AppPlatform = DesktopPlatform | AndroidPlatform;
