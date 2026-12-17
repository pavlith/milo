// Ephemeral mailbox keyed by the editor context or dialog lifetime.
// Anchors are separate from persisted resource identity. Last request wins.
export type EditorAnchor = { id: number; value: string };
export function validEditorAnchor(value: unknown): value is string {
    return typeof value === "string" && value.length > 0 &&
        new TextEncoder().encode(value).length <= 256 && !/\p{Cc}/u.test(value);
}
export function createEditorAnchors() {
    type State = { pending?: EditorAnchor; listeners: Set<(anchor: EditorAnchor) => void> };
    const states = new WeakMap<object, State>();
    let sequence = 0;
    function state(key: object): State {
        let entry = states.get(key);
        if (!entry) {
            entry = { listeners: new Set() };
            states.set(key, entry);
        }
        return entry;
    }
    return {
        publish(key: object, value: string) {
            if (!validEditorAnchor(value)) throw Error("Invalid editor anchor");
            const entry = state(key);
            const anchor = { id: ++sequence, value };
            entry.pending = anchor;
            for (const listener of entry.listeners) listener(anchor);
        },
        subscribe(key: object, listener: (anchor: EditorAnchor) => void) {
            const entry = state(key);
            entry.listeners.add(listener);
            if (entry.pending) listener(entry.pending);
            return () => { entry.listeners.delete(listener); };
        },
        acknowledge(key: object, id: unknown) {
            const entry = states.get(key);
            if (entry?.pending && entry.pending.id === id) entry.pending = undefined;
        },
    };
}
