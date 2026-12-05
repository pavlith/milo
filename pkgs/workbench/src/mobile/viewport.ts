type VisualViewportMetrics = Pick<VisualViewport, "height" | "offsetTop" | "scale">;

/** Ignore pinch zoom; only resize the shell for unzoomed visual viewport changes. */
export function mobileViewportMetrics(layoutHeight: number, viewport?: VisualViewportMetrics | null) {
    const visible = viewport?.scale === 1 && Number.isFinite(viewport.height) && viewport.height > 0;
    const height = visible ? Math.round(viewport.height) : undefined;
    const top = visible ? Math.max(0, viewport.offsetTop) : 0;
    const obscuredBottom = height === undefined ? 0 : Math.max(0, layoutHeight - height - top);
    return { height, top, obscuredBottom, compact: (height ?? layoutHeight) < 360 };
}

/** Consume Android Back for a plugin native dialog before changing the route.
 * The dialog's cancel handler owns dismissal and may keep it open while busy.
 */
export function dismissNativeOverlay(root: Pick<ParentNode, "querySelectorAll">): boolean {
    const dialog = Array.from(root.querySelectorAll<HTMLDialogElement>("dialog.milo-native-overlay[open]")).at(-1);
    if (!dialog) return false;
    if (dialog.dispatchEvent(new Event("cancel", { cancelable: true }))) dialog.close();
    return true;
}
