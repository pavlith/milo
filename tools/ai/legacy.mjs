import { existsSync, readFileSync } from "node:fs";
import { posix, resolve } from "node:path";
import { git } from "./changes.mjs";

const sourceFile = /\.(?:[cm]?[jt]sx?|svelte|css|html)$/;
const candidateFile = /^(?:pkgs\/[^/]+\/src\/|frontend\/src\/|plugins\/[^/]+\/(?:frontend\/src\/|shared\/|mobile\/)|sdk\/typescript\/).*\.(?:ts|svelte|css)$/;
const testFile = /(?:^|\/)(?:tests?|__tests__)(?:\/|$)|\.(?:test|spec)\./;
const manifestFile = /^(?:frontend|pkgs\/[^/]+|plugins\/[^/]+\/frontend|sdk\/typescript)\/package\.json$/;

function literals(source) {
    // Deliberately conservative: accept quoted paths outside imports too (e.g.
    // HTML, CSS, test fixtures and manifest-driven registration).
    return Array.from(source.matchAll(/(["'])([^"'\r\n]+)\1/g), match => match[2]);
}

function strings(value) {
    if (typeof value === "string") return [value];
    if (value && typeof value === "object") return Object.values(value).flatMap(strings);
    return [];
}

function packageName(specifier) {
    return specifier.split("/").slice(0, specifier.startsWith("@") ? 2 : 1).join("/");
}

function owns(dir, path) {
    const prefix = dir.replace(/\/frontend$/, "");
    return path.startsWith(dir + "/") ||
        (dir.startsWith("plugins/") && path.startsWith(prefix + "/") && !path.includes("/backend/"));
}

export function inventory(files, read) {
    const paths = new Set(files);
    const packages = new Map();
    const protectedFiles = new Set();
    const exportsUsed = new Set();
    const incoming = new Map();
    const runtimeIncoming = new Map();
    const depsUsed = new Map();
    const protect = (dir, target) => {
        if (!target.startsWith("./")) return;
        const path = posix.join(dir, target);
        if (!path.includes("*")) {
            protectedFiles.add(path);
            return;
        }
        const [prefix, suffix] = path.split("*");
        for (const file of paths) {
            if (file.startsWith(prefix) && file.endsWith(suffix)) protectedFiles.add(file);
        }
    };
    for (const path of paths) {
        if (!manifestFile.test(path)) continue;
        const pkg = JSON.parse(read(path));
        const dir = posix.dirname(path);
        packages.set(pkg.name, { dir, pkg });
        for (const target of strings([pkg.exports, pkg.imports, pkg.main, pkg.module, pkg.types, pkg.bin])) protect(dir, target);
    }
    const add = (file, from) => {
        if (!paths.has(file) || from === file) return;
        for (const map of testFile.test(from) ? [incoming] : [incoming, runtimeIncoming]) {
            if (!map.has(file)) map.set(file, new Set());
            map.get(file).add(from);
        }
    };
    const relativeTarget = (path, from) => {
        const base = posix.normalize(path);
        for (const file of [base, base + ".ts", base + ".js", base + ".svelte", base + ".css",
            base + ".svelte.ts", base.replace(/\.js$/, ".ts"), base + "/index.ts", base + "/index.js"]) add(file, from);
    };
    for (const from of paths) {
        if (!sourceFile.test(from) && !from.endsWith("/package.json")) continue;
        if (from.startsWith("frontend/bindings/")) continue;
        const values = new Set(literals(read(from)));
        for (const specifier of values) {
            const clean = specifier.split("?")[0];
            if (clean.startsWith(".")) relativeTarget(posix.join(posix.dirname(from), clean), from);
            else if (clean.startsWith("$lib/")) relativeTarget("frontend/src/lib/" + clean.slice(5), from);
            else if (clean.startsWith("/src/") && from.startsWith("frontend/")) relativeTarget("frontend" + clean, from);
            else if (paths.has(clean)) add(clean, from);
            const name = packageName(clean);
            const entry = packages.get(name);
            if (entry && !from.endsWith("/package.json")) {
                const key = clean === name ? "." : "." + clean.slice(name.length);
                if (Object.hasOwn(entry.pkg.exports ?? {}, key)) exportsUsed.add(name + ":" + key);
            }
            if (!from.endsWith("/package.json")) {
                for (const [owner, { dir }] of packages) {
                    if (owns(dir, from) || (dir === "frontend" && from.includes("/mobile/"))) {
                        if (!depsUsed.has(owner)) depsUsed.set(owner, new Set());
                        depsUsed.get(owner).add(name);
                    }
                }
            }
        }
    }
    const candidates = [...paths].filter(path => candidateFile.test(path) && !testFile.test(path) &&
        !path.endsWith(".d.ts") && !/(?:^|\/)(?:main|app)\.(?:ts|svelte)$/.test(path) && !protectedFiles.has(path));
    const unreferenced = candidates.filter(path => !incoming.has(path)).sort();
    const testOnly = candidates.filter(path => incoming.has(path) && !runtimeIncoming.has(path)).sort();
    const legacySvelte = [...paths].filter(path => candidateFile.test(path) && path.endsWith(".svelte") &&
        /^\s*(?:\$:\s|export\s+let\s)/m.test(read(path))).sort();
    const unusedEntrypoints = [];
    const unusedDependencies = [];
    for (const [name, { pkg }] of packages) {
        for (const key of Object.keys(pkg.exports ?? {})) {
            if (!key.includes("*") && !exportsUsed.has(name + ":" + key)) unusedEntrypoints.push(name + ":" + key);
        }
        for (const dependency of Object.keys(pkg.dependencies ?? {})) {
            if (!depsUsed.get(name)?.has(dependency)) unusedDependencies.push(name + " -> " + dependency);
        }
    }
    return { unreferenced, testOnly, unusedEntrypoints: unusedEntrypoints.sort(), unusedDependencies: unusedDependencies.sort(), legacySvelte };
}

function main() {
    const root = resolve(import.meta.dirname, "../..");
    const files = [...new Set(git(root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").split("\0").filter(Boolean))]
        .filter(path => existsSync(resolve(root, path)));
    const result = inventory(files, path => readFileSync(resolve(root, path), "utf8"));
    console.log("Legacy inventory (static literal references; advisory only, no deletion)");
    for (const [label, items] of Object.entries(result)) {
        console.log("\n" + label + " (" + items.length + ")");
        for (const item of items) console.log("  " + item);
    }
    console.log("\nReview computed paths, package consumers, generated inputs, CSS/build usage and platform registrations before removal.");
}

if (process.argv[1] && resolve(process.argv[1]) === import.meta.filename) main();
