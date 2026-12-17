import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("primary sidebar responds to its own width while keeping density-owned hit areas", () => {
    const sidebar = read("pkgs/ui/src/components/sidebar/primary-sidebar.svelte");
    const tokens = read("pkgs/theme/src/tokens/density.css");
    const item = read("pkgs/ui/src/components/sidebar/navigation-item.svelte");
    assert.match(sidebar, /container: milo-primary-sidebar \/ inline-size/);
    assert.match(sidebar, /@container milo-primary-sidebar \(max-width: 224px\)/);
    assert.match(tokens, /--milo-sidebar-disclosure-size: calc\(var\(--milo-control\) - var\(--milo-space-2\)\)/);
    assert.match(item, /min-block-size: var\(--milo-sidebar-row, var\(--milo-row\)\)/);
    assert.match(item, /\.row > \.navigation-item \{ flex: 1 1 0; inline-size: auto; \}/);
    assert.match(item, /title=\{countLabel \?\? String\(count\)\}/);
    assert.match(item, /\.row-actions \{[\s\S]*?flex: none/);
});

test("disclosure geometry is shared and recursive indentation is bounded", () => {
    const toggle = read("pkgs/view/src/collections/tree/tree-toggle.svelte");
    const leaf = read("pkgs/view/src/collections/tree/sidebar-tree-item.svelte");
    assert.match(toggle, /\.tree-disclosure\[data-tree-toggle\][\s\S]*?background: transparent/);
    assert.match(leaf, /\.leaf-spacer[\s\S]*?inline-size: var\(--milo-sidebar-disclosure-size\)/);
    for (const path of ["pkgs/ui/src/components/sidebar/navigation-item.svelte", "pkgs/view/src/collections/tree/tree-view.svelte", "plugins/drive/frontend/src/sidebar.svelte"]) {
        assert.match(read(path), /padding-inline-start: clamp\(0px, calc\(100% - var\(--milo-sidebar-branch-min\)\), var\(--milo-sidebar-indent\)\)/);
    }
});

test("the sidebar fixture covers narrow widths and representative row content", () => {
    const playground = read("frontend/src/playground/sidebar-playground.svelte");
    const sample = read("frontend/src/playground/sidebar-sample.svelte");
    for (const width of [160, 200, 240, 320]) assert.ok(playground.includes('value="' + width + '"'));
    for (const feature of ["<PrimarySidebar", "<SidebarSection", "<SidebarTreeItem", "count={1234}", "actionPolicy=\"overflow\""]) assert.ok(sample.includes(feature));
});

test("Drive manifest exposes two valid creation contributions", () => {
    const manifest = JSON.parse(read("plugins/drive/manifest.json"));
    const actions = new Set(manifest.contributes.actions.map(action => action.id));
    const create = manifest.contributes.sidebarActions.filter(action => action.placement === "create");
    assert.equal(create.length, 2);
    assert.ok(create.every(action => actions.has(action.action)));
});


test("both sidebar headers use the same divider and inspector geometry is density-owned", () => {
    const part = read("pkgs/workbench/src/desktop/components/sidebar-part.svelte");
    const tokens = read("pkgs/theme/src/tokens/density.css");
    const details = read("pkgs/view/src/presentation/entity-details.svelte");
    const header = read("pkgs/ui/src/composites/section/content-header.svelte");
    const contact = read("plugins/contact/shared/contact.css");
    assert.match(part, /<Sidebar.SidebarHeader divider="end">/);
    for (const token of ["--milo-inspector-inset", "--milo-inspector-section-gap", "--milo-inspector-identity-size"]) assert.ok(tokens.includes(token + ":"));
    assert.match(details, /gap: var\(--milo-inspector-section-gap\)/);
    assert.match(details, /padding: var\(--milo-inspector-inset\)/);
    assert.match(contact, /\.contact-card-inspector \{ gap: var\(--milo-inspector-section-gap\)/);
    assert.match(header, /inline-size: var\(--milo-inspector-identity-size\)/);
    assert.match(header, /@container milo-inspector \(max-width: 224px\)/);
});

test("the width fixture includes actual inspector presentation and domain examples", () => {
    const playground = read("frontend/src/playground/sidebar-playground.svelte");
    const sample = read("frontend/src/playground/inspector-sample.svelte");
    assert.match(playground, /<InspectorSample\s*\/>/);
    assert.match(playground, /component: InspectorSample/);
    for (const feature of ["<EntityDetails", '<ContentHeader variant="inspector"', "<PropertyList stacked>", 'value="mail"', 'value="contact"', 'value="drive"', 'value="task"', 'value="empty"', 'value="error"']) assert.ok(sample.includes(feature));
});

test("Pages compact rows are opt-in and use shared icon, edit and footer geometry",()=>{
 const sidebar=read("pkgs/ui/src/components/sidebar/primary-sidebar.svelte");
 const item=read("pkgs/ui/src/components/sidebar/navigation-item.svelte");
 const pages=read("plugins/pages/frontend/src/sidebar.svelte");
 assert.match(sidebar,/compactRows = false/);
 assert.match(sidebar,/class:compact-rows=\{compactRows\}/);
 assert.match(sidebar,/\.sidebar-content[\s\S]*overflow: hidden auto/);
 assert.match(sidebar,/\.sidebar-footer/);
 assert.match(item,/\.row-icon[\s\S]*flex: none/);
 assert.match(item,/data-page-editing/);
 assert.match(pages,/compactRows/);
 for(const plugin of ["contact","drive","project"]){assert.doesNotMatch(read(`plugins/${plugin}/frontend/src/sidebar.svelte`),/compactRows/);}
});
