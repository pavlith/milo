import { createPlatformResources, type PlatformEnvironment } from "../environment.ts";
import type { SystemServices } from "../system.ts";
import type { AndroidPlatform, MobileLifecycle, MobileNative, RuntimeInfo } from "../types.ts";

interface DiagnosticHost {
    probe(signal: AbortSignal): PromiseLike<unknown>;
    emitProbe(nonce: string, signal: AbortSignal): PromiseLike<unknown>;
    onProbe(receive: (data: unknown) => void): () => void;
    nonce(): string;
}

function readRuntimeInfo(response: unknown): RuntimeInfo {
    if (typeof response === "object" && response !== null) {
        const { version, os, arch, storageOK, storageError } = response as Partial<RuntimeInfo>;
        if (
            os === "android" &&
            typeof version === "string" &&
            typeof arch === "string" &&
            typeof storageOK === "boolean" &&
            (storageError === undefined || typeof storageError === "string")
        ) {
            return { version, os, arch, storageOK, storageError };
        }
    }
    throw new Error("Unexpected native runtime response");
}

export function createAndroidAdapter(
    environment: PlatformEnvironment,
    host: DiagnosticHost,
    timeoutMS = 8000,
    system: SystemServices,
    capabilities?: (signal: AbortSignal) => { lifecycle: MobileLifecycle; native: MobileNative }
): AndroidPlatform {
    const { signal, preferences, theme, dispose } = createPlatformResources(environment);

    async function run<T>(
        request: AbortSignal,
        timeoutMessage: string,
        operation: (signal: AbortSignal) => Promise<T>
    ): Promise<T> {
        const deadline = new AbortController();
        const operationSignal = AbortSignal.any([signal, request, deadline.signal]);
        operationSignal.throwIfAborted();
        const timeout = setTimeout(() => deadline.abort(new DOMException(timeoutMessage, "TimeoutError")), timeoutMS);
        let abort!: () => void;
        const cancelled = new Promise<never>((_resolve, reject) => {
            abort = () => reject(operationSignal.reason);
            operationSignal.addEventListener("abort", abort, { once: true });
        });
        try {
            const result = await Promise.race([cancelled, operation(operationSignal)]);
            operationSignal.throwIfAborted();
            return result;
        } catch (error) {
            operationSignal.throwIfAborted();
            throw error;
        } finally {
            clearTimeout(timeout);
            operationSignal.removeEventListener("abort", abort);
            deadline.abort();
        }
    }

    const available = capabilities?.(signal);
    return {
        kind: "android",
        system,
        lifecycle: available?.lifecycle ?? null,
        native: available?.native ?? null,
        window: null,
        navigation: { nativeBack: null },
        preferences,
        theme,
        dispose,
        diagnostics: {
            probe: (request) =>
                run(request, "Go response timed out", async (signal) => readRuntimeInfo(await host.probe(signal))),
            async testEvent(request) {
                let off: (() => void) | undefined;
                try {
                    await run(request, "No matching Go event received", async (signal) => {
                        const nonce = host.nonce();
                        const received = new Promise<void>((resolve) => {
                            off = host.onProbe((data) => {
                                if (data === nonce) resolve();
                            });
                        });
                        // Go may emit before the binding call resolves.
                        await Promise.all([
                            received,
                            Promise.resolve().then(() => {
                                signal.throwIfAborted();
                                return host.emitProbe(nonce, signal);
                            }),
                        ]);
                    });
                } finally {
                    off?.();
                }
            },
        },
    };
}
