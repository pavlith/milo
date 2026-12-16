import assert from "node:assert/strict";
import test from "node:test";
import { mediaImageSource, loadMediaPreview } from "../../pkgs/view/src/resources/media-preview.ts";

const address = "milo://example.drive/entry/image";
const bytes = Uint8Array.from([137, 80, 78, 71, 13, 10, 26, 10]);
const value = { mime: "image/png", revision: "7", bytes };
test("preview produces only bounded raster data URLs", () => {
    assert.equal(mediaImageSource(value.mime, bytes), "data:image/png;base64,iVBORw0KGgo=");
    for (const mime of ["image/svg+xml", "text/html", "https://example.test/a.png"]) {
        assert.throws(() => mediaImageSource(mime, bytes));
    }
    assert.throws(() => mediaImageSource(value.mime, new Uint8Array(0)));
    assert.throws(() => mediaImageSource(value.mime, new Uint8Array(1024 * 1024 + 1)));
});
test("preview uses the live revision and drops cancelled or missing results", async () => {
    const signal = new AbortController().signal;
    assert.equal(await loadMediaPreview(async () => undefined, address, "7", signal), undefined);
    assert.equal(await loadMediaPreview(async (uri, request) => {
        assert.equal(uri, address);
        assert.equal(request, signal);
        return value;
    }, address, "7", signal), mediaImageSource(value.mime, bytes));
    await assert.rejects(loadMediaPreview(async () => value, address, "8", signal), /revision changed/);
    const request = new AbortController();
    await assert.rejects(loadMediaPreview(async () => {
        request.abort();
        return value;
    }, address, "7", request.signal), { name: "AbortError" });
});
test("preview transfers are limited to two concurrent requests", async () => {
    let active = 0, peak = 0;
    const load = async () => {
        active++;
        peak = Math.max(peak, active);
        await new Promise(resolve => setTimeout(resolve, 5));
        active--;
        return value;
    };
    await Promise.all(Array.from({ length: 8 }, () => loadMediaPreview(load, address, "7", new AbortController().signal)));
    assert.equal(peak, 2);
});
