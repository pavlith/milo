/** Move focus, not selection, through the visible sidebar rows. */
export function sidebarKeyboard(root: HTMLElement) {
    function keydown(event: KeyboardEvent) {
        const node = event.target;
        if (event.defaultPrevented || !(node instanceof HTMLButtonElement) ||
            !node.matches(".navigation-item") || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
        const rows = [...root.querySelectorAll<HTMLButtonElement>(".navigation-item")]
            .filter(row => !row.disabled && row.getClientRects().length > 0);
        const index = rows.indexOf(node);
        if (index < 0) return;
        let target: HTMLButtonElement | undefined;
        switch (event.key) {
            case "ArrowDown": target = rows[index + 1]; break;
            case "ArrowUp": target = rows[index - 1]; break;
            case "Home": target = rows[0]; break;
            case "End": target = rows.at(-1); break;
            case "ArrowRight": {
                if (node.dataset.treeNode) return;
                const expanded = node.getAttribute("aria-expanded");
                if (expanded === "false") node.click();
                else if (expanded === "true") {
                    const branch = document.getElementById(node.getAttribute("aria-controls") ?? "");
                    target = rows.find(row => branch?.contains(row));
                } else return;
                break;
            }
            case "ArrowLeft": {
                if (!node.dataset.treeNode && node.getAttribute("aria-expanded") === "true") node.click();
                else {
                    const branch = node.closest<HTMLElement>(".nested, [data-tree-branch]");
                    if (!branch?.id) return;
                    target = rows.find(row => row.getAttribute("aria-controls") === branch.id || row.dataset.treeNode === branch.id);
                }
                break;
            }
            default: return;
        }
        event.preventDefault();
        target?.focus();
    }
    root.addEventListener("keydown", keydown);
    return { destroy: () => root.removeEventListener("keydown", keydown) };
}
