import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

for (const plugin of ["contact", "drive", "mail", "task"]) {
    test(plugin + " uses the common desktop sidebar contracts", () => {
        const root = "plugins/" + plugin + "/";
        const primary = read(root + "frontend/src/sidebar.svelte");
        const secondary = read(root + "frontend/src/inspector.svelte");
        const manifest = JSON.parse(read(root + "manifest.json"));
        assert.match(primary, /<PrimarySidebar standalone/);
        assert.match(primary, /aria-busy=/);
        assert.match(primary, /createSidebarScroll\(saved\.scrollTop\)/);
        assert.match(primary, /sidebarScroll\.restore\(scroller\)/);
        assert.match(primary, /sidebarScroll\.capture\(event\.currentTarget\)/);
        assert.match(primary, /sidebarStateJSON\(/);
        assert.match(secondary, /<EntityDetails/);
        assert.match(secondary, /onRefresh=\{bridge\.onRefresh\} onDataChanged=\{bridge\.onDataChanged\}/);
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
