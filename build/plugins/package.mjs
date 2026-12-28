import { execFileSync } from "node:child_process";
import { chmod, copyFile, lstat, mkdir, mkdtemp, readdir, rename, rm } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { maxFrontendBytes, readPackageManifest } from "./manifest.mjs";

const root = resolve(import.meta.dirname, "../..");
const output = resolve("dist/package");
const manifest = await readPackageManifest(".");
const binary = manifest.binary && join("dist/backend/linux-amd64", manifest.asset);
const editorSource = process.argv.includes("--editor-source");
const editorFiles = ["licenses/EPL-2.0.txt", "licenses/MIT.txt", "NOTICE.md", "package.json", "src/document.ts", "src/adapter.ts", "src/blocks.ts", "src/index.ts", "src/schema.ts",
    "src/extensions.ts", "src/slash-commands.ts", "src/block-actions.ts", "src/block-clipboard.ts", "src/collection-node-view.ts",
    "src/reference-node-view.ts", "src/outline.ts", "src/math-render.ts", "src/math.ts", "src/text-editor.svelte"];
const editorSourcePath = file => join("licenses/editor/source", file);

async function verify(directory) {
    for (const file of ["manifest.json", ...(binary ? [manifest.binary, "licenses/go/LICENSE"] : []), manifest.html, ...manifest.locales, "LICENSE",
        "licenses/frontend.md", "licenses/tailwindcss.txt",
        ...(editorSource ? editorFiles.map(editorSourcePath) : [])]) {
        const info = await lstat(join(directory, file));
        if (!info.isFile() || !info.size) throw new Error("Missing, empty or non-regular plugin package file: " + file);
        if (file === manifest.binary && (info.mode & 0o111) === 0) throw new Error("Plugin backend is not executable");
        if (file === manifest.html && info.size > maxFrontendBytes) throw new Error(`Plugin HTML exceeds the host limit of ${maxFrontendBytes / (1024 * 1024)} MiB`);
    }
    if (binary) {
        const build = execFileSync("go", ["version", "-m", join(directory, manifest.binary)], { encoding: "utf8" });
        const settings = new Set(build.split("\n").filter(line => line.startsWith("\tbuild\t")).map(line => line.slice(7)));
        if (!settings.has("GOOS=linux") || !settings.has("GOARCH=amd64"))
            throw new Error("Plugin backend must target Linux amd64");
    }

    let count = 0;
    let size = 0;
    const pending = [directory];
    while (pending.length) {
        const parent = pending.pop();
        for (const name of await readdir(parent)) {
            const path = join(parent, name);
            const info = await lstat(path);
            if (info.isDirectory()) pending.push(path);
            else if (info.isFile()) size += info.size;
            else throw new Error("Unexpected plugin package entry: " + path);
            if (++count > 512 || size > 64 * 1024 * 1024) throw new Error("Plugin package exceeds the host limit");
        }
    }
}

async function assemble() {
    await mkdir("dist", { recursive: true });
    const staging = await mkdtemp("dist/.package-");
    let preserveStaging = false;
    try {
        const next = join(staging, "next");
        async function copy(source, destination) {
            const path = join(next, destination);
            await mkdir(dirname(path), { recursive: true });
            await copyFile(source, path);
        }
        await Promise.all([
            copy("manifest.json", "manifest.json"),
            ...manifest.locales.map(locale => copy(locale, locale)),
            ...(binary ? [copy(binary, manifest.binary)] : []),
            copy("frontend/dist/index.html", manifest.html),
            copy("frontend/dist/frontend-licenses.md", "licenses/frontend.md"),
            copy("frontend/node_modules/tailwindcss/LICENSE", "licenses/tailwindcss.txt"),
            copy(join(root, "LICENSE"), "LICENSE"),
            ...(editorSource ? editorFiles.map(file => copy(join(root, "pkgs/editor", file), editorSourcePath(file))) : []),
        ]);
        if (binary) {
            await chmod(join(next, manifest.binary), 0o755);
            execFileSync("bash", [join(root, "build/go-licenses.sh"), binary, join(next, "licenses/go")], { stdio: "inherit" });
        }
        await verify(next);

        const previous = join(staging, "previous");
        let backedUp = false;
        try {
            await rename(output, previous);
            backedUp = true;
        } catch (error) {
            if (error.code !== "ENOENT") throw error;
        }
        try {
            await rename(next, output);
        } catch (error) {
            if (backedUp) {
                try { await rename(previous, output); }
                catch (restoreError) {
                    preserveStaging = true;
                    throw new AggregateError([error, restoreError], "Previous package remains at " + resolve(previous));
                }
            }
            throw error;
        }
    } finally {
        if (!preserveStaging) await rm(staging, { recursive: true, force: true });
    }
}

if (process.argv[2] === "--verify") await verify(output);
else await assemble();
console.log("Install " + manifest.name + " from this directory: " + output);
