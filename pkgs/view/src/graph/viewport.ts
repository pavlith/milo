import type { GraphPoint } from "./types.ts";
export type GraphViewport = GraphPoint & { scale: number };
export const minZoom = .04;
export const maxZoom = 3;
export const clampZoom = (value: number) => Math.min(maxZoom, Math.max(minZoom, value));

export function fitViewport(width: number, height: number, contentWidth: number, contentHeight: number): GraphViewport {
    const scale = clampZoom(Math.min(1, Math.max(1, width - 16) / Math.max(1, contentWidth), Math.max(1, height - 16) / Math.max(1, contentHeight)));
    return { x: (width - contentWidth * scale) / 2, y: (height - contentHeight * scale) / 2, scale };
}

export function zoomAt(view: GraphViewport, point: GraphPoint, factor: number): GraphViewport {
    const scale = clampZoom(view.scale * factor);
    const ratio = scale / view.scale;
    return { scale, x: point.x - (point.x - view.x) * ratio, y: point.y - (point.y - view.y) * ratio };
}
