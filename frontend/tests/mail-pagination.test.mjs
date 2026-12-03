import assert from "node:assert/strict";
import test from "node:test";
import { latestRequest, mergePage, readPages } from "../../extensions/mail/shared/pagination.ts";

const key = (item) => item.id;

test("Mail refresh retains the loaded folder window and deduplicates entries", async () => {
    const load = async (after) => after
        ? { items: [{ id: "inbox", unread: true }, { id: "archive" }], next: "archive" }
        : { items: [{ id: "inbox", unread: false }, { id: "drafts" }], next: "drafts" };
    const result = await readPages(load, "", 2, key, () => true);
    assert.deepEqual(result, { items: [{ id: "inbox", unread: true }, { id: "drafts" }, { id: "archive" }], next: "archive" });
    assert.equal(mergePage(result.items, [{ id: "archive" }], key).length, 3);
});

test("a folder switch or newer search supersedes in-flight Mail pages", async () => {
    const gate = latestRequest();
    const first = gate.begin();
    const response = Promise.withResolvers();
    const stale = readPages(() => response.promise, 0, 1, key, first);
    const fresh = gate.begin();
    const expected = { items: [{ id: "new" }], next: 0 };
    assert.deepEqual(await readPages(async () => expected, 0, 1, key, fresh), expected);
    response.resolve({ items: [{ id: "stale" }], next: 10 });
    assert.equal(await stale, undefined);
    gate.invalidate();
    assert.equal(fresh(), false);
});
