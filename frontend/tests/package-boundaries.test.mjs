import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { dirname, extname, isAbsolute, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import ts from "typescript";

const root = fileURLToPath(new URL("../../", import.meta.url));
const forbiddenRoots = new Set(["frontend", "plugins", "examples"]);
const forbiddenPackage = /^(?:\$lib(?:\/|$)|@wailsio\/runtime(?:\/|$)|@milo-platform\/(?:frontend|mail-ui|hello-world-ui)(?:\/|$))/;

function forbidden(file, specifier) {
    if (forbiddenPackage.test(specifier)) return true;
    if (!specifier.startsWith(".") && !isAbsolute(specifier)) return false;
    const target = relative(root, resolve(dirname(file), specifier));
    return forbiddenRoots.has(target.split(sep)[0]);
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

test("package boundary detection covers host aliases, native runtime and relative domain imports", () => {
    const file = resolve(root, "pkgs/workbench/model/test.ts");
    for (const specifier of ["$lib/platform/types", "@wailsio/runtime", "@milo-platform/frontend", "../../../frontend/bindings/events/index", "../../../plugins/mail/shared/client", "../../../examples/hello-world/i18n"]) {
        assert.equal(forbidden(file, specifier), true, specifier);
    }
    for (const specifier of ["./text.ts", "../../ui/labels.ts", "@milo-platform/ui/button", "svelte/store"]) {
        assert.equal(forbidden(file, specifier), false, specifier);
    }
    const source = 'import type { Foo } from "$lib/foo"; export { Bar } from "./bar"; const x = import("@wailsio/runtime");';
    assert.deepEqual(imports(file, source), ["$lib/foo", "./bar", "@wailsio/runtime"]);
});

test("shared packages do not depend on host bindings or domain implementations", () => {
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
    walk(resolve(root, "pkgs"));
    assert.deepEqual(violations, []);
});
