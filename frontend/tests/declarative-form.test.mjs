import test from "node:test";
import assert from "node:assert/strict";
import { createForm, formDefaults, formErrors, formChanges } from "../../pkgs/ui/src/composites/form-field/form.ts";

test("form defaults preserve explicit empty and false values and project only schema keys", () => {
    const source = { a: false, b: null, c: 0, d: "", stale: true };
    const fields = [..."abcde"].map(id => ({ id, name: id, defaultValue: 1 }));
    assert.deepEqual(formDefaults(fields, source), { a: false, b: null, c: 0, d: "", e: 1 });
});

test("conditional inputs retain drafts without validating or submitting inactive values", () => {
    const fields = [
        { id: "show", defaultValue: false },
        { id: "links", defaultValue: [], visible: v => v.show, validate: v => v.length ? undefined : "required" },
        { id: "locked", disabled: true, defaultValue: 1 },
    ];
    const initial = formDefaults(fields, {});
    const values = { ...initial, links: ["uri"], locked: 2 };
    assert.deepEqual(formChanges(fields, initial, values), {});
    values.show = true;
    assert.deepEqual(formChanges(fields, initial, values), { show: true, links: ["uri"] });
    values.links = [];
    assert.equal(formErrors(fields, values).links, "required");
    assert.deepEqual(formChanges(fields, initial, values), { show: true });
    values.show = false;
    assert.equal(formErrors(fields, values).links, undefined);
});


test("dependent required fields validate only when editable and preserve meaningful false and zero", async () => {
    const fields = [
        { id: "enabled", required: true, defaultValue: false },
        { id: "count", required: true, defaultValue: 0 },
        { id: "title", required: true, defaultValue: "", disabled: values => !values.enabled },
        { id: "tags", required: true, defaultValue: [], visible: values => !!values.count },
    ];
    const writes = [];
    const form = createForm(fields, {}, "explicit", patch => writes.push(patch), "ru");
    assert.equal(await form.change("title", "hidden"), false);
    assert.equal(await form.change("tags", ["hidden"]), false);
    await form.change("enabled", true);
    await form.change("title", " ");
    assert.equal(form.errors().title, "Обязательное поле");
    assert.equal(await form.save(), false);
    await form.change("title", "ok");
    await form.change("count", 1);
    assert.equal(await form.save(), false);
    form.values.tags.push("a");
    assert.deepEqual(writes, []);
    assert.equal(await form.save(), true);
    assert.deepEqual(writes, [{ enabled: true, title: "ok", count: 1, tags: ["a"] }]);
    form.values.tags.push("b");
    assert.equal(form.dirty(), true);
    form.reset();
    assert.deepEqual(form.values.tags, ["a"]);
    assert.equal(form.dirty(), false);
    await form.change("enabled", false);
    await form.save();
    assert.deepEqual(writes.at(-1), { enabled: false });
});

test("immediate writes isolate fields and failed changes can be retried", async () => {
    const fields = ["a", "b"].map(id => ({ id, defaultValue: 0 }));
    const attempts = [];
    const form = createForm(fields, {}, "immediate", patch => {
        attempts.push(patch);
        if (attempts.length === 1) throw Error();
    });
    assert.equal(await form.change("a", 1), false);
    assert.equal(form.failed, true);
    assert.equal(form.dirty(), true);
    await form.change("b", 2);
    assert.deepEqual(form.changes(), { a: 1 });
    await form.save("a");
    assert.deepEqual(attempts, [{ a: 1 }, { b: 2 }, { a: 1 }]);
    assert.equal(form.dirty(), false);
    assert.equal(form.failed, false);
});

test("a pending explicit write excludes duplicate saves, edits and cancellation", async () => {
    const { promise, resolve } = Promise.withResolvers();
    const form = createForm([{ id: "a", defaultValue: 0 }], {}, "explicit", () => promise);
    await form.change("a", 3);
    const save = form.save();
    assert.equal(form.saving, true);
    assert.equal(await form.save(), false);
    assert.equal(await form.change("a", 4), false);
    form.reset();
    assert.equal(form.values.a, 3);
    resolve();
    assert.equal(await save, true);
    assert.equal(form.dirty(), false);
});
