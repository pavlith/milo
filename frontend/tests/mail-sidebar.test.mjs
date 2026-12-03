import assert from "node:assert/strict";
import test from "node:test";
import { activeMailboxFolder } from "../../extensions/mail/shared/sidebar-selection.ts";

const inbox = "pavlith.mail.inbox";
const message = "pavlith.mail.message-editor";
const active = (resources) => activeMailboxFolder(resources, inbox, message);

test("focused message selects its own folder before a different inbox group", () => {
    assert.equal(active([{ id: message, resource: '["work",42]' }, { id: inbox, resource: "personal" }]), "work");
});
test("focused folder takes priority over an open message beside it", () => {
    assert.equal(active([{ id: inbox, resource: "personal" }, { id: message, resource: '["work",42]' }]), "personal");
});
test("malformed or unrelated resources cannot select a folder", () => {
    assert.equal(active([{ id: "other.editor", resource: "wrong" }, { id: message, resource: "bad" }, { id: message, resource: '["wrong",0]' }, { id: inbox, resource: "valid" }]), "valid");
    assert.equal(active([{ id: message, resource: '["wrong",1.5]' }]), undefined);
    assert.equal(active([]), undefined);
});
