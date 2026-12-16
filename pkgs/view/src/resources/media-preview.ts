export type MediaLoader = (address: string, signal?: AbortSignal) =>
    Promise<{ mime: string; revision: string; bytes: Uint8Array } | undefined>;

const rasterTypes = new Set(["image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp"]);
const maxBytes = 1024 * 1024;

/** The isolated plugin frame permits data: images, not arbitrary URLs. */
export function mediaImageSource(mime: string, bytes: Uint8Array): string {
    if (!rasterTypes.has(mime) || !(bytes instanceof Uint8Array) || !bytes.length || bytes.length > maxBytes)
        throw Error("Invalid raster image");
    let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 4096) {
        binary += String.fromCharCode(...bytes.subarray(offset, offset + 4096));
    }
    return "data:" + mime + ";base64," + btoa(binary);
}

// Bound active transfers across all attachment views within this frame.
const lanes = [Promise.resolve(), Promise.resolve()];
let lane = 0;
export function loadMediaPreview(load: MediaLoader, address: string, revision: string, signal: AbortSignal): Promise<string | undefined> {
    const index = lane++ % lanes.length;
    const result = lanes[index].then(async () => {
        signal.throwIfAborted();
        const value = await load(address, signal);
        signal.throwIfAborted();
        if (!value) return undefined;
        if (value.revision !== revision) throw Error("Resource revision changed");
        return mediaImageSource(value.mime, value.bytes);
    });
    lanes[index] = result.then(() => {}, () => {});
    return result;
}
