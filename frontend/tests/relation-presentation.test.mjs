import assert from "node:assert/strict";
import test from "node:test";
import { readRelationTypes, relationLabel } from "../src/lib/modules/knowledge/relation-presentation.ts";

test("relation labels belong to the source owner and respect direction and locale", () => {
    const entry = (kind, title, inverseTitle, extra = {}) => ({ kind, ...extra, presentation: { title, inverseTitle } });
    const pack = (id, entries, state = "active") => ({ id, state, manifest: {
        capabilities: { provides: [{ id: "milo.knowledge.resource", version: 1, relationTypes: entries }] }
    } });
    const catalog = readRelationTypes([
        pack("example.notes", [entry("references", "References", "Referenced by"), entry("relation", "Collection link", "Incoming link", { family: true }),
            entry("relation-custom", "Custom", "Inverse custom"), entry("relation-special", "Special", "Incoming special", { family: true })]),
        pack("example.tasks", [{ kind: "references", presentation: { title: "Links", inverseTitle: "Linked by", titleKey: "link", inverseTitleKey: "linked" } }]),
        pack("example.inactive", [entry("references", "Hidden", "Hidden")], "inactive"),
    ].map(p => p.id === "example.tasks" ? { ...p, dictionaries: { en: { link: "Links", linked: "Linked by" }, ru: { link: "Ссылка", linked: "Обратная ссылка" } } } : p));
    const label = (owner, kind, direction = "outgoing", locale = "en") => relationLabel(catalog, owner, kind, direction, locale);
    assert.equal(label("example.notes", "references"), "References");
    assert.equal(label("example.notes", "references", "incoming"), "Referenced by");
    assert.equal(label("example.tasks", "references", "incoming", "ru"), "Обратная ссылка");
    assert.equal(label("example.notes", "relation-123", "incoming"), "Incoming link");
    assert.equal(label("example.notes", "relation-custom"), "Custom");
    assert.equal(label("example.notes", "relation-special-123"), "Special");
    assert.equal(label("example.notes", "relation"), "relation");
    assert.equal(label("example.notes", "relation-"), "relation-");
    assert.equal(label("example.inactive", "references"), "references");
    assert.equal(label("example.unknown", "references"), "references");
});
