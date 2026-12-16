import { get, readonly, writable } from "svelte/store";
import type { ContextReceipt } from "./context-receipt";
import type { Message, Mode, Plan, ProviderSelection } from "./protocol";
import type { ToolResult } from "./tools";

export type ChatSnapshot = {
    messages: Message[];
    provider?: ProviderSelection;
    mode: Mode;
    prompt: string;
    audit: Record<number, { title: string; detail: string }>;
    outcomes: Record<number, ToolResult>;
    receipts: Record<number, ContextReceipt>;
    plans: Record<number, Plan>;
    interrupted: Record<number, string>;
    feedback: string;
    failure: string;
};

export function createChatHistory() {
    const entries = writable<readonly { id: string; title: string; updatedAt: number; snapshot: ChatSnapshot }[]>([]);
    const current = writable<string | undefined>();
    function save(id: string, snapshot: ChatSnapshot) {
        const first = snapshot.messages.find(({ role }) => role === "user")?.content;
        const title = (first || snapshot.prompt).trim().replace(/\s+/g, " ").slice(0, 120);
        entries.update(items => {
            if (!title) return items.filter(item => item.id !== id);
            const previous = items.find(item => item.id === id);
            // Navigating away without editing must not reorder recent conversations.
            if (previous && JSON.stringify(previous.snapshot) === JSON.stringify(snapshot)) return items;
            const next = { id, title, updatedAt: Date.now(), snapshot };
            return [next, ...items.filter(item => item.id !== id)];
        });
    }
    return {
        entries: readonly(entries),
        current: readonly(current),
        setCurrent: (id: string) => current.set(id),
        read: (id: string) => get(entries).find(item => item.id === id)?.snapshot,
        save,
    };
}

// Conversation data stays in memory; no credentials, approvals, or messages
// are written to preferences or a persistent browser store.
export const chatHistory = createChatHistory();

// The Workbench header and mounted assistant share this presentation state.
export const historyVisible = writable(true);
