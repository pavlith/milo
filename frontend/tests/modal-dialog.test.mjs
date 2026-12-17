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

test("embedded modal forms constrain scrolling to their body and keep the footer outside it", () => {
    const surface = read("sdk/typescript/ui/surface.svelte");
    const sizing = read("sdk/typescript/ui/dialog-surface.css");
    const form = read("pkgs/ui/src/composites/form-field/modal-form.svelte");
    const body = read("pkgs/ui/src/composites/modal-body.svelte");
    const footer = read("pkgs/ui/src/composites/modal-footer.svelte");
    const host = read("pkgs/workbench/src/desktop/components/contributed-dialog.svelte");
    assert.match(surface, /root\.dataset\.miloSurface = connected\.surface\.kind/);
    assert.match(sizing, /html\[data-milo-surface="dialog"\]:has\(\[data-slot="modal-layout"\]\[data-embedded\], \[data-slot="modal-form"\]\)/);
    assert.match(sizing, /block-size: 100%;[\s\S]*min-block-size: 0;[\s\S]*overflow: hidden/);
    assert.match(form, /data-slot=\{variant === "modal" \? "modal-form" : "entity-form"\}/);
    assert.match(form, /form\.modal\s*\{[^}]*block-size: 100%;[^}]*min-block-size: 0;[^}]*flex: 1;[^}]*overflow: hidden/);
    assert.match(form, /<ModalBody>[\s\S]*<\/ModalBody>\s*<ModalFooter>/);
    assert.match(body, /min-h-0[^"]+overflow-y-auto[^"]+scrollbar-gutter:stable/);
    assert.match(body, /data-slot="modal-body-content"/);
    assert.match(footer, /shrink-0/);
    assert.match(host, /h-\[min\(36rem,75dvh\)\]/);
    assert.match(host, /style:height=\{dialog\.entry\.compact && \$preferredHeight/);
});

test("desktop Contacts manages focus for dynamically added and removed channel fields", () => {
    const fields = read("plugins/contact/shared/contact-fields.svelte");
    const channels = read("plugins/contact/shared/channels-editor.svelte");
    assert.match(fields, /manageFocus=\{focusName\}/);
    assert.match(channels, /manageFocus = false/);
    assert.match(channels, /async function addChannel[\s\S]*?if \(!manageFocus\) return;\s*await tick\(\);[\s\S]*?focus\(\{ preventScroll: true \}\)/);
    assert.match(channels, /async function removeChannel[\s\S]*?if \(!manageFocus\) return;\s*await tick\(\);[\s\S]*?\?\? addButton/);
});

test("desktop settings and plugin management share a scrollable settings surface", () => {
    const settings = read("frontend/src/lib/modules/settings/settings-dialog.svelte");
    const plugins = read("frontend/src/lib/modules/plugins/management.svelte");
    const content = read("pkgs/ui/src/composites/settings/settings-content.svelte");
    for (const source of [settings, plugins]) {
        assert.match(source, /<SettingsContent\b/);
        assert.match(source, /<SettingsGroup\b/);
        assert.match(source, /<SettingsRow\b/);
        assert.match(source, /<InlineStatus\b/);
    }
    assert.match(content, /milo-settings-viewport/);
    assert.match(settings, /await resetSettingsCategory\(target, entries\);[\s\S]*?confirmation = undefined;\s*\} catch \{\s*resetFailed = true/);
    assert.match(plugins, /if \(await perform\(target\.id, \(\) => uninstall\(target\.id\)\)\) removal = undefined/);
});

test("Contacts open action uses a resource modal on desktop and preserves the bundled editor", () => {
    const manifest = JSON.parse(read("plugins/contact/manifest.json"));
    const action = manifest.contributes.actions.find(({ id }) => id === "pavlith.contact.open");
    assert.equal(action.dialog, "pavlith.contact.view-dialog");
    assert.equal(action.editor, undefined);
    assert.equal(manifest.contributes.dialogs.find(({ id }) => id === action.dialog).resource, true);
    const bundled = read("plugins/contact/manifest.go");
    assert.match(bundled, /action\.ID == manifest\.ID\+"\.open"[\s\S]*?action\.Dialog = ""[\s\S]*?action\.Editor = manifest\.ID \+ "\.editor"/);
    const app = read("plugins/contact/frontend/src/app.svelte");
    const detail = read("plugins/contact/frontend/src/contact-detail-dialog.svelte");
    assert.match(app, /<ContactDetailDialog\b/);
    assert.match(detail, /<ContactForm modal\b/);
    assert.match(detail, /<ModalBody>[\s\S]*<\/ModalBody>\s*<ModalFooter>/);
    assert.match(detail, /<ConfirmDialog\b/);
    assert.match(detail, /<MergeComparer\b[^>]*\bmodal\b/);
    assert.match(detail, /<ContactCard modal\b/);
});

test("desktop settings search excludes the separate plugin management surface", () => {
    const settings = read("frontend/src/lib/modules/settings/settings-dialog.svelte");
    assert.match(settings, /\{#if managing\}[\s\S]*?<Management \/>[\s\S]*?\{:else\}[\s\S]*?<SearchInput\b/);
    assert.match(settings, /filterSettings\(all, query, \$t\)/);
    assert.match(settings, /filterSettingsPages\(\$pages, query, \$t\)/);
    assert.match(settings, /filterSettingsSections\(\$pages, query, \$t\)/);
    assert.match(settings, /inert=\{searching\}[\s\S]*?<ContributionContent/);
    assert.match(settings, /categories = \$derived\(desktopSettingsCategories\(\[\.\.\.grouped\.keys\(\)\]\)\)/);
    assert.match(settings, /\{#if managing\}[\s\S]*?<Management \/>[\s\S]*?\{:else\}[\s\S]*?<nav/);
    assert.match(read("frontend/src/lib/modules/plugins/controller.ts"), /run: \(\) => navigation\.openCategory\("plugins"\)/);
});

test("Drive uses shared settings controls and modal shell", () => {
    const settings = read("plugins/drive/frontend/src/settings.svelte");
    assert.match(settings, /<SettingsChoice label=\{t\("defaultView"\)\}/);
    const choice = read("pkgs/ui/src/composites/settings/settings-choice.svelte");
    assert.match(choice, /<SettingsRow>[\s\S]*?<Select\b/);
    assert.doesNotMatch(settings, /<select\b/);
    assert.match(settings, /<ColumnControls\b/);
    assert.match(read("pkgs/view/src/collections/table/column-manager.svelte"), /<ColumnControls\b/);
    assert.match(read("pkgs/view/src/collections/table/column-controls.svelte"), /aria-keyshortcuts="ArrowUp ArrowDown"/);
    const operation = read("plugins/drive/shared/file-operation.svelte");
    assert.match(operation, /<ModalDialog\b/);
    assert.doesNotMatch(operation, /<Dialog\.Content\b/);
    for (const path of ["directory.svelte", "file-view.svelte"]) {
        const source = read("plugins/drive/shared/" + path);
        assert.match(source, /<Input[^>]*type="file"/);
        assert.doesNotMatch(source, /<input\b/);
    }
});

test("Pages record peek routes share the existing editor and host close protection", () => {
    const manifest = JSON.parse(read("plugins/pages/manifest.json"));
    const actions = new Map(manifest.contributes.actions.map(action => [action.id,action]));
    const normal = actions.get("pavlith.document.open");
    const beside = actions.get("pavlith.document.record-page-beside");
    const center = actions.get("pavlith.document.record-page-center");
    assert.equal(beside.editor, normal.editor);
    assert.equal(beside.editorPlacement, "beside");
    assert.equal(beside.acceptsArguments, true);
    assert.equal(center.acceptsArguments, true);
    const dialog = manifest.contributes.dialogs.find(dialog => dialog.id === center.dialog);
    assert.equal(dialog.resource, true);
    assert.equal(dialog.reuseEditor, normal.editor);
    const app = read("plugins/pages/frontend/src/app.svelte");
    assert.match(app, /record-page-dialog"[\s\S]*?<Editor[^>]*\bpeek\b/);
    assert.match(app, /bridge\.setDialogStatus\(dirty, saving\)/);
    assert.doesNotMatch(app, /<Dialog\.Root\b/);
    const editor = read("plugins/pages/frontend/src/editor.svelte");
    assert.match(editor, /disabled=\{!cleanPage \|\| !experience\?\.recordId\}[^\n]*openNeighbor\(experience\.recordId\)/);
    assert.match(editor, /busy \|\| checkpointing \|\| embedDrafts > 0 \|\| propertyEditing \|\| materializing\)\)/);
    for (const path of ["collection-editor.svelte","embedded-collection.svelte"]) {
        assert.match(read("plugins/pages/frontend/src/"+path), /<RecordPageOpenMenu\b/);
    }
});
