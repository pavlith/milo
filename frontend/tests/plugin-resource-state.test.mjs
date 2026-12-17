import assert from "node:assert/strict";
import test from "node:test";
import { ownedGraphAddress, resourceTabStatus } from "../src/lib/modules/plugins/resource-state.ts";

test("plugin resource status considers hidden owned tabs and excludes foreign owners", () => {
    const tab = { ownerId: "pages", editorTypeId: "pages.editor", resource: "page", dirty: false };
    const groups = [
        { tabs: [tab, { ...tab, resource: "other", dirty: true }] },
        {
            tabs: [
                { ...tab, dirty: true },
                { ...tab, ownerId: "foreign", resource: "foreign", dirty: true },
            ],
        },
    ];
    assert.deepEqual(resourceTabStatus(groups, "pages", "pages.editor", "page"), { open: true, dirty: true });
    assert.deepEqual(resourceTabStatus(groups, "pages", "pages.editor", "foreign"), { open: false, dirty: false });
    assert.deepEqual(resourceTabStatus(groups, "pages", "pages.other", "page"), { open: false, dirty: false });
});
test("local Graph handoffs accept canonical resources only from the requesting owner", () => {
    assert.equal(ownedGraphAddress("pavlith.document", "milo://pavlith.document/document/" + "a".repeat(32)), true);
    assert.equal(ownedGraphAddress("pavlith.document", "milo://pavlith.drive/entry/" + "a".repeat(32)), false);
    for (const value of [null, {}, "https://example.com", "milo://bad", ""]) {
        assert.equal(ownedGraphAddress("pavlith.document", value), false);
    }
});
