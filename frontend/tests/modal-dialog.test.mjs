import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const root = new URL("../../", import.meta.url);
const read = (path) => readFileSync(new URL(path, root), "utf8");

test("settings and contributed dialogs use the same viewport-bounded modal shell", () => {
    const settings = read("frontend/src/lib/modules/settings/settings-dialog.svelte");
    const contributed = read("pkgs/workbench/src/desktop/components/contributed-dialog.svelte");
    const shell = read("pkgs/ui/src/composites/modal-dialog.svelte");
    for (const source of [settings, contributed]) {
        assert.match(source, /from "@milo-platform\/ui\/modal-dialog"/);
        assert.match(source, /<ModalDialog\b/);
        assert.doesNotMatch(source, /<Dialog\.Content\b/);
    }
    assert.match(settings, /size="lg"/);
    assert.match(contributed, /size=\{dialog\.entry\.compact \? "sm" : "md"\}/);
    assert.match(shell, /max-h-\[calc\(100dvh-2rem\)\]/);
    assert.match(shell, /modalWidths\[size\]/);
    assert.match(shell, /<ModalHeader>/);
    assert.match(shell, /<Dialog\.Title\b/);
    assert.match(shell, /<Dialog\.Close label=\{closeLabel\} \{requestClose\}/);
});

test("shared header close preserves controlled dismissal and focus recovery", () => {
    const contributed = read("pkgs/workbench/src/desktop/components/contributed-dialog.svelte");
    const close = read("pkgs/ui/src/components/dialog/dialog-close.svelte");
    assert.match(contributed, /requestClose=\{\(\) => \{ void dialog\.requestClose\(\); \}\}/);
    assert.match(contributed, /onEscapeKeydown=\{dismiss\}/);
    assert.match(contributed, /confirmFocus\.restore/);
    assert.match(close, /\{#if requestClose\}[\s\S]*onclick=\{requestClose\}[\s\S]*\{:else\}[\s\S]*<DialogPrimitive\.Close/);
});

test("Contacts embed forms and feedback in host-owned dialogs", () => {
    const app = read("plugins/contact/frontend/src/app.svelte");
    const editor = read("plugins/contact/frontend/src/editor-dialog.svelte");
    assert.match(app, /<ModalLayout embedded\b/);
    assert.doesNotMatch(app, /<Dialog\.Root\b/);
    assert.match(editor, /<ModalBody><LoadingState/);
    assert.match(editor, /<ModalBody>\s*<ErrorState/);
    for (const path of ["contact-form.svelte", "group-form.svelte"]) {
        assert.match(read("plugins/contact/shared/" + path), /<ModalForm\b/);
    }
});
