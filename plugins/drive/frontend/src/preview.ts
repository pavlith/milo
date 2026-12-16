import type { DesktopClient } from "../../shared/desktop-client";

const maxPreviewBytes = 1024 * 1024;
const imageTypes = ["image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp"];

export function isPreviewImage(mime: string) {
    return imageTypes.includes(mime.split(";")[0].trim().toLowerCase());
}

export async function readPreview(client: Pick<DesktopClient, "preview">, resource: string, thumbnail: boolean, signal: AbortSignal) {
    signal.throwIfAborted();
    const first = await client.preview(resource, thumbnail, "", 0, signal);
    if (!Number.isSafeInteger(first.size) || first.size < 0 || first.size > maxPreviewBytes) throw new Error("Invalid preview size");
    const bytes = new Uint8Array(first.size);
    let block = first;
    let offset = 0;
    while (true) {
        signal.throwIfAborted();
        const data = atob(block.data);
        if (block.size !== first.size || block.mime !== first.mime || block.ticket !== first.ticket ||
            block.next !== offset + data.length || block.next > bytes.length ||
            (data.length === 0 && offset !== bytes.length)) throw new Error("Invalid preview block");
        for (let i = 0; i < data.length; i++) bytes[offset + i] = data.charCodeAt(i);
        offset = block.next;
        if (offset === bytes.length) break;
        if (!first.ticket) throw new Error("Missing preview ticket");
        block = await client.preview(resource, thumbnail, first.ticket, offset, signal);
    }
    signal.throwIfAborted();
    return { mime: first.mime, bytes };
}

export function previewImageURL(mime: string, bytes: Uint8Array) {
    if (!isPreviewImage(mime)) throw new Error("Unsupported image type");
    let binary = "";
    for (let start = 0; start < bytes.length; start += 4096) binary += String.fromCharCode(...bytes.subarray(start, start + 4096));
    return "data:" + mime.split(";")[0].trim().toLowerCase() + ";base64," + btoa(binary);
}

// Bound the number of in-flight thumbnails per surface. Aborted work is
// skipped before it makes a request, including queued off-screen tiles.
const lanes = [Promise.resolve(), Promise.resolve()];
let lane = 0;
export function readThumbnail(client: Pick<DesktopClient, "preview">, resource: string, signal: AbortSignal) {
    const index = lane++ % lanes.length;
    const result = lanes[index].then(async () => {
        signal.throwIfAborted();
        const { mime, bytes } = await readPreview(client, resource, true, signal);
        return previewImageURL(mime, bytes);
    });
    lanes[index] = result.then(() => {}, () => {});
    return result;
}
