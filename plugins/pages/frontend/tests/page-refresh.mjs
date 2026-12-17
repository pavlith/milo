import assert from "node:assert/strict";
import test from "node:test";
import { changedPage } from "../src/page-refresh.ts";

const ref = { id: "page", revision: 3 };
const updated = { id: "page", revision: 4, title: "Destination", content: {} };
const signal = () => new AbortController().signal;

test("clean destination reads a newer body, while unchanged revisions avoid body transfers", async () => {
    let reads = 0;
    const read = async () => { reads++; return updated; };
    assert.equal(await changedPage(() => ref, async () => ref, read, signal()), undefined);
    assert.equal(reads, 0);
    assert.equal(await changedPage(() => ref, async () => updated, read, signal()), updated);
    assert.equal(reads, 1);
});

test("drafts and fresh pages never start an external read", async () => {
    const unexpected = async () => { assert.fail("unexpected read"); };
    for (const current of [undefined, { ...ref, revision: 0 }]) {
        assert.equal(await changedPage(() => current, unexpected, unexpected, signal()), undefined);
    }
});

test("editing or navigating during the header request preserves the current page", async () => {
    for (const next of [undefined, { id: "other", revision: 3 }, { ...ref, revision: 4 }]) {
        let current = ref;
        const result = await changedPage(() => current, async () => { current = next; return updated; },
            async () => { assert.fail("stale header must not start a body read"); }, signal());
        assert.equal(result, undefined);
    }
});

test("editing during a body transfer prevents applying its response", async () => {
    let current = ref;
    assert.equal(await changedPage(() => current, async () => updated,
        async () => { current = undefined; return updated; }, signal()), undefined);
});

test("disposed requests and invalid or regressed replies cannot replace content", async () => {
    const controller = new AbortController();
    assert.equal(await changedPage(() => ref, async () => updated,
        async () => { controller.abort(); return updated; }, controller.signal), undefined);
    for (const page of [null, { ...updated, id: "other" }, ref]) {
        assert.equal(await changedPage(() => ref, async () => updated, async () => page, signal()), undefined);
    }
    for (const header of [null, { ...updated, id: "other" }, { ...ref, revision: 2 }]) {
        assert.equal(await changedPage(() => ref, async () => header,
            async () => { assert.fail("invalid header"); }, signal()), undefined);
    }
});

test("a later committed revision during transfer is accepted, failures remain caller-visible", async () => {
    const later = { ...updated, revision: 5 };
    assert.equal(await changedPage(() => ref, async () => updated, async () => later, signal()), later);
    await assert.rejects(changedPage(() => ref, async () => updated, async () => { throw Error("transfer"); }, signal()), /transfer/);
});
