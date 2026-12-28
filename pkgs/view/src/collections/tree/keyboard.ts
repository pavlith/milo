/** Arrow navigation for nested TreeView rows. The caller owns disclosure and activation. */
export function treeKeyboard(root: HTMLElement, vertical = true) {
    function keydown(event: KeyboardEvent) {
        const node = event.target;
        if (event.defaultPrevented || !(node instanceof HTMLButtonElement) || !node.matches("[data-tree-node]") ||
            event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;

        const rows = [...root.querySelectorAll<HTMLButtonElement>("[data-tree-node]")]
            .filter((row) => row.getClientRects().length > 0 && !row.disabled);
        const index = rows.indexOf(node);
        if (index < 0) return;
        let target: HTMLButtonElement | undefined;
        if (!vertical && ["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
        switch (event.key) {
            case "ArrowDown": target = rows[index + 1]; break;
            case "ArrowUp": target = rows[index - 1]; break;
            case "Home": target = rows[0]; break;
            case "End": target = rows.at(-1); break;
            case "ArrowRight":
            case "ArrowLeft": {
                const controls = node.getAttribute("data-tree-node");
                const branch = controls ? Array.from(root.querySelectorAll<HTMLElement>("[data-tree-branch]")).find(branch => branch.id === controls) : null;
                const wasOpen = !!branch && !branch.hidden;
                const toggle = node.parentElement?.querySelector<HTMLButtonElement>("[data-tree-toggle]");
                if (event.key === "ArrowRight") {
                    if (branch && !branch.hidden) target = rows.find((row) => branch.contains(row));
                    else if (branch) toggle?.click();
                } else if (branch && !branch.hidden) {
                    toggle?.click();
                } else {
                    const parent = node.closest<HTMLElement>("[data-tree-branch]");
                    if (parent) target = rows.find((row) => row.dataset.treeNode === parent.id);
                }
                if (event.key === "ArrowLeft" && !wasOpen && !target) return;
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
