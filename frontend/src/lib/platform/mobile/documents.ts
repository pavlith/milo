import type { DocumentContent, MobileNative, SelectedDocument } from "../types.ts";

export const maxDocumentBytes = 16 * 1024 * 1024;

function checkSize(size: number) {
    if (size > maxDocumentBytes) throw new RangeError("Document exceeds the 16 MiB limit");
}

function safeName(name: string) {
    return !!name.trim() && name.length <= 255 && name !== "." && name !== ".." && !/[\\/:\u0000-\u001f]/u.test(name);
}

export function checkDocumentContent({ name, bytes }: DocumentContent) {
    if (!safeName(name)) throw new TypeError("Invalid document name");
    checkSize(bytes.byteLength);
}

export function selectFile(file: File, lifetime: AbortSignal): SelectedDocument {
    checkSize(file.size);
    return {
        name: safeName(file.name) ? file.name : "document",
        mediaType: file.type || "application/octet-stream",
        size: file.size,
        async read(request) {
            const signal = AbortSignal.any([lifetime, request]);
            signal.throwIfAborted();
            const reader = file.stream().getReader();
            const abort = () => void reader.cancel(signal.reason).catch(() => {});
            signal.addEventListener("abort", abort, { once: true });
            try {
                const chunks: Uint8Array[] = [];
                let length = 0;
                for (;;) {
                    const { done, value } = await reader.read();
                    signal.throwIfAborted();
                    if (done) break;
                    length += value.byteLength;
                    checkSize(length);
                    chunks.push(value);
                }
                const bytes = new Uint8Array(length);
                let offset = 0;
                for (const chunk of chunks) {
                    bytes.set(chunk, offset);
                    offset += chunk.byteLength;
                }
                return bytes;
            } finally {
                signal.removeEventListener("abort", abort);
                void reader.cancel().catch(() => {});
                reader.releaseLock();
            }
        },
    };
}

// The pinned MainActivity implements WebChromeClient.onShowFileChooser.
// A selected File remains a WebView capability kept in this closure.
export function documentPicker(
    document: Pick<Document, "createElement" | "body">,
    lifetime: AbortSignal
): MobileNative["selectDocument"] {
    let pending = false;
    return (request) => {
        const signal = AbortSignal.any([lifetime, request]);
        return new Promise((resolve, reject) => {
            signal.throwIfAborted();
            if (pending) throw new Error("Android document picker is already open");
            const input = document.createElement("input");
            input.type = "file";
            input.hidden = true;
            pending = true;

            function finish() {
                pending = false;
                signal.removeEventListener("abort", abort);
                lifetime.removeEventListener("abort", dispose);
                input.removeEventListener("change", selected);
                input.removeEventListener("cancel", cancelled);
                input.remove();
            }
            function abort() {
                // Keep the reservation until the native picker closes. Reopening
                // early would replace the Activity's outstanding callback.
                reject(signal.reason);
            }
            function dispose() {
                abort();
                finish();
            }
            function selected() {
                const file = input.files?.[0];
                finish();
                try {
                    signal.throwIfAborted();
                    resolve(file ? selectFile(file, lifetime) : null);
                } catch (error) {
                    reject(error);
                }
            }
            function cancelled() {
                finish();
                resolve(null);
            }

            input.addEventListener("change", selected, { once: true });
            input.addEventListener("cancel", cancelled, { once: true });
            signal.addEventListener("abort", abort, { once: true });
            lifetime.addEventListener("abort", dispose, { once: true });
            try {
                document.body.append(input);
                input.click();
            } catch (error) {
                finish();
                reject(error);
            }
        });
    };
}

interface SaveWindow {
    showSaveFilePicker?: (options: { suggestedName: string }) => Promise<{
        createWritable(): Promise<{
            write(bytes: Uint8Array<ArrayBuffer>): Promise<void>;
            close(): Promise<void>;
            abort(reason?: unknown): Promise<void>;
        }>;
    }>;
}

export function documentExporter(window: SaveWindow, lifetime: AbortSignal): MobileNative["exportDocument"] {
    if (typeof window.showSaveFilePicker !== "function") return null;
    const pick = window.showSaveFilePicker.bind(window);
    return async (content, request) => {
        const signal = AbortSignal.any([lifetime, request]);
        signal.throwIfAborted();
        checkDocumentContent(content);
        const bytes = content.bytes.slice();
        const handle = await pick({ suggestedName: content.name });
        signal.throwIfAborted();
        const writer = await handle.createWritable();
        const abort = () => void writer.abort(signal.reason).catch(() => {});
        signal.addEventListener("abort", abort, { once: true });
        try {
            signal.throwIfAborted();
            await writer.write(bytes);
            signal.throwIfAborted();
            await writer.close();
            signal.throwIfAborted();
        } catch (error) {
            await writer.abort(error).catch(() => {});
            throw error;
        } finally {
            signal.removeEventListener("abort", abort);
        }
    };
}

export function documentShare(
    navigator: Pick<Navigator, "share" | "canShare">,
    lifetime: AbortSignal
): MobileNative["share"] {
    if (typeof navigator.share !== "function" || typeof navigator.canShare !== "function") return null;
    return async (value, request) => {
        const signal = AbortSignal.any([lifetime, request]);
        signal.throwIfAborted();
        let data: ShareData;
        if ("file" in value) {
            checkDocumentContent(value.file);
            const { name, bytes, mediaType } = value.file;
            data = { files: [new File([bytes], name, { type: mediaType })] };
        } else {
            if (!value.text || value.text.length > 64 * 1024) throw new RangeError("Invalid share text length");
            data = { text: value.text };
        }
        if (!navigator.canShare(data)) throw new DOMException("This content cannot be shared", "NotSupportedError");
        await navigator.share(data);
        signal.throwIfAborted();
    };
}
