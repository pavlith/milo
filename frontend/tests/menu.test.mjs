import assert from "node:assert/strict";
import { test } from "node:test";
import { get } from "svelte/store";
import { MenuRegistry } from "@milo-platform/workbench/menu";
import { ActionRegistry } from "@milo-platform/workbench/actions/registry";

const file = { kind: "section", id: "milo.file", owner: "milo", label: "File", order: 10 };
const mail = { kind: "section", id: "example.mail.menu", owner: "example.mail", label: "Mail", order: 20 };

const tools = {
    kind: "group",
    parent: file.id,
    id: "example.tools.group",
    owner: "example.tools",
    label: "Tools",
    order: 20,
};

test("sections and groups accept ordered contributions from independent owners", () => {
    const menu = new MenuRegistry();
    menu.register(mail);
    menu.register(file);
    menu.register(tools);
    menu.register({ kind: "separator", id: "milo.separator", owner: "milo", parent: file.id, order: 10 });
    const submenu = { kind: "submenu", parent: tools.id, id: "example.tools.more", owner: tools.owner, label: "More" };
    menu.register(submenu);
    const item = {
        kind: "item",
        parent: submenu.id,
        id: "example.mail.compose",
        owner: mail.owner,
        label: "Compose",
        action: "example.mail.compose",
    };
    menu.register(item);
    const entries = get(menu);
    assert.deepEqual(entries.get(undefined), [file, mail]);
    assert.deepEqual(
        entries.get(file.id).map(({ kind }) => kind),
        ["separator", "group"]
    );
    assert.deepEqual(entries.get(tools.id), [submenu]);
    assert.deepEqual(entries.get(submenu.id), [item]);
    assert.throws(() => menu.register(item), /Duplicate menu ID/);
    assert.throws(() => menu.register({ ...item, id: "milo.invalid" }), /namespaced/);
    assert.throws(() => menu.register({ ...item, id: "example.mail.invalid", parent: item.id }), /Invalid menu parent/);
});

test("owner cleanup excludes other owners and disposers cannot remove new registrations", () => {
    const menu = new MenuRegistry();
    const disposeFile = menu.register(file);
    menu.register(tools);
    menu.register(mail);
    disposeFile();
    assert.deepEqual(get(menu).get(undefined), [mail]);
    assert.throws(() => menu.register({ ...file, kind: "submenu", parent: tools.id }), /Invalid menu parent/);
    menu.register(file);
    disposeFile();
    assert.deepEqual(get(menu).get(undefined), [file, mail]);
    menu.removeOwner(tools.owner);
    assert.equal(get(menu).get(file.id), undefined);
    menu.unregister(mail.id);
    assert.deepEqual(get(menu).get(undefined), [file]);
});

test("menu and palette dispatch the same pane toggle and menu placement still guards selection", async () => {
    const menu = new MenuRegistry();
    let visible = true;
    let enabled = true;
    let panel = false;
    menu.register({ ...file, enabled: () => enabled });
    const dispose = menu.register({
        kind: "item",
        parent: file.id,
        id: "example.tools.run",
        owner: tools.owner,
        action: "example.tools.toggle-panel",
        visible: () => visible,
    });
    const [item] = get(menu).get(file.id);
    const actions = new ActionRegistry(() => ({ layer: "workbench", flags: ["workbench"] }), assert.fail);
    actions.register({
        id: item.action,
        owner: tools.owner,
        title: "Toggle panel",
        run: () => {
            panel = !panel;
        },
    });
    const selectMenu = () => menu.isEnabled(item) && actions.invoke({ id: item.action }, item.owner);
    const [command] = actions.list();
    await selectMenu();
    assert.equal(panel, true);
    await actions.invoke({ id: command.id });
    assert.equal(panel, false);
    visible = false;
    assert.equal(selectMenu(), false);
    visible = true;
    enabled = false;
    assert.equal(selectMenu(), false);
    enabled = true;
    menu.unregister(file.id);
    assert.equal(selectMenu(), false);
    menu.register(file);
    dispose();
    assert.equal(selectMenu(), false);
    assert.equal(panel, false);
});
