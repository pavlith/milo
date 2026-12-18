/** Navigate toolbar actions without stealing editing keys or nested widget navigation. */
export function navigateToolbar(event: KeyboardEvent, orientation: "horizontal" | "vertical") {
    if (event.defaultPrevented || event.isComposing || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey)
        return;
    const root = event.currentTarget;
    const target = event.target;
    if (
        !(root instanceof HTMLElement) ||
        !(target instanceof HTMLElement) ||
        target.closest('[role="toolbar"]') !== root ||
        target.closest(
            'input,textarea,select,[contenteditable="true"],[role="textbox"],[role="combobox"],[role="slider"],[role="spinbutton"]',
        )
    )
        return;
    const previous = orientation === "vertical" ? "ArrowUp" : "ArrowLeft";
    const next = orientation === "vertical" ? "ArrowDown" : "ArrowRight";
    if (![previous, next, "Home", "End"].includes(event.key)) return;
    const items = [...root.querySelectorAll<HTMLElement>('button,a[href],[tabindex="0"]')].filter(
        (item) =>
            item.closest('[role="toolbar"]') === root &&
            !item.matches(':disabled,[aria-disabled="true"],[tabindex="-1"]') &&
            !item.closest("[hidden],[inert]") &&
            item.getClientRects().length > 0,
    );
    const current = items.indexOf(target);
    if (current < 0 || !items.length) return;
    const index =
        event.key === "Home"
            ? 0
            : event.key === "End"
              ? items.length - 1
              : (current + items.length + (event.key === previous ? -1 : 1)) % items.length;
    event.preventDefault();
    items[index]?.focus();
}
