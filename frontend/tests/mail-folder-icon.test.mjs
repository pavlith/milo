import assert from "node:assert/strict";
import test from "node:test";
import { folderIcon } from "../../extensions/mail/shared/folder-icon.ts";

test("sidebar and editor tabs use the same semantic folder icons", () => {
    assert.equal(folderIcon({ role: "inbox", name: "Incoming" }), "inbox");
    assert.equal(folderIcon({ name: "INBOX" }), "inbox");
    assert.equal(folderIcon({ role: "sent", name: "Sent Items" }), "sent");
    assert.equal(folderIcon({ name: "Projects" }), "folder");
    assert.equal(folderIcon({ name: "Sent" }), "folder");
});
