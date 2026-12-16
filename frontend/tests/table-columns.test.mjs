import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { compileModule } from "svelte/compiler";
import ts from "typescript";
import { pluginColumnPreferences } from "../src/lib/modules/plugins/column-preferences.ts";

// Run the actual client transform so derived columns update after each interaction.
const source = new URL("../../pkgs/view/src/collections/table/table-columns.svelte.ts", import.meta.url);
const js = ts.transpileModule(readFileSync(source, "utf8"), {
    compilerOptions: { target: ts.ScriptTarget.ESNext, module: ts.ModuleKind.ESNext },
}).outputText;
const compiled = compileModule(js, { filename: "table-columns.svelte.js", generate: "client" }).js.code;
const resolved = compiled.replace(/\b(from|import)\s+(['"])([^'"]+)\2/g, (_, keyword, quote, specifier) =>
    keyword + " " + JSON.stringify(specifier.startsWith(".") ? new URL(specifier, source).href : import.meta.resolve(specifier)));
const { createTableColumns } = await import("data:text/javascript;base64," + Buffer.from(resolved).toString("base64"));

const schema = [
    { id: "name", title: "Name", hideable: false, sortable: true },
    { id: "email", title: "Email" },
    { id: "phone", title: "Phone", defaultVisible: false },
];
const ids = columns => columns.visible.map(column => column.id);
const order = columns => columns.entries.map(entry => entry.column.id);
function profile() {
    const values = new Map();
    const storage = {
        getItem: key => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
        removeItem: key => values.delete(key),
    };
    return { storage, values };
}
function open(storage, tableId = "people", fields = schema, owner = "plugin") {
    const preferences = pluginColumnPreferences(storage, owner);
    return createTableColumns(tableId, () => fields, {
        read: id => preferences.snapshot().get(id),
        write: preferences.write,
    });
}

test("visibility and order include hidden columns and respect defaults on reset", () => {
    const { storage, values } = profile();
    const columns = open(storage);
    assert.deepEqual(ids(columns), ["name", "email"]);
    assert.equal(values.size, 0);
    columns.move("phone", "name");
    columns.toggle("phone");
    columns.toggle("email");
    assert.deepEqual(ids(columns), ["phone", "name"]);
    assert.deepEqual(ids(open(storage)), ids(columns));
    assert.deepEqual(order(open(storage)), ["phone", "name", "email"]);
    columns.reset();
    assert.deepEqual(ids(columns), ["name", "email"]);
    assert.deepEqual(order(open(storage)), ["name", "email", "phone"]);
    assert.equal(values.size, 0);
});

test("required, last visible and fixed columns resist invalid changes and stored overrides", () => {
    const { storage } = profile();
    const fields = [schema[0], { ...schema[1], reorderable: false }, schema[2]];
    const columns = open(storage, "people", fields);
    columns.toggle("name");
    columns.move("email", "name");
    columns.move("name", "email");
    assert.deepEqual(ids(columns), ["name", "email"]);
    columns.move("phone", "name");
    assert.deepEqual(order(columns), ["phone", "email", "name"]);
    pluginColumnPreferences(storage, "plugin").write("people", { version: 1, order: ["email", "phone", "name"], hidden: ["name"] });
    assert.deepEqual(ids(open(storage, "people", fields)), ["phone", "email", "name"]);
    const single = open(storage, "other", [schema[1]]);
    single.toggle("email");
    assert.deepEqual(ids(single), ["email"]);
});

test("schema upgrades keep user order, translate titles, migrate IDs and append new fields", () => {
    const { storage } = profile();
    const columns = open(storage);
    columns.move("phone", "name");
    columns.toggle("email");
    const updated = open(storage, "people", [
        { id: "job", title: "Job" },
        { id: "mail", previousIds: ["email"], title: "Почта" },
        { ...schema[0], title: "Имя" },
        { id: "company", title: "Company", defaultVisible: false },
        schema[2],
    ]);
    assert.deepEqual(order(updated), ["phone", "name", "mail", "job", "company"]);
    assert.deepEqual(ids(updated), ["name", "job"]);
    assert.equal(updated.visible[0].title, "Имя");
    updated.toggle("phone");
    const removed = open(storage, "people", [schema[0], schema[2]]);
    assert.deepEqual(ids(removed), ["phone", "name"]);
});

test("malformed layouts, unknown versions and storage errors leave the table usable", () => {
    const { storage, values } = profile();
    open(storage).toggle("email");
    const [key] = values.keys();
    for (const raw of ["{", "null", "[]", ...[
        { version: 1, order: ["email", "email"], hidden: ["email"] },
        { version: 2, order: ["email", "name"], hidden: [] },
        { version: 1, order: [1, null], hidden: {} },
    ].map(people => JSON.stringify({ people }))]) {
        values.set(key, raw);
        assert.deepEqual(ids(open(storage)), ["name", "email"]);
    }
    const fail = () => { throw new Error("unavailable"); };
    const columns = open({ getItem: fail, setItem: fail, removeItem: fail });
    columns.toggle("phone");
    assert.deepEqual(ids(columns), ["name", "email", "phone"]);
    columns.reset();
    assert.deepEqual(ids(columns), ["name", "email"]);
});

test("interleaved writes and resets are isolated by plugin and table ID", () => {
    const { storage } = profile();
    const people = open(storage);
    const companies = open(storage, "organizations");
    people.toggle("email");
    companies.toggle("phone");
    assert.deepEqual(ids(open(storage)), ["name"]);
    assert.deepEqual(ids(open(storage, "organizations")), ["name", "email", "phone"]);
    assert.deepEqual(ids(open(storage, "people", schema, "another")), ["name", "email"]);
    people.reset();
    assert.deepEqual(ids(open(storage, "organizations")), ["name", "email", "phone"]);
});

test("DataTable preserves sort, selected rows and outer controls when columns change", async t => {
    const { createServer } = await import("vite");
    const server = await createServer({
        root: new URL("../", import.meta.url).pathname,
        server: { middlewareMode: true, hmr: false, watch: null },
        optimizeDeps: { noDiscovery: true },
    });
    t.after(() => server.close());
    const { render } = await server.ssrLoadModule("svelte/server");
    const { createRawSnippet } = await server.ssrLoadModule("svelte");
    const { default: DataTable } = await server.ssrLoadModule("/@fs/" +
        new URL("./data-table.svelte", source).pathname);
    const columns = createTableColumns("people", () => schema);
    const cell = createRawSnippet(() => ({ render: () => "<span>value</span>" }));
    const props = {
        items: [{ id: "ada" }, { id: "alan" }], keyOf: item => item.id, cell,
        selection: { label: "Select", render: cell }, actions: { label: "Actions", render: cell },
        sort: { column: "name", direction: "descending" }, sortBy: () => assert.fail("unexpected sort"),
        selected: item => item.id === "ada",
    };
    function check(expected) {
        const { body } = render(DataTable, { props: { ...props, columns: columns.visible } });
        assert.deepEqual([...body.matchAll(/data-column-id="([^"]+)"/g)].map(match => match[1]), expected);
        assert.match(body, /aria-sort="descending"/);
        assert.equal(body.match(/data-selected="true"/g)?.length, 1);
        const header = body.match(/<thead[^>]*>(.*?)<\/thead>/s)[1];
        assert.match(header, /selection-control.*aria-sort="descending".*actions-control/s);
    }
    check(["name", "email"]);
    columns.move("email", "name");
    columns.toggle("phone");
    check(["email", "name", "phone"]);
    columns.toggle("email");
    check(["name", "phone"]);
});
