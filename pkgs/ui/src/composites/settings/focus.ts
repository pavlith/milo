/** Wait for lazy page content, then stop observing so later writes never steal focus. */
export function focusSetting(root: HTMLElement, id: string, group?: string) {
    const find = (key: string) => root.querySelector<HTMLElement>(
        `[data-setting="${CSS.escape(key)}"]`
    );
    function focus() {
        const row = find(id) ?? (group && find(group));
        if (!row) return false;
        const target = row.querySelector<HTMLElement>(
            'input:not([type=hidden], [hidden]):enabled, select:enabled, textarea:enabled, button:enabled, h2[tabindex]'
        );
        if (!target) row.tabIndex = -1;
        (target ?? row).focus({ preventScroll: true });
        (target ?? row).scrollIntoView({ block: "nearest" });
        return true;
    }
    if (focus()) return;
    const observer = new MutationObserver(() => { if (focus()) observer.disconnect(); });
    observer.observe(root, { subtree: true, childList: true });
    return () => observer.disconnect();
}
