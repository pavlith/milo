import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, extname, isAbsolute, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import ts from "typescript";

const root = fileURLToPath(new URL("../../", import.meta.url));
const domainPackages = new Map([["@milo-platform/frontend", "frontend"]]);
for (const area of ["plugins", "examples"]) {
    for (const dir of readdirSync(resolve(root, area), { withFileTypes: true }).filter(entry => entry.isDirectory())) {
        const manifest = resolve(root, area, dir.name, "frontend/package.json");
        if (existsSync(manifest)) domainPackages.set(JSON.parse(readFileSync(manifest, "utf8")).name, area + "/" + dir.name);
    }
}

function areaOf(file, specifier) {
    if (specifier === "$lib" || specifier.startsWith("$lib/")) return "frontend";
    if (/^@wailsio\/runtime(?:\/|$)/.test(specifier)) return "native";
    if (specifier.startsWith("@hcengineering/")) return "huly";
    for (const [name, area] of domainPackages) {
        if (specifier === name || specifier.startsWith(name + "/")) return area;
    }
    if (!specifier.startsWith(".") && !isAbsolute(specifier)) return undefined;
    const [area, packageName] = relative(root, resolve(dirname(file), specifier)).split(sep);
    return ["plugins", "examples", "sdk"].includes(area) ? area + "/" + packageName : area;
}

function forbidden(file, specifier) {
    const source = relative(root, file).split(sep);
    const target = areaOf(file, specifier);
    if (!target) return false;
    if (target === "huly") return true;
    const domain = target.startsWith("plugins/") || target.startsWith("examples/");
    const host = target === "frontend" || target === "native";
    if (source[0] === "pkgs" || source[0] === "sdk") return domain || host;
    if (source[0] === "frontend") {
        return target === "sdk/typescript" || (domain &&
            source.join("/") !== "frontend/src/lib/workbench/mobile/extensions.ts");
    }
    if (source[0] === "plugins") {
        const own = source.slice(0, 2).join("/");
        return target === "sdk/typescript" || (domain && target !== own) || (host && source[2] !== "mobile");
    }
    return false;
}

function imports(file, source) {
    if (extname(file) === ".css") {
        return Array.from(source.matchAll(/@import\s+(?:url\(\s*)?["']([^"']+)["']/g), match => match[1]);
    }
    const scripts = file.endsWith(".svelte")
        ? Array.from(source.matchAll(/<script\b[^>]*>([\s\S]*?)<\/script>/g), match => match[1])
        : [source];
    return scripts.flatMap(script => ts.preProcessFile(script, true, true).importedFiles.map(entry => entry.fileName));
}

test("package boundary detection covers host aliases, package names, SDK paths and trusted Android composition", () => {
    const generic = resolve(root, "pkgs/workbench/model/test.ts");
    for (const specifier of ["$lib/platform/types", "@wailsio/runtime", "@milo-platform/frontend",
        "../../../frontend/bindings/events/index", "../../../plugins/mail/shared/client", "@milo-platform/task-ui",
        "../../../examples/hello-world/i18n", "@hcengineering/core"]) {
        assert.equal(forbidden(generic, specifier), true, specifier);
    }
    for (const specifier of ["./text.ts", "../../ui/labels.ts", "@milo-platform/ui/button", "svelte/store"]) {
        assert.equal(forbidden(generic, specifier), false, specifier);
    }
    const source = 'import type { Foo } from "$lib/foo"; export { Bar } from "./bar"; const x = import("@wailsio/runtime");';
    assert.deepEqual(imports(generic, source), ["$lib/foo", "./bar", "@wailsio/runtime"]);

    const plugin = resolve(root, "plugins/task/shared/client.ts");
    assert.equal(forbidden(plugin, "../../../sdk/typescript/workspace"), true);
    assert.equal(forbidden(plugin, "@milo-platform/extension-ui/workspace"), false);
    assert.equal(forbidden(plugin, "../../drive/shared/client"), true);
    assert.equal(forbidden(plugin, "$lib/platform/extensions"), true);
    assert.equal(forbidden(resolve(root, "plugins/task/mobile/surface.svelte"), "$lib/platform/extensions"), false);
    assert.equal(forbidden(resolve(root, "frontend/src/lib/workbench/mobile/extensions.ts"), "@milo-platform/task-ui"), false);
});

test("shared packages, plugins and host composition preserve their source boundaries", () => {
    const violations = [];
    function walk(dir) {
        for (const entry of readdirSync(dir, { withFileTypes: true })) {
            if (["node_modules", "dist", "build", ".git"].includes(entry.name)) continue;
            const file = resolve(dir, entry.name);
            if (entry.isDirectory()) walk(file);
            else if (entry.isFile() && /\.(?:ts|js|mjs|svelte|css)$/.test(file)) {
                for (const specifier of imports(file, readFileSync(file, "utf8"))) {
                    if (forbidden(file, specifier)) violations.push(relative(root, file) + " -> " + specifier);
                }
            } else if (entry.isFile() && entry.name === "package.json") {
                const pkg = JSON.parse(readFileSync(file, "utf8"));
                for (const name of Object.keys({ ...pkg.dependencies, ...pkg.devDependencies, ...pkg.peerDependencies, ...pkg.optionalDependencies })) {
                    if (forbidden(file, name)) violations.push(relative(root, file) + " -> " + name);
                }
            }
        }
    }
    for (const directory of ["pkgs", "sdk/typescript", "plugins", "frontend/src"]) walk(resolve(root, directory));
    assert.deepEqual(violations, []);
});
