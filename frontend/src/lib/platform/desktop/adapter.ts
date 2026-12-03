import type { SystemServices } from "../system.ts";
import { createPlatformResources, type PlatformEnvironment } from "../environment.ts";
import type { DesktopPlatform, WindowControls } from "../types.ts";

export interface DesktopHost {
    quit(): Promise<void>;
    closeProtocol(): Promise<{
        ready(): Promise<void>;
        resolve(request: number, approved: boolean): Promise<void>;
    }>;
    customTitlebar(): boolean;
    onClose(receive: (request: number) => void): () => void;
    window: Omit<WindowControls, "observeMaximized"> & {
        isMaximized(): Promise<boolean>;
        onMaximized(receive: (maximized: boolean) => void): () => void;
    };
}

export function createDesktopAdapter(environment: PlatformEnvironment, host: DesktopHost, system: SystemServices): DesktopPlatform {
    const { signal, preferences, theme, dispose } = createPlatformResources(environment);

    // Watching a native source ends on either component cleanup or adapter disposal.
    function scope() {
        const controller = new AbortController();
        const stop = () => controller.abort();
        if (signal.aborted) stop();
        else signal.addEventListener("abort", stop, { once: true });
        controller.signal.addEventListener("abort", () => signal.removeEventListener("abort", stop), { once: true });
        return { signal: controller.signal, stop };
    }

    async function windowOperation(operation: () => Promise<void>) {
        signal.throwIfAborted();
        await operation();
    }

    return {
        kind: "desktop",
        system,
        preferences,
        theme,
        dispose,
        diagnostics: null,
        navigation: { nativeBack: null },
        lifecycle: {
            requestQuit: () => windowOperation(host.quit),
            connect(ready, guardClose) {
                const connection = scope();
                const report = (error: unknown) => {
                    if (!connection.signal.aborted)
                        console.error("Could not connect the workbench to the desktop host", error);
                };
                let pending: number | undefined;
                if (connection.signal.aborted) return connection.stop;
                void host
                    .closeProtocol()
                    .then(async (protocol) => {
                        if (connection.signal.aborted) return;
                        const unsubscribe = host.onClose((request) => {
                            if (connection.signal.aborted || pending === request) return;
                            pending = request;
                            const resolve = async (approved: boolean) => {
                                connection.signal.throwIfAborted();
                                await protocol.resolve(request, approved);
                            };
                            void guardClose(() => resolve(true))
                                .then((approved) => (approved ? undefined : resolve(false)))
                                .catch(async (error: unknown) => {
                                    if (connection.signal.aborted) return;
                                    report(error);
                                    await resolve(false).catch(report);
                                })
                                .finally(() => {
                                    if (pending === request) pending = undefined;
                                });
                        });
                        connection.signal.addEventListener("abort", unsubscribe, { once: true });
                        await protocol.ready();
                        if (!connection.signal.aborted) ready(host.customTitlebar());
                    })
                    .catch(report);
                return connection.stop;
            },
        },
        window: {
            minimize: () => windowOperation(host.window.minimize),
            toggleMaximize: () => windowOperation(host.window.toggleMaximize),
            close: () => windowOperation(host.window.close),
            observeMaximized(receive) {
                const observation = scope();
                if (observation.signal.aborted) return observation.stop;
                let observed = false;
                const unsubscribe = host.window.onMaximized((value) => {
                    if (observation.signal.aborted) return;
                    observed = true;
                    receive(value);
                });
                observation.signal.addEventListener("abort", unsubscribe, { once: true });
                void host.window
                    .isMaximized()
                    .then((value) => {
                        if (!observation.signal.aborted && !observed) receive(value);
                    })
                    .catch((error: unknown) => {
                        if (!observation.signal.aborted) console.error("Could not read the window state", error);
                    });
                return observation.stop;
            },
        },
    };
}
