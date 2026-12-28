import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { appearanceColorTokens, colorTokens, normalizeDensity, tooltipDelay } from "@milo-platform/theme/appearance";
import { apiVersion, colorTokens as sdkColorTokens } from "@milo-platform/plugin-ui";

const root = new URL("../../", import.meta.url);
const read = (path) => readFileSync(new URL(path, root), "utf8");
const exportedSource = (specifier) => readFileSync(new URL(import.meta.resolve(specifier)), "utf8");

test("SDK exposes bridge contracts without duplicating canonical UI and CSS", () => {
    assert.equal(apiVersion, "1");
    assert.match(exportedSource("@milo-platform/plugin-ui/ui/surface.svelte"), /onAppearance/);
    const manifest = JSON.parse(read("sdk/typescript/package.json"));
    assert.deepEqual(Object.keys(manifest.exports).sort(), [
        ".", "./data", "./i18n", "./integrations", "./resource", "./ui/surface.svelte", "./view", "./workspace",
    ]);
    assert.equal(manifest.dependencies["@milo-platform/ui"], "workspace:*");
    for (const component of ["button", "avatar", "search-input", "segmented"]) {
        assert.ok(exportedSource("@milo-platform/ui/" + component).trim());
        assert.throws(() => import.meta.resolve("@milo-platform/plugin-ui/ui/" + component + ".svelte"), {
            code: "ERR_PACKAGE_PATH_NOT_EXPORTED",
        });
    }
    for (const path of ["ui/styles.css", "ui/workspace.css", "settings.css"]) {
        assert.throws(() => import.meta.resolve("@milo-platform/plugin-ui/" + path), {
            code: "ERR_PACKAGE_PATH_NOT_EXPORTED",
        });
    }
    for (const path of ["controls.css", "workspace.css", "settings.css"]) {
        assert.ok(exportedSource("@milo-platform/ui/" + path).trim());
    }
});

function cssWithRelativeImports(url) {
    return readFileSync(url, "utf8").replace(/@import "(\.\.?\/[^"]+)";/g, (_, relativePath) =>
        cssWithRelativeImports(new URL(relativePath, url)));
}
const themeTokens = () => cssWithRelativeImports(new URL(import.meta.resolve("@milo-platform/theme/tokens.css")));

test("host and isolated documents load the shared theme", () => {
    assert.match(read("frontend/src/main.css"), /@milo-platform\/theme\/styles\.css/);
    assert.doesNotMatch(read("frontend/src/main.css"), /--background\s*:/);
    assert.match(themeTokens(), /--background:\s*#ffffff/);
    assert.match(themeTokens(), /\.dark\s*\{/);
    assert.match(themeTokens(), /prefers-reduced-motion: reduce/);
    assert.match(cssWithRelativeImports(new URL(import.meta.resolve("@milo-platform/theme/styles.css"))), /@theme inline/);
    assert.match(exportedSource("@milo-platform/theme/plugin.css"), /background: transparent/);
});

test("the public SDK keeps its color tuple and the bridge allowlist references defined tokens", () => {
    assert.equal(sdkColorTokens, colorTokens);
    assert.equal(colorTokens.length, 16);
    const palette = themeTokens();
    for (const token of appearanceColorTokens) assert.match(palette, new RegExp("--" + token + ":"));
    assert.equal(new Set(appearanceColorTokens).size, appearanceColorTokens.length);
    assert.equal(tooltipDelay, 450);
    assert.equal(normalizeDensity("compact"), "compact");
    assert.equal(normalizeDensity("comfortable"), "comfortable");
    assert.equal(normalizeDensity("touch"), "touch");
    assert.equal(normalizeDensity("48px"), undefined);
});

test("theme, UI and view expose explicit source entrypoints", () => {
    for (const pkg of ["theme", "ui", "view"]) {
        const manifest = JSON.parse(read("pkgs/" + pkg + "/package.json"));
        for (const [entry, target] of Object.entries(manifest.exports)) {
            assert.doesNotMatch(entry, /\*/);
            assert.match(target, entry === "./patches/paneforge.patch" ? /^\.\/patches\// : /^\.\/src\//);
            assert.ok(exportedSource(manifest.name + entry.slice(1)).trim());
        }
    }
    for (const [entry, symbol] of [
        ["alert-dialog", "Root"], ["avatar", "Avatar"], ["button", "Button"], ["checkbox", "Checkbox"],
        ["command", "CommandDialog"], ["context-menu", "ContextMenuTrigger"], ["dialog", "Content"], ["dropdown-menu", "DropdownMenuTrigger"],
        ["empty-state", "EmptyState"], ["input", "Input"], ["menubar", "Root"],
        ["popover", "Trigger"], ["progress", "Progress"], ["resizable", "ResizablePaneGroup"], ["search-input", "SearchInput"],
        ["segmented", "Segmented"], ["select", "Select"], ["sidebar", "Provider"], ["sonner", "Toaster"],
        ["switch", "Switch"], ["tabs", "Trigger"], ["textarea", "Textarea"], ["tooltip", "Provider"],
    ]) {
        assert.match(exportedSource("@milo-platform/ui/" + entry), new RegExp("\\b" + symbol + "\\b"), entry);
    }
    assert.throws(() => import.meta.resolve("@milo-platform/ui/src/components/button/button.svelte"), {
        code: "ERR_PACKAGE_PATH_NOT_EXPORTED",
    });
    assert.match(read("frontend/src/main.css"), /@source "\.\.\/\.\.\/pkgs\/ui\/src\/components"/);
});

test("localized UI depends on shared labels rather than host translation imports", () => {
    for (const component of ["dialog/dialog-content.svelte", "command/command-dialog.svelte", "sonner/sonner.svelte"]) {
        const source = read("pkgs/ui/src/components/" + component);
        assert.match(source, /useUILabels/);
        assert.doesNotMatch(source, /\$lib\//);
    }
    for (const shell of ["frontend/src/app.svelte", "frontend/src/lib/workbench/mobile/shell.svelte"]) {
        assert.match(read(shell), /provideWorkbenchUILabels\(\)/);
    }
});


test("UI04 composite entrypoints expose the shared contracts", () => {
    for (const [entry, symbols] of [
        ["toolbar", ["Toolbar", "ToolbarGroup", "ToolbarDivider", "ToolbarSpacer"]],
        ["action-menu", ["ActionMenu", "ActionSheet", "LocalAction", "ActionGroup"]],
        ["confirm-dialog", ["ConfirmDialog"]], ["breadcrumbs", ["Breadcrumbs"]],
        ["section", ["SectionHeader"]], ["form-field", ["FormField"]],
        ["settings", ["SettingsGroup", "SettingsRow"]], ["sidebar/navigation", ["NavigationItem"]],
        ["empty-state", ["EmptyState"]], ["error-state", ["ErrorState"]],
        ["loading-state", ["LoadingState"]], ["inline-status", ["InlineStatus"]],
    ]) {
        const source = exportedSource("@milo-platform/ui/" + entry);
        for (const symbol of symbols) assert.match(source, new RegExp("\\b" + symbol + "\\b"), entry);
    }
    assert.match(exportedSource("@milo-platform/view/selection-toolbar"), /SelectionToolbar/);
});

test("shared forms preserve native label and validation associations", () => {
    const field = read("pkgs/ui/src/composites/form-field/form-field.svelte");
    assert.match(field, /<label\b[^>]*\bfor=\{id\}/);
    assert.match(field, /"aria-describedby": describedBy/);
    assert.match(field, /"aria-invalid": error \? true : undefined/);
    for (const path of [
        "plugins/mail/shared/account-form.svelte", "plugins/mail/shared/smtp-form.svelte",
        "plugins/contact/shared/contact-fields.svelte", "plugins/project/shared/task-editor.svelte",
        "plugins/drive/shared/directory.svelte",
    ]) {
        const source = read(path);
        assert.match(source, /@milo-platform\/ui\/form-field/);
        assert.match(source, /<FormField\b/);
        assert.match(source, /\{#snippet children\((field|control)\)\}/);
    }
    const settings = read("plugins/mail/accounts.svelte");
    assert.match(settings, /<SettingsGroup\b/);
    assert.match(settings, /<SettingsRow>/);
});


test("bottom panels share DataTable with sticky headers and inset feedback", () => {
    const entry = exportedSource("@milo-platform/ui/panel");
    assert.match(entry, /PanelFeedback/);
    const feedback = read("pkgs/ui/src/composites/panel/panel-feedback.svelte");
    for (const component of ["LoadingState", "ErrorState", "EmptyState"]) assert.ok(feedback.includes(component));
    for (const path of ["frontend/src/lib/modules/logger/output.svelte", "frontend/src/lib/modules/task/panel.svelte", "plugins/drive/frontend/src/transfers.svelte"]) {
        const source = read(path);
        const table = source.match(/<DataTable\b[\s\S]*?<\/DataTable>/)?.[0] ?? "";
        assert.match(table, /^\s*sticky\s*$/m);
        assert.match(table, /variant="panel"/);
        assert.match(source, /<PanelFeedback\b[^>]*\binset\b/);
        if (!path.includes("logger/")) {
            assert.match(source, /<Progress\b[\s\S]*?indeterminate=/);
        }
    }
});


test("bottom panel controls share their toolbar, filters, actions and operation status", () => {
    const entry = exportedSource("@milo-platform/ui/panel");
    for (const symbol of ["PanelToolbar", "PanelFilter", "PanelAction", "OperationStatus"]) assert.ok(entry.includes(symbol));
    const action = read("pkgs/ui/src/composites/panel/panel-action.svelte");
    assert.ok(action.includes('aria-label={attributes["aria-label"] ?? label}'));
    assert.ok(action.includes('size={iconOnly ? "icon-xs" : "xs"}'));
    const status = read("pkgs/ui/src/composites/panel/operation-status.svelte");
    for (const state of ["queued", "running", "succeeded", "completed", "failed", "cancelled"]) assert.ok(status.includes(state));
    for (const path of ["frontend/src/lib/modules/logger/output.svelte", "frontend/src/lib/modules/task/panel.svelte", "plugins/drive/frontend/src/transfers.svelte"]) {
        const source = read(path);
        for (const component of ["PanelToolbar", "PanelFilter", "PanelAction"]) assert.ok(source.includes("<" + component));
        if (!path.includes("logger/")) assert.ok(source.includes("<OperationStatus"));
    }
    const transfers = read("plugins/drive/frontend/src/transfers.svelte");
    assert.ok(transfers.includes("jobs?.filter((job) => !filter || job.state === filter)"));
    assert.ok(transfers.includes("noMatchingTransfers"));
    for (const locale of ["en", "ru"]) {
        const strings = JSON.parse(read("plugins/drive/locale/" + locale + ".json"));
        for (const key of ["transferStatus", "allTransferStatuses", "noMatchingTransfers"]) assert.ok(strings[key]);
    }
});


test("AI Elements are shared presentation components with explicit execution callbacks", () => {
    const entry = exportedSource("@milo-platform/ui/ai");
    for (const name of ["Chat", "Message", "Bubble", "PromptInput", "Confirmation", "ToolTrace"]) assert.ok(entry.includes(name));
    const assistant = read("frontend/src/lib/modules/agent/assistant.svelte");
    assert.ok(assistant.includes('@milo-platform/ui/ai'));
    for (const name of ["Chat", "ChatMessage", "PromptInput", "Confirmation", "ToolTrace"]) assert.ok(assistant.includes("<" + name));
    const prompt = read("pkgs/ui/src/composites/ai/prompt-input.svelte");
    assert.ok(prompt.includes("<InputGroup.Textarea"));
    assert.ok(prompt.includes("!event.isComposing"));
    assert.ok(prompt.includes("!event.shiftKey"));
    const confirmation = read("pkgs/ui/src/composites/ai/confirmation.svelte");
    assert.ok(confirmation.includes("onclick={approve}"));
    assert.ok(confirmation.includes("onclick={reject}"));
    assert.ok(confirmation.includes("{detail}"));
    for (const name of ["chat", "prompt-input", "confirmation", "tool-trace"]) {
        const source = read("pkgs/ui/src/composites/ai/" + name + ".svelte");
        assert.ok(!source.includes("@wailsio") && !source.includes("$lib/") && !source.includes("agentAPI") && !source.includes("createToolSession"));
    }
    assert.ok(read("pkgs/ui/licenses/shadcn-svelte-ai.md").includes("MIT License"));
});

test("Plan uses the shared Trace pattern and only prepares an Agent draft", () => {
    const source = read("pkgs/ui/src/composites/ai/plan.svelte");
    assert.ok(exportedSource("@milo-platform/ui/ai").includes('Plan } from "./plan.svelte"'));
    assert.ok(source.includes("<TraceCollapsible"));
    assert.ok(source.includes('status="pending"'));
    assert.ok(source.includes("onclick={onContinue}"));
    assert.ok(!source.includes("agentAPI") && !source.includes("createToolSession"));
    const assistant = read("frontend/src/lib/modules/agent/assistant.svelte");
    assert.match(assistant, /<AccessSwitcher bind:value=\{mode\}/);
    for (const mode of ["ask", "plan", "agent"]) assert.ok(assistant.includes('{ value: "' + mode + '"'));
    const draft = assistant.slice(assistant.indexOf("function continuePlan("), assistant.indexOf("function newChat("));
    assert.ok(draft.includes('mode = "agent"') && draft.includes("prompt ="));
    assert.ok(!draft.includes("submit()") && !draft.includes("advance(") && !draft.includes(".run("));
});

test("standalone plugins share one canonical stylesheet and source inventory", () => {
    const shared = exportedSource("@milo-platform/ui/plugin.css");
    for (const specifier of ["@milo-platform/theme/plugin.css", "./controls.css", "./workspace.css",
        "../composites/settings/settings.css", "./tailwind.css"]) {
        assert.ok(shared.includes('@import "' + specifier + '";'), specifier);
    }
    for (const directory of ["components", "composites", "feedback"]) {
        assert.ok(shared.includes('@source "../' + directory + '";'), directory);
    }
    for (const plugin of ["contact", "pages", "drive", "mail", "project"]) {
        const styles = read("plugins/" + plugin + "/frontend/src/style.css");
        assert.match(styles, /^@import "tailwindcss";\n@import "@milo-platform\/ui\/plugin\.css";/);
        assert.doesNotMatch(styles, /@import "@milo-platform\/(?:theme\/plugin|ui\/(?:controls|workspace|settings|tailwind))\.css"/);
        assert.doesNotMatch(styles, /@source "[^"]*pkgs\/ui\/src\//);
    }
});
