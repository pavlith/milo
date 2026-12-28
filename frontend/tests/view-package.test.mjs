import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { latestRequest, mergePage, readPages } from "@milo-platform/view/pagination";
import { pagePhase } from "../../pkgs/view/src/feedback/page-phase.ts";
import { toggleSelection, selectPage, reconcileSelection, resolveSelection } from "@milo-platform/view/selection";
import { listDate, listDateFormatter } from "@milo-platform/view/dates";
import { sortBy } from "@milo-platform/view/sorting";
import { filterByText, searchTerms } from "@milo-platform/view/filtering";
import { groupBy } from "@milo-platform/view/grouping";
import { resolvePresenter } from "@milo-platform/view/presenters";
import * as mailPagination from "../../plugins/mail/shared/pagination.ts";
import * as mailPresentation from "../../plugins/mail/shared/presentation.ts";

test("Mail delegates to the shared view primitives", () => {
    assert.equal(mailPagination.latestRequest, latestRequest);
    assert.equal(mailPagination.mergePage, mergePage);
    assert.equal(mailPagination.readPages, readPages);
    assert.equal(mailPresentation.listDateFormatter, listDateFormatter);
    assert.equal(mailPresentation.listDate, listDate);
});

test("bounded selection keeps order and never mutates its input", () => {
    const initial = [1, 2];
    assert.deepEqual(toggleSelection(initial, 3, 3), [1, 2, 3]);
    assert.deepEqual(toggleSelection(initial, 1, 2), [2]);
    assert.equal(toggleSelection(initial, 3, 2), initial);
    assert.deepEqual(initial, [1, 2]);
    assert.deepEqual(toggleSelection(["a"], "b", 2), ["a", "b"]);
    assert.deepEqual(toggleSelection([], 1, 0), []);
});

test("pagination preserves order, replaces overlapping keys and stops at the terminal cursor", async () => {
    const key = item => item.id;
    const items = [{ id: "a", value: 1 }, { id: "b", value: 2 }];
    assert.deepEqual(mergePage(items, [{ id: "a", value: 3 }], key), [{ id: "a", value: 3 }, { id: "b", value: 2 }]);
    let calls = 0;
    const result = await readPages(async () => { calls++; return { items, next: 0 }; }, 0, 3, key, () => true);
    assert.equal(calls, 1);
    assert.deepEqual(result, { items, next: 0 });
});

test("list dates preserve locale and reject invalid timestamps", () => {
    const now = new Date(2026, 11, 4, 12).getTime();
    const yesterday = new Date(2026, 11, 3, 12).getTime() / 1000;
    assert.equal(listDate("en", yesterday, now), "yesterday");
    assert.equal(listDate("ru", yesterday, now), "вчера");
    assert.equal(listDate("en", Infinity, now), "");
});

test("Mail and mobile Notifications consume keyed native lists from the view package", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    const listAPI = readFileSync(new URL(import.meta.resolve("@milo-platform/view/list")), "utf8");
    assert.match(listAPI, /as ListView/);
    assert.match(listAPI, /as ListItem/);
    const list = read("pkgs/view/src/collections/list/list-view.svelte");
    assert.ok(list.includes("{#each items as item (keyOf(item))}"));
    assert.match(list, /<ul \{\.\.\.attributes\} bind:this=\{ref\}>/);
    assert.ok(read("pkgs/view/src/collections/list/list-item.svelte").includes("<li {...attributes}"));
    for (const path of ["plugins/mail/shared/inbox.svelte", "frontend/src/lib/workbench/mobile/screens/notifications.svelte"]) {
        const source = read(path);
        assert.match(source, /import \{[^}]*ListView[^}]*\} from "@milo-platform\/view\/list"/);
        assert.match(source, /import \{[^}]*ListItem[^}]*\} from "@milo-platform\/view\/list"/);
        assert.ok(source.includes("<ListView"));
        assert.ok(source.includes("<ListItem"));
    }
    for (const component of ["mail/shared/inbox", "contact/shared/contact-list", "drive/shared/directory", "project/shared/task-list"]) {
        assert.match(read("plugins/" + component + ".svelte"), /<CollectionView/);
    }
});

test("view collection helpers preserve stable order, source arrays and multi-word matching", () => {
    const items = [{ id: "a", group: "work", rank: 2, label: "Иван Петров" },
        { id: "b", group: "home", rank: 1, label: "Alex Smith" },
        { id: "c", group: "work", rank: 1, label: "Иван Сидоров" }];
    assert.deepEqual(sortBy(items, item => item.rank, (a, b) => a - b).map(item => item.id), ["b", "c", "a"]);
    assert.deepEqual(items.map(item => item.id), ["a", "b", "c"]);
    assert.deepEqual(searchTerms("  ИВАН   петров "), ["иван", "петров"]);
    assert.deepEqual(filterByText(items, searchTerms("ИВАН петров"), item => item.label), [items[0]]);
    assert.equal(filterByText(items, [], item => item.label), items);
    const groups = groupBy(items, item => item.group);
    assert.deepEqual([...groups.keys()], ["work", "home"]);
    assert.deepEqual(groups.get("work"), [items[0], items[2]]);
});

test("Mail sidebar shares disclosure branches while mounting folder queries only when expanded", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    const tree = read("pkgs/view/src/collections/tree/tree-view.svelte");
    assert.ok(tree.includes("{#each items as item (keyOf(item))}"));
    assert.match(tree, /\{#if open\}\s*\{@render branchChildren\(item\)\}/);
    const sidebar = read("plugins/mail/frontend/src/sidebar.svelte");
    assert.ok(sidebar.includes("@milo-platform/view/tree"));
    assert.match(sidebar, /expanded=\{isOpen\} \{controls\}/);
    assert.match(sidebar, /\{#snippet branchChildren\(account\)\}\s*<FolderPicker/);
    const navigation = read("pkgs/ui/src/components/sidebar/navigation-item.svelte");
    assert.match(navigation, /hidden=\{expanded === false\}/);
    assert.match(navigation, /\{#if !lazy \|\| expanded !== false\}\{@render children\(\)\}/);
});

test("presenter lookup is caller-owned and rejects inherited properties", () => {
    const component = () => {};
    const catalog = Object.freeze({ task: component });
    assert.equal(resolvePresenter(catalog, "task"), component);
    assert.equal(resolvePresenter(catalog, "missing"), undefined);
    assert.equal(resolvePresenter(catalog, "constructor"), undefined);
});

test("Logger uses native table semantics and both task views use a registered presenter", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    const table = read("pkgs/view/src/collections/table/data-table.svelte");
    assert.match(table, /<th scope="col"/);
    assert.match(table, /\{#each items as item \(keyOf\(item\)\)\}/);
    assert.ok(table.includes("{@render cell(item, column)}"));
    assert.ok(read("frontend/src/lib/modules/logger/output.svelte").includes("<DataTable"));
    for (const path of ["frontend/src/lib/modules/task/panel.svelte", "frontend/src/lib/workbench/mobile/screens/tasks.svelte"]) {
        assert.ok(read(path).includes('<ObjectPresenter kind="task" presenters={taskPresenters}'));
    }
});

test("page feedback distinguishes initial, refresh and pagination phases", () => {
    const page = { loaded: false, failed: false, loading: true, items: [] };
    assert.equal(pagePhase(page), "initial");
    assert.equal(pagePhase({ ...page, failed: true }), "initial-failed");
    const loaded = { ...page, loaded: true, items: ["a"] };
    assert.equal(pagePhase({ ...loaded, operation: "refresh" }), "refreshing");
    assert.equal(pagePhase({ ...loaded, operation: "more" }), "more");
    assert.equal(pagePhase({ ...loaded, failed: true, operation: "more" }), "more-failed");
    assert.equal(pagePhase({ ...loaded, failed: true, operation: "refresh" }), "refresh-failed");
    assert.equal(pagePhase({ ...loaded, loading: false }), "loaded");
    assert.equal(pagePhase({ ...loaded, loading: false, items: [] }), "empty");
    assert.equal(pagePhase({ ...loaded, loading: false, items: [] }, true), "no-results");
});

test("page selection respects unique keys, bounds and authoritative reconciliation", () => {
    const items = [{ id: "a" }, { id: "a" }, { id: "b" }, { id: "c" }];
    assert.deepEqual(selectPage(items, item => item.id, 2), ["a", "b"]);
    assert.deepEqual(selectPage(items, item => item.id, 0), []);
    assert.deepEqual(reconcileSelection(["a", "c"], new Set(["c"])), ["c"]);
    assert.deepEqual(resolveSelection(items.slice(2), ["c", "missing"], item => item.id), [{ id: "c" }]);
});


test("collection layouts preserve scroll ownership and caller-owned sorting", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    const table = read("pkgs/view/src/collections/table/data-table.svelte");
    assert.match(table, /aria-sort=\{direction\}/);
    assert.match(table, /sortBy\?\.\(/);
    assert.match(table, /\{#if scroll\}/);
    assert.doesNotMatch(table, /role="grid"/);
    const masterDetail = read("pkgs/view/src/layout/master-detail.svelte");
    assert.match(masterDetail, /container-type:\s*inline-size/);
    assert.match(masterDetail, /@container\s*\(/);
    assert.doesNotMatch(masterDetail, /@media\s*\(/);
    const board = read("pkgs/view/src/collections/board/board.svelte");
    assert.match(board, /grid-auto-flow:\s*column/);
    assert.match(board, /overflow:\s*auto/);
    const toolbar = read("pkgs/ui/src/composites/toolbar/toolbar.svelte");
    assert.match(toolbar, /flex-wrap:\s*wrap/);
    assert.match(toolbar, /aria-busy=\{busy \|\| undefined\}/);
});

test("Mail and Tasks use shared directory controls without replacing their domain views", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    const mail = read("plugins/mail/shared/inbox.svelte");
    const tasks = read("plugins/project/shared/task-list.svelte");
    for (const source of [mail, tasks]) {
        assert.match(source, /<DirectoryToolbar\b[^>]+search=\{/);
        assert.match(source, /<FilterPopover\b/);
        assert.match(source, /<FilterChips\b/);
        assert.match(source, /<CollectionView\b/);
        assert.match(source, /emptyAction=\{/);
        assert.match(source, /t\("exitSelection"\)/);
        assert.doesNotMatch(source, /<ContentHeader\b/);
    }
    assert.match(mail, /<SelectionCheckbox bind:value=\{checked\}/);
    assert.match(mail, /const maxSelection = 20/);
    assert.match(mail, /\{#if !unified\}/);
    assert.match(tasks, /<Board columns=/);
    assert.match(tasks, /query.status = sectionStatus/);
    assert.match(tasks, /confirm=\{removeView\}/);
});

test("directory rows and selection surfaces share visual states", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    const list = read("pkgs/view/src/collections/list/list-item.svelte");
    assert.match(list, /interactive && "interactive"/);
    assert.match(list, /:is\(:hover, :focus-within\)/);
    assert.match(list, /var\(--milo-disabled-opacity\)/);
    for (const path of ["plugins/contact/shared/contact-list.svelte", "plugins/drive/frontend/src/cloud-browser.svelte", "plugins/mail/shared/inbox.svelte", "plugins/project/shared/task-list.svelte"]) {
        assert.match(read(path), /<ListItem[^>]+interactive/);
    }
    assert.match(read("pkgs/view/src/collections/selection-toolbar/selection-toolbar.svelte"), /class="view-selection-toolbar"/);
    for (const plugin of ["drive", "mail", "project"]) {
        assert.match(read("plugins/" + plugin + "/frontend/src/inspector.svelte"), /<PropertySection title=\{t\("details"\)\}/);
    }
});

test("primary sidebars share section, feedback, and persisted navigation state", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    for (const plugin of ["contact", "drive", "mail", "project"]) {
        const sidebar = read("plugins/" + plugin + "/frontend/src/sidebar.svelte");
        assert.match(sidebar, /<PrimarySidebar\b/);
        assert.match(sidebar, /<SidebarSection\b/);
        assert.match(sidebar, /<SidebarFeedback\b/);
        assert.match(sidebar, /createSidebarPresentation/);
        assert.doesNotMatch(sidebar, /SearchInput|openSettings\(/);
    }
    assert.match(read("pkgs/ui/src/components/sidebar/primary-sidebar.svelte"), /use:sidebarKeyboard/);
});
