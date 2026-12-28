import { execFileSync, spawn } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync, rmSync, copyFileSync, realpathSync } from "node:fs";
import { tmpdir } from "node:os";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const root = fileURLToPath(new URL("../../", import.meta.url));
const temporary = mkdtempSync(join(tmpdir(), "milo-ide-package-"));
const json = path => JSON.parse(readFileSync(path, "utf8"));
const run = (args, cwd = root) => execFileSync("pnpm", args, { cwd, encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] });
let server;
let browser;
try {
    const overrides = {};
    for (const name of ["theme", "ui", "data-contract", "view", "ide"]) {
        const path = join(root, "pkgs", name);
        const manifest = json(join(path, "package.json"));
        const archive = join(temporary, name + ".tgz");
        run(["pack", "--out", archive], path);
        overrides[manifest.name] = "file:" + archive;
        if (process.env.IDE_ARTIFACTS) {
            mkdirSync(process.env.IDE_ARTIFACTS, { recursive: true });
            copyFileSync(archive, join(process.env.IDE_ARTIFACTS, name + '.tgz'));
        }
    }
    const version = name => json(join(root, "pkgs/ide/node_modules", name, "package.json")).version;
    writeFileSync(join(temporary, "package.json"), JSON.stringify({
        name: "ide-external-consumer", private: true, type: "module",
        packageManager: json(join(root, "package.json")).packageManager,
        dependencies: { "@pavlith/ide": overrides["@pavlith/ide"], svelte: version("svelte") },
        devDependencies: { vite: version("vite"), "@sveltejs/vite-plugin-svelte": version("@sveltejs/vite-plugin-svelte"), "@tailwindcss/vite": version("@tailwindcss/vite"), tailwindcss: version("tailwindcss"), typescript: version("typescript"), "svelte-check": version("svelte-check") },
    }, null, 2));
    const store = dirname(run(["store", "path"]).trim());
    copyFileSync(join(root, "pkgs/ui/patches/paneforge@1.0.2.patch"), join(temporary, "paneforge.patch"));
    writeFileSync(join(temporary, "pnpm-workspace.yaml"),
        `patchedDependencies:\n  paneforge@1.0.2: paneforge.patch\npackageImportMethod: copy\nstoreDir: ${JSON.stringify(store)}\noverrides:\n` +
        Object.entries(overrides).map(([name, path]) => `  ${JSON.stringify(name)}: ${JSON.stringify(path)}\n`).join(""));
    writeFileSync(join(temporary, "index.html"), '<html><body><main id="app"></main><script type="module" src="/main.js"></script></body></html>');
    writeFileSync(join(temporary, "main.js"), 'import { mount } from "svelte"; import App from "./App.svelte"; mount(App, {target: document.getElementById("app")});');
    writeFileSync(join(temporary, "App.svelte"), `<script lang="ts">
import { Workbench, WorkbenchState, browserWorkspace, type Config } from '@pavlith/ide';
import { createMemoryStorage } from '@pavlith/ide/runtime';
import '@pavlith/ide/style.css';
const config: Config = browserWorkspace(createMemoryStorage());
const bench = new WorkbenchState({ ...config, name: 'Standalone acceptance', files: [{path: 'hello.ts', value: 'const answer = 42;'}, {path: 'second.ts', value: 'export {};'}] });
let calls = $state(0);
bench.runtime.actions.register({ id: 'acceptance.increment', owner: 'acceptance', title: 'Increment', binding: { key: 'k', shift: true, editable: true }, run: () => { calls++; } });
bench.runtime.contributions.menus.register({ id: 'acceptance.menu', owner: 'acceptance', kind: 'section', label: { en: 'Host', ru: 'Хост' } });
bench.runtime.contributions.menus.register({ id: 'acceptance.item', owner: 'acceptance', kind: 'item', parent: 'acceptance.menu', action: 'acceptance.increment' });
</script>
<output aria-label="Canonical dispatches">{calls}</output>
<div style="height: 600px"><Workbench {bench} /></div>`);
    writeFileSync(join(temporary, "tsconfig.json"), JSON.stringify({ compilerOptions: { target: "ES2023", module: "ESNext", moduleResolution: "bundler", strict: true, skipLibCheck: true, allowJs: true, noEmit: true }, include: ["App.svelte"] }));
    writeFileSync(join(temporary, "vite.config.js"), 'import { defineConfig } from "vite"; import { svelte } from "@sveltejs/vite-plugin-svelte"; import tailwindcss from "@tailwindcss/vite"; export default defineConfig({plugins: [svelte(), tailwindcss()]});');
    // Frozen workspace installs may cache payloads without registry metadata.
    run(["install", "--prefer-offline", "--ignore-scripts"], temporary);
    const manifest = json(join(temporary, "node_modules/@pavlith/ide/package.json"));
    for (const [entry, target] of Object.entries(manifest.exports)) {
        const path = typeof target === "string" ? target : target.default;
        if (!path.startsWith("./dist/")) throw Error("Uncompiled published entry: " + entry);
        if (typeof target === "object" && !target.types) throw Error("Missing declarations: " + entry);
    }
    const consumerRequire = createRequire(realpathSync(join(temporary, "node_modules/@pavlith/ide/package.json")));
    const { createWorkbenchRuntime } = await import(pathToFileURL(consumerRequire.resolve("@pavlith/ide/runtime")));
    const runtime = createWorkbenchRuntime({ context: () => ({ layer: "workbench", flags: [] }), report: () => {} });
    await runtime.lifetime.dispose();
    if (readFileSync(consumerRequire.resolve("@milo-platform/ui/patches/paneforge.patch"), "utf8") !== readFileSync(join(temporary, "paneforge.patch"), "utf8")) throw Error("Published PaneForge patch differs");
    run(["exec", "svelte-check", "--tsconfig", "./tsconfig.json"], temporary);
    run(["exec", "vite", "build"], temporary);
    server = spawn("pnpm", ["exec", "vite", "preview", "--host", "127.0.0.1", "--port", "4189", "--strictPort"], { cwd: temporary, stdio: "ignore", detached: true });
    const url = "http://127.0.0.1:4189";
    for (let attempt = 0; ; attempt++) {
        try { const response = await fetch(url); if (response.ok) break; } catch {}
        if (attempt === 100) throw Error("Standalone preview failed to start");
        await new Promise(resolve => setTimeout(resolve, 100));
    }
    const require = createRequire(join(root, "pkgs/ide/package.json"));
    const { chromium, expect } = require("@playwright/test");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage();
    const errors = [];
    page.on("pageerror", error => errors.push(error.message));
    await page.goto(url);
    await page.getByRole("application", {name: "Standalone acceptance"}).waitFor();
    await expect(page.locator(".monaco-editor textarea").first()).toBeFocused();
    await page.getByRole("tab", { name: "hello.ts", exact: true }).waitFor();
    await page.getByRole("menuitem", { name: "Host", exact: true }).click();
    await page.getByRole("menuitem", { name: /Increment/ }).click();
    await expect(page.getByLabel("Canonical dispatches")).toHaveText("1");
    await page.keyboard.press("Control+Shift+K");
    await expect(page.getByLabel("Canonical dispatches")).toHaveText("2");
    const height = await page.getByRole("application").evaluate(element => element.getBoundingClientRect().height);
    if (height < 500) throw Error("Standalone shell styles were not applied");
    await page.keyboard.press("Control+Shift+P");
    const contributedPalette = page.getByRole("dialog", { name: "Command Palette", exact: true });
    await contributedPalette.getByRole("combobox").fill(">Increment");
    await contributedPalette.getByRole("option", { name: /^Increment(?:\s|$)/ }).click();
    await contributedPalette.waitFor({ state: "hidden" });
    await expect(page.getByLabel("Canonical dispatches")).toHaveText("3");
    for (let toggle = 0; toggle < 2; toggle++) {
        await page.keyboard.press("Control+Shift+P");
        const palette = page.getByRole("dialog", { name: "Command Palette", exact: true });
        await palette.getByRole("combobox").fill(">Zen Mode");
        await palette.getByRole("option", { name: "Zen Mode", exact: true }).click();
        await palette.waitFor({ state: "hidden" });
    }
    await page.getByRole("button", { name: "Settings", exact: true }).click();
    await page.getByRole("combobox").first().waitFor();
    if (errors.length) throw Error(errors.join("\n"));
    console.log("IDE tarballs: compiled exports, declarations, portable patch and standalone shell passed");
} catch (error) {
    console.error(([error.stdout, error.stderr].filter(Boolean).map(value => value.toString()).join("\n") || error.message).slice(-6000));
    process.exitCode = 1;
} finally {
    await browser?.close();
    if (server?.pid) { try { process.kill(-server.pid, "SIGTERM"); } catch {} }
    if (process.env.MILO_IDE_KEEP_SMOKE) console.log(temporary);
    else rmSync(temporary, { recursive: true, force: true });
}
