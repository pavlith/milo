import { execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../../", import.meta.url));
const temporary = mkdtempSync(join(tmpdir(), "milo-ide-package-"));
const json = path => JSON.parse(readFileSync(path, "utf8"));
const run = (args, cwd = root) => execFileSync("pnpm", args, { cwd, encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] });
try {
    const overrides = {};
    for (const name of ["theme", "ui", "data-contract", "view", "ide"]) {
        const path = join(root, "pkgs", name);
        const manifest = json(join(path, "package.json"));
        const archive = join(temporary, name + ".tgz");
        run(["pack", "--out", archive], path);
        overrides[manifest.name] = "file:" + archive;
    }
    const version = name => json(join(root, "pkgs/ide/node_modules", name, "package.json")).version;
    writeFileSync(join(temporary, "package.json"), JSON.stringify({
        name: "ide-external-consumer", private: true, type: "module",
        packageManager: json(join(root, "package.json")).packageManager,
        dependencies: { "@pavlith/ide": overrides["@pavlith/ide"], svelte: version("svelte") },
        devDependencies: { vite: version("vite"), "@sveltejs/vite-plugin-svelte": version("@sveltejs/vite-plugin-svelte") },
    }, null, 2));
    const store = dirname(run(["store", "path"]).trim());
    writeFileSync(join(temporary, "pnpm-workspace.yaml"),
        `packageImportMethod: copy\nstoreDir: ${JSON.stringify(store)}\noverrides:\n` +
        Object.entries(overrides).map(([name, path]) => `  ${JSON.stringify(name)}: ${JSON.stringify(path)}\n`).join(""));
    writeFileSync(join(temporary, "index.html"), '<html><body><main id="app"></main><script type="module" src="/main.js"></script></body></html>');
    writeFileSync(join(temporary, "main.js"), 'import { mount } from "svelte"; import App from "./App.svelte"; mount(App, {target: document.getElementById("app")});');
    writeFileSync(join(temporary, "App.svelte"), `<script>
import Renderer from '@pavlith/ide/layout/renderer';
import { EditorRegistry, EditorManager } from '@pavlith/ide/runtime';
const manager = new EditorManager(new EditorRegistry());
</script>
{#snippet region(id)}<p>{id}</p>{/snippet}
<Renderer node={manager.layout.root} renderRegion={region} registerGroup={() => () => {}} />`);
    writeFileSync(join(temporary, "vite.config.js"), 'import { defineConfig } from "vite"; import { svelte } from "@sveltejs/vite-plugin-svelte"; export default defineConfig({plugins: [svelte()]});');
    run(["install", "--offline", "--ignore-scripts"], temporary);
    run(["exec", "vite", "build"], temporary);
    console.log("IDE tarballs: isolated Svelte consumer build passed");
} catch (error) {
    console.error(([error.stdout, error.stderr].filter(Boolean).map(value => value.toString()).join("\n") || error.message).slice(-6000));
    process.exitCode = 1;
} finally {
    rmSync(temporary, { recursive: true, force: true });
}
