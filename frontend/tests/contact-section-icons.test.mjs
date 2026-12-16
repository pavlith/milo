import assert from "node:assert/strict";
import test from "node:test";
import { sectionIcons } from "../../plugins/contact/shared/section-icons.ts";

test("Contacts sidebar and resource tabs use distinct section icons", () => {
    assert.deepEqual(sectionIcons, {
        all: "contact",
        persons: "user",
        organizations: "building",
        favorites: "star",
        groups: "folder",
    });
});
