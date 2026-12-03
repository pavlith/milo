import assert from "node:assert/strict";
import test from "node:test";
import { senderParts, senderInitials, listDate } from "../../extensions/mail/shared/presentation.ts";

test("sender presentation uses stored data without inventing a display name", () => {
    assert.deepEqual(senderParts("person@example.invalid"), { name: "", address: "person@example.invalid" });
    assert.deepEqual(senderParts("Иван Петров <ivan@example.invalid>"), { name: "Иван Петров", address: "ivan@example.invalid" });
    assert.equal(senderInitials("Иван Петров <ivan@example.invalid>"), "ИП");
    assert.equal(senderInitials("alex.smith@example.invalid"), "AS");
    assert.equal(senderInitials(""), "?");
});
test("list dates use the application language and local calendar days", () => {
    const now = new Date(2026, 11, 4, 12).getTime();
    const previous = new Date(2026, 11, 3, 10).getTime() / 1000;
    assert.equal(listDate("en", previous, now), "yesterday");
    assert.equal(listDate("ru", previous, now), "вчера");
    assert.equal(listDate("ru", 0, now), "");
});
