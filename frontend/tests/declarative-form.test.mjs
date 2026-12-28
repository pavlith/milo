import test from "node:test";
import assert from "node:assert/strict";
import { formDefaults, formErrors, formChanges } from "../../pkgs/ui/src/composites/form-field/form.ts";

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
