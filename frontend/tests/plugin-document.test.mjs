import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { maxFrontendBytes } from "../../build/plugins/manifest.mjs";
import { createDocumentLoader } from "../src/lib/modules/plugins/document-loader.ts";

test("concurrent plugin surfaces share a successful document request", async () => {
    let calls = 0;
    const load = createDocumentLoader(async () => { calls++; return "<main>Mail</main>"; });
    const first = load();
    assert.equal(load(), first);
    assert.equal(await first, "<main>Mail</main>");
    assert.equal(await load(), "<main>Mail</main>");
    assert.equal(calls, 1);
});

test("a rejected document request does not poison subsequent mounts", async () => {
    let calls = 0;
    const load = createDocumentLoader(async () => {
        if (++calls === 1) throw new Error("plugin frontend unavailable");
        return "ready";
    });
    const first = load();
    assert.equal(load(), first);
    await assert.rejects(first, /frontend unavailable/);
    assert.equal(await load(), "ready");
    assert.equal(calls, 2);
});

test("document caches are independent across activation sessions", async () => {
    const first = createDocumentLoader(async () => "old");
    const second = createDocumentLoader(async () => "new");
    assert.equal(await first(), "old");
    assert.equal(await second(), "new");
});

test("frontend packaging and host enforce the same finite HTML limit", () => {
    const source = readFileSync(new URL("../../services/plugins/package.go", import.meta.url), "utf8");
    const match = /maxFrontend\s*=\s*(\d+)\s*<<\s*(\d+)/.exec(source);
    assert.ok(match);
    assert.equal(maxFrontendBytes, Number(match[1]) * 2 ** Number(match[2]));
    assert.equal(maxFrontendBytes, 2 * 1024 * 1024);
});
