/** Preserve registry order and keep text-only actions in the overflow menu. */
export function splitHeaderActions<T extends { icon?: unknown }>(items: readonly T[], width: number) {
    const inline = width >= 960 ? items.filter((item) => item.icon).slice(0, 2) : [];
    const overflow = items.filter((item) => !inline.includes(item));
    return { inline, overflow };
}

/** Reserve the larger side on both sides so the command center stays centered. */
export function commandCenterWidth(header: number, left: number, right: number) {
    // Two 8px outer paddings and two 8px grid gaps; keep both controls usable
    // even during an initial measurement or below the native minimum width.
    return Math.max(76, Math.min(460, Math.floor(header - 32 - 2 * Math.max(left, right))));
}
