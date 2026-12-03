export function verifiedClipboard(
    clipboard: { SetText(text: string): Promise<void>; Text(): Promise<string> },
    lifetime: AbortSignal
) {
    return {
        async writeText(text: string, request: AbortSignal) {
            const signal = AbortSignal.any([lifetime, request]);
            signal.throwIfAborted();
            if (!text || text.includes("\0") || new TextEncoder().encode(text).byteLength > 256 * 1024) {
                throw new RangeError("Invalid clipboard text length");
            }
            // Wails' Android setter returns void even if ClipboardManager
            // rejects the write. Verify while the Workbench has input focus.
            await clipboard.SetText(text);
            signal.throwIfAborted();
            if ((await clipboard.Text()) !== text) throw new Error("Android clipboard write was not confirmed");
            signal.throwIfAborted();
        },
    };
}
