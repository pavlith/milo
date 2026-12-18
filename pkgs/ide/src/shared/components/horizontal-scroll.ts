export function horizontalScroll(node: HTMLElement) {
    const wheel = (event: WheelEvent) => {
        if (event.ctrlKey || event.metaKey || event.deltaX || !event.deltaY || node.scrollWidth <= node.clientWidth) {
            return;
        }
        const delta = event.deltaY * (event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? node.clientWidth : 1);
        const before = node.scrollLeft;
        node.scrollLeft += delta;
        if (node.scrollLeft !== before) event.preventDefault();
    };
    node.addEventListener("wheel", wheel, { passive: false });
    return { destroy: () => node.removeEventListener("wheel", wheel) };
}
