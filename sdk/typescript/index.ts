/** Milo extension UI bridge, API version 1. Bundle this module into your HTML entrypoint. */
export const apiVersion = "1";

export interface ActionReference {
    id: string;
    args?: Record<string, string>;
}

export interface Notification {
    severity?: "info" | "success" | "warning" | "error";
    title: string;
    description?: string;
    actions?: ActionReference[];
}

export interface Surface {
    kind: "view" | "editor" | "panel" | "statusItem";
    id: string;
    theme: "light" | "dark";
    resource?: string;
}

export class BridgeError extends Error {
    readonly code: number;
    constructor(code: number, message: string) {
        super(message);
        this.code = code;
    }
}

export function connect(timeoutMS = 3000): Promise<{
    surface: Surface;
    log: (message: string, level?: "debug" | "info" | "warn" | "error") => Promise<void>;
    notify: (message: Notification) => Promise<string>;
    invoke: (reference: ActionReference) => Promise<boolean>;
    query: <T>(id: string, input: Record<string, unknown>) => Promise<T>;
    themePreference: () => Promise<"light" | "dark" | "system">;
    close: () => void;
}> {
    const nonce = document.querySelector<HTMLMetaElement>('meta[name="milo-bridge"]')?.content;
    if (!nonce || window.parent === window) return Promise.reject(new Error("Milo extension frame required"));
    const { port1: port, port2: remote } = new MessageChannel();
    const pending = new Map<number, (event?: MessageEvent) => void>();
    let connected = false;
    let closed = false;
    let next = 0;
    const close = () => {
        closed = true;
        port.close();
        for (const resolve of pending.values()) resolve();
        pending.clear();
    };
    const call = <T>(method: string, params: unknown) =>
        new Promise<T>((resolve, reject) => {
            if (closed || pending.size >= 8) {
                reject(new BridgeError(-32003, "Bridge unavailable"));
                return;
            }
            const id = ++next;
            const timer = setTimeout(() => {
                pending.delete(id);
                reject(new BridgeError(-32800, "Bridge request timed out"));
            }, timeoutMS);
            pending.set(id, (event) => {
                clearTimeout(timer);
                if (!event) reject(new BridgeError(-32003, "Bridge closed"));
                else if (event.data.error) reject(new BridgeError(event.data.error.code, event.data.error.message));
                else resolve(event.data.result as T);
            });
            port.postMessage({ id, method, params });
        });
    return new Promise((resolve, reject) => {
        const timer = setTimeout(() => {
            close();
            reject(new BridgeError(-32001, "Milo bridge did not respond"));
        }, timeoutMS);
        port.onmessage = (event) => {
            if (!connected) {
                if (event.data?.type !== "milo.connected" || event.data.version !== apiVersion) return;
                connected = true;
                clearTimeout(timer);
                resolve({
                    surface: event.data.surface,
                    log: (message, level) => call("logger.write", { message, level }),
                    notify: (message) => call("notify.publish", message),
                    invoke: (reference) => call("action.invoke", reference),
                    query: (id, input) => call("data.query", { id, input }),
                    themePreference: () => call("settings.theme", null),
                    close,
                });
                return;
            }
            const id = event.data?.id;
            const callback = pending.get(id);
            if (callback) {
                pending.delete(id);
                callback(event);
            }
        };
        // The parent receives the port only after checking our source, opaque
        // origin and per-document nonce. Replies use the private port.
        window.parent.postMessage({ type: "milo.connect", version: apiVersion, nonce }, "*", [remote]);
    });
}
