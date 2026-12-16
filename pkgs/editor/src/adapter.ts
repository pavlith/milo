import { parseDocument, serializeDocument, type RichDocument } from "./document.ts";

// Engine implementations own DOM, schema checking, paste/link policy, undo
// history and destruction. The host owns storage and resource authorization.
export interface EditorOptions {
    element: HTMLElement;
    document: RichDocument;
    editable: boolean;
    signal: AbortSignal;
    onChange: (document: RichDocument) => void;
}

export interface EditorHandle {
    getDocument(): RichDocument;
    setDocument(document: RichDocument): void; // Must not emit a user change.
    setEditable(editable: boolean): void;
    focus(): void;
    destroy(): void;
}

export type EditorFactory = (options: EditorOptions) => EditorHandle | Promise<EditorHandle>;

// Bind an asynchronous engine to a caller's lifecycle. A mount which
// finishes after disposal is immediately destroyed. Only validated detached
// snapshots reach either side of the contract.
export async function connectEditor(factory: EditorFactory, options: EditorOptions): Promise<EditorHandle> {
    const { signal } = options;
    signal.throwIfAborted();
    const initial = parseDocument(serializeDocument(options.document));
    let handle: EditorHandle | undefined;
    let disposed = false;
    function dispose() {
        if (disposed) return;
        disposed = true;
        signal.removeEventListener("abort", dispose);
        handle?.destroy();
    }
    signal.addEventListener("abort", dispose, { once: true });
    try {
        handle = await factory({
            ...options,
            document: initial,
            onChange(document) {
                if (!disposed && !signal.aborted) options.onChange(parseDocument(serializeDocument(document)));
            },
        });
        if (disposed || signal.aborted) {
            handle.destroy();
            signal.throwIfAborted();
            throw new Error("Editor disposed");
        }
        const current = handle;
        function ensureActive() {
            if (disposed) throw new Error("Editor disposed");
            signal.throwIfAborted();
        }
        return {
            getDocument() {
                ensureActive();
                return parseDocument(serializeDocument(current.getDocument()));
            },
            setDocument(document) {
                ensureActive();
                current.setDocument(parseDocument(serializeDocument(document)));
            },
            setEditable(editable) { ensureActive(); current.setEditable(editable); },
            focus() { ensureActive(); current.focus(); },
            destroy: dispose,
        };
    } catch (error) {
        dispose();
        throw error;
    }
}
