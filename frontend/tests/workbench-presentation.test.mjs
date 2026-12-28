import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";
import { mobileViewportMetrics, dismissNativeOverlay } from "@milo-platform/workbench/mobile/viewport";
import { commandCenterWidth, splitHeaderActions } from "@pavlith/ide/desktop/components/header-actions";
import { tabNavigationTarget } from "../../pkgs/ui/src/composites/editor-tabs/keyboard.ts";
import { focusActiveEditor } from "@pavlith/ide/desktop/components/editor-area/focus";
const read = (path) => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("desktop and editor presentation use host-independent contracts", () => {
    for (const component of ["workbench-layout.svelte", "workbench-header.svelte", "left-sidebar.svelte", "editor-area/editor-area.svelte", "editor-area/editor-renderer.svelte"]) {
        const source = readFileSync(new URL(import.meta.resolve("@pavlith/ide/desktop/components/" + component)), "utf8");
        assert.doesNotMatch(source, /\$lib\//);
        assert.match(source, /useWorkbenchPresentation/);
    }
    for (const shell of ["frontend/src/app.svelte", "frontend/src/lib/workbench/mobile/shell.svelte"]) {
        assert.match(read(shell), /provideWorkbenchPresentation\(\{/);
    }
});

test("command, panel and mobile presentation remain independent of native host imports", () => {
    for (const component of ["components/command.svelte", "components/app-menu.svelte", "components/panel.svelte", "components/status-bar.svelte", "mobile/components/app-bar.svelte", "mobile/components/bottom-navigation.svelte"]) {
        const source = readFileSync(new URL(import.meta.resolve((component.startsWith("mobile/") ? "@milo-platform/workbench/" : "@pavlith/ide/desktop/") + component)), "utf8");
        assert.doesNotMatch(source, /\$lib\//);
        assert.match(source, /useWorkbenchPresentation/);
    }
    const manifest = JSON.parse(read("pkgs/workbench/package.json"));
    assert.equal(manifest.exports["./mobile/components/*.svelte"], "./src/mobile/components/*.svelte");
    assert.equal(manifest.exports["./mobile/mobile.css"], "./src/mobile/mobile.css");
});

test("host uses package exports instead of package-specific bundler aliases", () => {
    const vite = read("frontend/vite.config.ts");
    const tsconfig = read("frontend/tsconfig.json");
    assert.doesNotMatch(vite, /resolve\("\.\.\/pkgs\//);
    assert.doesNotMatch(tsconfig, /"\.\.\/pkgs\//);
    const app = read("frontend/src/app.svelte");
    assert.match(app, /from "@pavlith\/ide\/shell"/);
    for (const component of ["WorkbenchShell", "WorkbenchHeader", "ContributionLayout", "CommandCenter", "BottomPanel"]) {
        assert.ok(app.includes(component));
    }
});


test("Milo keeps adapters and frozen mobile code while desktop implementation belongs to IDE", () => {
    const manifest = JSON.parse(read("pkgs/workbench/package.json"));
    for (const [entry, target] of Object.entries(manifest.exports)) {
        assert.match(target, /^\.\/src\/(runtime|adapters|mobile|shared)\//, entry);
    }
    assert.equal(manifest.dependencies["@pavlith/ide"], "workspace:*");
    const runtime = new URL("../../pkgs/ide/src/runtime/", import.meta.url);
    for (const file of readdirSync(runtime, { recursive: true, withFileTypes: true })) {
        if (!file.isFile()) continue;
        assert.match(file.name, /\.ts$/);
        const source = readFileSync(file.parentPath + "/" + file.name, "utf8");
        assert.doesNotMatch(source, /@milo-platform\/workbench|from\s+["'](?:\.\.\/)+(?:desktop|mobile|shared\/components)\//);
    }
    const ide = JSON.parse(read("pkgs/ide/package.json"));
    assert.equal(ide.dependencies["@milo-platform/workbench"], undefined);
});

test("header action overflow keeps registry order and text actions reachable at all widths", () => {
    const icon = () => {};
    const items = [{ id: "text" }, { id: "a", icon }, { id: "b", icon }, { id: "c", icon }];
    assert.deepEqual(splitHeaderActions(items, 959), { inline: [], overflow: items });
    const wide = splitHeaderActions(items, 960);
    assert.deepEqual(wide.inline, [items[1], items[2]]);
    assert.deepEqual(wide.overflow, [items[0], items[3]]);
    assert.deepEqual(splitHeaderActions(items, 0), { inline: [], overflow: items });
    assert.deepEqual(splitHeaderActions([], 1200), { inline: [], overflow: [] });
});

test("the header reserves symmetric space for a centered, responsive search and command control", () => {
    assert.equal(commandCenterWidth(1280, 120, 280), 460);
    assert.equal(commandCenterWidth(960, 120, 280), 368);
    assert.equal(commandCenterWidth(720, 120, 190), 308);
    assert.equal(commandCenterWidth(720, 190, 120), 308);
    assert.equal(commandCenterWidth(0, 0, 0), 76);
    const header = read("pkgs/ide/src/desktop/components/workbench-header.svelte");
    assert.match(header, /\{#each layoutRegions as region/);
    assert.match(header, /aria-pressed=\{pressed\}/);
    assert.match(header, /actions\.invoke\(\{ id: actionIDs\.search \}\)/);
    assert.match(header, /actions\.invoke\(\{ id: actionIDs\.commands \}\)/);
    assert.doesNotMatch(header, /layoutChoice|PanelsTopLeft/);
});

test("desktop shell shares non-wrapping chrome without replacing pane or menu contracts", () => {
    const root = "pkgs/ide/src/desktop/components/";
    for (const component of ["workbench-header.svelte", "panel.svelte", "status-bar.svelte"]) {
        const source = read(root + component);
        assert.match(source, /@milo-platform\/ui\/toolbar/);
        assert.match(source, /<Toolbar variant="chrome"/);
    }
    const header = read(root + "workbench-header.svelte");
    assert.match(header, /data-header-control/);
    assert.match(header, /DropdownMenuContent/);
    assert.match(header, /actions\.invoke\(item\.action, item\.owner\)/);
    const layout = read(root + "workbench-layout.svelte");
    const sidebar = read(root + "sidebar-part.svelte");
    const sidebarHeader = read("pkgs/ui/src/components/sidebar/sidebar-header.svelte");
    assert.match(sidebar, /<Sidebar.SidebarHeader/);
    assert.match(sidebarHeader, /<Toolbar variant="chrome"/);
    assert.match(sidebar, /<Sidebar.NavigationItem/);
    assert.match(sidebar, /selected=\{isActive\}/);
    assert.match(sidebar, /data-workbench-focus/);
    assert.equal((layout.match(/<SidebarPart/g) ?? []).length, 2);
    assert.match(layout, /new LayoutRuntime/);
    assert.match(layout, /<Renderer/);
    assert.doesNotMatch(layout, /<ResizablePaneGroup/);
    const panel = read(root + "panel.svelte");
    assert.match(read(root + "panel-body.svelte"), /bind:this=\{toolbar\}/);
    assert.match(panel, /<ShellAction/);
    assert.match(panel, /Tabs\.Root/);
    const status = read(root + "status-bar.svelte");
    assert.match(status, /use:horizontalScroll/);
    assert.match(status, /\{#each pinned as entry/);
    const toolbar = read("pkgs/ui/src/composites/toolbar/toolbar.svelte");
    assert.match(toolbar, /\.chrome\s*\{\s*flex-wrap:\s*nowrap/);
    const action = read("pkgs/ide/src/shared/components/shell-action.svelte");
    assert.match(action, /aria-label=\{label\}/);
});

test("editor tab keyboard navigation wraps, respects visual direction and leaves modified keys alone", () => {
    const ids = ["a", "b", "c"];
    const event = (key, extra = {}) => ({ key, ...extra });
    assert.equal(tabNavigationTarget(ids, "a", event("ArrowLeft")), "c");
    assert.equal(tabNavigationTarget(ids, "c", event("ArrowRight")), "a");
    assert.equal(tabNavigationTarget(ids, "b", event("Home")), "a");
    assert.equal(tabNavigationTarget(ids, "b", event("End")), "c");
    assert.equal(tabNavigationTarget(ids, "b", event("ArrowRight"), true), "a");
    assert.equal(tabNavigationTarget(ids, "b", event("ArrowLeft"), true), "c");
    assert.equal(tabNavigationTarget(ids, "b", event("ArrowRight", { ctrlKey: true })), undefined);
    assert.equal(tabNavigationTarget(ids, "b", event("Home", { shiftKey: true })), undefined);
    assert.equal(tabNavigationTarget(ids, "b", event("End", { isComposing: true })), undefined);
    assert.equal(tabNavigationTarget(ids, "b", event("ArrowLeft", { defaultPrevented: true })), undefined);
    assert.equal(tabNavigationTarget(ids, "missing", event("Home")), undefined);
    assert.equal(tabNavigationTarget([], "a", event("ArrowRight")), undefined);
    assert.equal(tabNavigationTarget(ids, "b", event("F10")), undefined);
});

test("focus restoration uses the current group's tab or falls back to its open-editor action", async (t) => {
    const focused = [];
    const button = { focus: () => focused.push("tab") };
    const open = { focus: () => focused.push("open") };
    let selected = button;
    const group = { querySelector: selector => selector.startsWith("[data-editor-tab-button") ? selected : open };
    const nodes = new Map([["editor-group-instance-main", group]]);
    const previousCSS = Object.getOwnPropertyDescriptor(globalThis, "CSS");
    Object.defineProperty(globalThis, "CSS", { configurable: true, value: { escape: id => id } });
    const previous = Object.getOwnPropertyDescriptor(globalThis, "document");
    Object.defineProperty(globalThis, "document", {
        configurable: true, value: { getElementById: (id) => nodes.get(id) ?? null },
    });
    t.after(() => {
        if (previousCSS) Object.defineProperty(globalThis, "CSS", previousCSS);
        else delete globalThis.CSS;
        if (previous) Object.defineProperty(globalThis, "document", previous);
        else delete globalThis.document;
    });
    const manager = { instanceId: "instance", focusedGroup: { id: "main", activeId: "a" } };
    await focusActiveEditor(manager);
    nodes.set("editor-tab-a", { querySelector: () => button });
    await focusActiveEditor(manager);
    selected = null;
    await focusActiveEditor(manager);
    manager.focusedGroup.activeId = null;
    await focusActiveEditor(manager);
    assert.deepEqual(focused, ["tab", "tab", "open", "open"]);
});

test("editor group controls and command center reuse shared UI without bypassing the editor runtime", () => {
    const root = "pkgs/ide/src/desktop/components/";
    const group = read(root + "editor-area/editor-group.svelte");
    assert.match(group, /<EditorTabs/);
    assert.match(group, /manager\.focusTab\(tab\.id\)/);
    const tabs = read("pkgs/ui/src/composites/editor-tabs/editor-tabs.svelte");
    assert.match(tabs, /tabNavigationTarget/);
    assert.match(tabs, /<EditorToolbar/);
    assert.match(group, /actionIDs\.closeGroup/);
    assert.match(group, /actionIDs\.split/);
    assert.match(group, /<EmptyState/);
    assert.match(read("pkgs/ui/src/composites/editor-tabs/editor-toolbar.svelte"), /<Toolbar variant="chrome"/);
    assert.match(group, /<ShellAction/);
    assert.match(group, /data-editor-actions/);
    assert.doesNotMatch(group, /DropdownMenu|OpenEditorMenu|<Ellipsis\b/);
    const command = read(root + "command.svelte");
    for (const component of ["LoadingState", "EmptyState", "ErrorState"]) {
        assert.ok(command.includes("<" + component));
    }
    assert.match(command, /onCloseAutoFocus=\{restoreFocus\}/);
    assert.match(command, /session\.cancel\(\)/);
});

test("settings share schema controls and search without changing platform preference ownership", () => {
    const desktop = read("frontend/src/lib/modules/settings/settings-dialog.svelte");
    const mobile = read("frontend/src/lib/workbench/mobile/screens/settings.svelte");
    const control = read("frontend/src/lib/modules/settings/setting-control.svelte");
    for (const source of [desktop, mobile]) {

        assert.match(source, /<SearchInput/);
        assert.match(source, /settings\.clearSearch/);
        assert.match(source, /updateSetting\(schema,/);
        assert.match(source, /resetSettingsCategory\(/);
        assert.doesNotMatch(source, /<Switch\b/);
    }
    assert.match(mobile, /<SettingControl/);
    assert.match(desktop, /<SettingsChoice/);
    assert.match(desktop, /<SettingsToggle/);
    assert.match(desktop, /bind:ref=\{search\}/);
    assert.match(desktop, /<SettingsRow>/);
    assert.match(mobile, /preferences\.finishMigration\(\)/);
    assert.match(mobile, /themeOptions/);
    assert.match(control, /<Select/);
    assert.match(control, /<Switch/);
    assert.match(control, /settingOptionLabel/);
    assert.match(control, /next !== text/);
    const search = read("pkgs/ui/src/components/search-input/search-input.svelte");
    assert.match(search, /ref = \$bindable\(null\)/);
    assert.match(search, /ref\?\.focus\(\)/);
    const left = read("pkgs/ide/src/desktop/components/left-sidebar.svelte");
    assert.match(left, /\{#snippet activityList\(/);
    assert.match(left, /\{@render activityList\(false\)\}/);
    assert.match(left, /\{@render activityList\(true\)\}/);
});

test("mobile viewport respects visual resizing, fallback layout height and pinch zoom", () => {
    assert.deepEqual(mobileViewportMetrics(800, { height: 800, offsetTop: 0, scale: 1 }),
        { height: 800, top: 0, obscuredBottom: 0, compact: false });
    assert.deepEqual(mobileViewportMetrics(800, { height: 320, offsetTop: 20, scale: 1 }),
        { height: 320, top: 20, obscuredBottom: 460, compact: true });
    assert.deepEqual(mobileViewportMetrics(320), { height: undefined, top: 0, obscuredBottom: 0, compact: true });
    assert.deepEqual(mobileViewportMetrics(800, { height: 300, offsetTop: 40, scale: 2 }),
        { height: undefined, top: 0, obscuredBottom: 0, compact: false });
    assert.equal(mobileViewportMetrics(800, { height: 801, offsetTop: 0, scale: 1 }).obscuredBottom, 0);
});

test("mobile native back consumes plugin dialog cancellation without bypassing a busy overlay", () => {
    let closed = 0;
    const dialog = new EventTarget();
    dialog.close = () => { closed++; };
    const root = { querySelectorAll: () => [dialog] };
    const cancel = event => event.preventDefault();
    dialog.addEventListener("cancel", cancel);
    assert.equal(dismissNativeOverlay(root), true);
    assert.equal(closed, 0);
    dialog.removeEventListener("cancel", cancel);
    assert.equal(dismissNativeOverlay(root), true);
    assert.equal(closed, 1);
    assert.equal(dismissNativeOverlay({ querySelectorAll: () => [] }), false);
});

test("mobile shell and shared overlays preserve keyboard, touch and safe-area contracts", () => {
    const css = read("pkgs/workbench/src/mobile/mobile.css");
    const shell = read("frontend/src/lib/workbench/mobile/shell.svelte");
    const search = read("pkgs/workbench/src/mobile/components/search-field.svelte");
    const nav = read("pkgs/workbench/src/mobile/components/bottom-navigation.svelte");
    const overlay = read("pkgs/ui/src/composites/actions/native-overlay.svelte");
    assert.match(search, /<SearchInput\b/);
    assert.match(search, /maxlength=\{256\}/);
    assert.match(shell, /mobileViewportMetrics\(window\.innerHeight, viewport\)/);
    assert.match(shell, /dismissNativeOverlay\(document\)/);
    assert.match(shell, /window\.removeEventListener\("resize", resize\)/);
    assert.match(nav, /scrollIntoView/);
    assert.match(css, /--milo-search-clear: var\(--mobile-touch\)/);
    assert.match(css, /\[data-obscured-viewport\]/);
    assert.match(css, /@media \(max-width: 360px\)/);
    assert.match(css, /@media \(min-width: 768px\)/);
    assert.match(overlay, /--mobile-obscured-bottom/);
    assert.match(overlay, /--mobile-visible-height/);
    assert.match(overlay, /--mobile-bottom/);
});

test("native and plugin settings use a self-contained horizontal switch", () => {
    const control = read("frontend/src/lib/modules/settings/setting-control.svelte");
    const drive = read("plugins/drive/frontend/src/settings.svelte");
    assert.match(drive, /<SettingsToggle\b/);
    const toggle = read("pkgs/ui/src/composites/settings/settings-toggle.svelte");
    assert.match(control, /from "@milo-platform\/ui\/switch"/);
    assert.match(toggle, /from "..\/..\/components\/switch\/index.ts"/);
    for (const source of [control, toggle]) {
        assert.match(source, /<Switch\b/);
    }
    const sw = read("pkgs/ui/src/components/switch/switch.svelte");
    assert.match(sw, /class=\{cn\("milo-ui-switch", className\)\}/);
    assert.match(sw, /display: inline-flex/);
    assert.match(sw, /--switch-width: 32px/);
    assert.match(sw, /--switch-height: 20px/);
    assert.match(sw, /\[aria-checked="true"\]/);
    assert.match(sw, /translateX\(var\(--switch-travel\)\)/);
    assert.match(sw, /:focus-visible/);
    assert.doesNotMatch(read("pkgs/ui/src/composites/settings/settings.css"), /\[data-slot="switch"\]/);
});

test("each bundled desktop plugin contributes its own settings page", () => {
    for (const name of ["mail", "drive", "contact", "project"]) {
        const manifest = JSON.parse(read("plugins/" + name + "/manifest.json"));
        const pages = manifest.contributes.settingsPages;
        assert.equal(pages.length, 1);
        assert.equal(pages[0].id, manifest.id + ".settings");
        assert.ok(pages[0].titleKey);
        assert.ok(pages[0].descriptionKey);
        assert.ok(pages[0].settingsSections?.length);
        for (const section of pages[0].settingsSections) {
            for (const language of ["en", "ru"]) {
                const dictionary = JSON.parse(read("plugins/" + name + "/locale/" + language + ".json"));
                assert.ok(dictionary[section.titleKey], section.id + " in " + language);
            }
        }
        const app = read("plugins/" + name + "/frontend/src/app.svelte");
        assert.match(app, /surface\.kind === "settings"/);
        if (name === "drive") assert.match(app, /surface\.id === owner \+ "\.settings"/);
    }
    const mail = read("plugins/mail/accounts.svelte");
    const drive = read("plugins/drive/frontend/src/settings.svelte");
    const contacts = read("plugins/contact/shared/contact-settings.svelte");
    const tasks = read("plugins/project/shared/preferences.svelte");
    for (const source of [mail, drive, contacts, tasks]) {
        assert.match(source, /<SettingsContent\b/);
        assert.match(source, /<SettingsGroup\b/);
    }
    assert.match(contacts, /accept="\.vcf,text\/vcard,text\/x-vcard"/);
    assert.match(contacts, /command: "preview"/);
    assert.match(contacts, /command: "commit"/);
    assert.match(tasks, /<SettingsChoice\b/);
    const bridge = read("frontend/src/lib/modules/plugins/controller.ts");
    assert.match(bridge, /kind === "settings" \? entry.id/);
    assert.match(bridge, /resource !== allowedResource/);
});

test("CardDAV account operations belong to Contacts settings, not navigation", () => {
    const page = read("plugins/contact/shared/contact-settings.svelte");
    const carddav = read("plugins/contact/shared/carddav-settings.svelte");
    assert.match(page, /\{#if !mobile\}<CardDAVSettings/);
    assert.match(carddav, /<SettingsGroup title=\{t\("carddavTitle"\)\}/);
    assert.match(carddav, /type: "password"/);
    assert.match(carddav, /input.value = ""/);
    assert.match(carddav, /command: "sync"/);
    assert.match(carddav, /command: "disconnect"/);
    assert.match(carddav, /confirm=\{disconnect\}/);
    assert.doesNotMatch(read("plugins/contact/frontend/src/sidebar.svelte"), /cardDAV\(|carddavConnect/);
});
