/** Visual tab order, independent of the Ctrl+Tab recent-editor history. */
export function tabNavigationTarget(
    ids: readonly string[],
    current: string,
    event: Pick<KeyboardEvent, "key" | "ctrlKey" | "altKey" | "shiftKey" | "metaKey" | "isComposing" | "defaultPrevented">,
    rtl = false
): string | undefined {
    if (event.defaultPrevented || event.isComposing || event.ctrlKey || event.altKey || event.shiftKey || event.metaKey) return;
    const index = ids.indexOf(current);
    if (index < 0) return;
    if (event.key === "Home") return ids[0];
    if (event.key === "End") return ids.at(-1);
    const step = event.key === "ArrowRight" ? 1 : event.key === "ArrowLeft" ? -1 : 0;
    if (!step) return;
    return ids[(index + (rtl ? -step : step) + ids.length) % ids.length];
}
