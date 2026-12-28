import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

for (const plugin of ["contact", "drive", "mail", "project"]) {
    test(plugin + " uses the common desktop sidebar contracts", () => {
        const root = "plugins/" + plugin + "/";
        const primary = read(root + "frontend/src/sidebar.svelte");
        const secondary = read(root + "frontend/src/inspector.svelte");
        const manifest = JSON.parse(read(root + "manifest.json"));
        assert.match(primary, /<PrimarySidebar standalone/);
        assert.match(primary, /aria-busy=/);
        assert.match(primary, /createSidebarPresentation\(/);
        assert.match(primary, /sidebar\.restore\(scroller\)/);
        assert.match(primary, /sidebar\.capture\(event\.currentTarget\)/);
        assert.match(primary, /sidebar\.save\(/);
        assert.match(secondary, /<EntityDetails/);
        assert.match(secondary, /onRefresh=\{bridge\.onRefresh\} onDataChanged=\{bridge\.onVisibleDataChanged\}/);
        if (plugin === "contact") {
            assert.match(secondary, /<ContactCard[\s\S]*?stacked inspector/);
            assert.match(read(root + "shared/contact-card.svelte"), /variant=\{inspector \? "inspector" : "default"\}/);
        } else {
            assert.match(secondary, /<ContentHeader variant="inspector"/);
            assert.match(secondary, /<PropertyList stacked>/);
        }
        assert.equal(manifest.contributes.views.filter(view => view.region === "primary").length, 1);
        assert.equal(manifest.contributes.views.filter(view => view.region === "secondary").length, 1);
    });
}


test("all desktop plugin creation contributions target their navigation view", () => {
    for (const plugin of ["contact", "drive", "mail", "project"]) {
        const manifest = JSON.parse(read("plugins/" + plugin + "/manifest.json"));
        const primary = manifest.contributes.views.find(view => view.region === "primary");
        const create = manifest.contributes.sidebarActions.filter(action => action.placement === "create");
        assert.ok(create.length > 0);
        assert.ok(create.every(action => action.target === primary.id));
    }
});

test("desktop sidebar refresh and selection follow the host contract", () => {
    for (const plugin of ["calendar", "contact", "drive", "mail", "pages", "project"]) {
        const sidebar = read("plugins/" + plugin + "/frontend/src/sidebar.svelte");
        assert.match(sidebar, /subscribeSidebarRefresh\(/);
        assert.match(sidebar, /createSidebarPresentation\(/);
        if (plugin !== "pages") assert.match(sidebar, /latestRequest\(\)/);
    }
    for (const path of ["plugins/project/shared/task-list.svelte", "plugins/contact/shared/contact-list.svelte", "plugins/drive/frontend/src/cloud-browser.svelte"]) {
        assert.match(read(path), /singleSelectedResource\(/);
    }
});


test("task inspector selection is wired to the task collection rather than settings", () => {
    const app = read("plugins/project/frontend/src/app.svelte");
    const sidebar = read("plugins/project/frontend/src/sidebar.svelte");
    assert.match(app, /<TaskList[^>]*onSelectEntity=\{bridge\.setViewSelection\}/);
    assert.doesNotMatch(app, /<Preferences[^>]*onSelectEntity/);
    assert.match(sidebar, /actionItems=\{projectActions\(project\)\}/);
    assert.match(sidebar, /actionItems=\{viewActions\(view\)\}/);
    assert.match(sidebar, /<ConfirmDialog[\s\S]*?confirm=\{removeView\}/);
});
