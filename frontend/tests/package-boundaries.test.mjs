import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { isBuiltin } from "node:module";
import { dirname, extname, isAbsolute, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import ts from "typescript";

const root = fileURLToPath(new URL("../../", import.meta.url));
const domainPackages = new Map([["@milo-platform/frontend", "frontend"]]);
const manifests = new Map();
const readManifest = path => JSON.parse(readFileSync(resolve(root, path, "package.json"), "utf8"));
for (const area of ["frontend", "sdk/typescript", ...readdirSync(resolve(root, "pkgs")).map(name => "pkgs/" + name)]) {
    if (existsSync(resolve(root, area, "package.json"))) manifests.set(area, readManifest(area));
}
for (const dir of readdirSync(resolve(root, "plugins"), { withFileTypes: true }).filter(entry => entry.isDirectory())) {
    const path = "plugins/" + dir.name;
    if (!existsSync(resolve(root, path, "frontend/package.json"))) continue;
    const manifest = readManifest(path + "/frontend");
    domainPackages.set(manifest.name, path);
    manifests.set(path, manifest);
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
    return ["plugins", "sdk"].includes(area) ? area + "/" + packageName : area;
}

function forbidden(file, specifier) {
    const source = relative(root, file).split(sep);
    const target = areaOf(file, specifier);
    if (!target) return false;
    if (target === "huly") return true;
    const domain = target.startsWith("plugins/");
    const host = target === "frontend" || target === "native";
    if (source[0] === "pkgs" || source[0] === "sdk") return domain || host;
    if (source[0] === "frontend") {
        return target === "sdk/typescript" || (domain &&
            source.join("/") !== "frontend/src/composition/android-plugins.ts");
    }
    if (source[0] === "plugins") {
        const own = source.slice(0, 2).join("/");
        const bindings = target === "native" || /(?:^|\/)bindings(?:\/|$)/.test(specifier);
        return target === "sdk/typescript" || bindings || (domain && target !== own) || (host && source[2] !== "mobile");
    }
    return false;
}

function scripts(file, source) {
    return file.endsWith(".svelte")
        ? Array.from(source.matchAll(/<script\b[^>]*>([\s\S]*?)<\/script>/g), match => match[1])
        : [source];
}

function imports(file, source) {
    if (extname(file) === ".css") {
        return Array.from(source.matchAll(/@import\s+(?:url\(\s*)?["']([^"']+)["']/g), match => match[1]);
    }
    return scripts(file, source).flatMap(script => ts.preProcessFile(script, true, true).importedFiles.map(entry => entry.fileName));
}

function computedImport(file, source) {
    if (extname(file) === ".css" || !/\bimport\s*[(/]/.test(source)) return false;
    function visit(node) {
        if (ts.isCallExpression(node) && node.expression.kind === ts.SyntaxKind.ImportKeyword) {
            return !node.arguments[0] || !ts.isStringLiteralLike(node.arguments[0]);
        }
        return ts.forEachChild(node, visit);
    }
    return scripts(file, source).some(script => visit(ts.createSourceFile(file, script, ts.ScriptTarget.Latest)));
}

function declarations(pkg) {
    return { ...pkg.dependencies, ...pkg.devDependencies, ...pkg.peerDependencies, ...pkg.optionalDependencies };
}

function packageName(specifier) {
    if (/^(?:[./#$]|[a-z]+:)/i.test(specifier) || isBuiltin(specifier)) return undefined;
    return specifier.split("/").slice(0, specifier.startsWith("@") ? 2 : 1).join("/");
}

function dependencyManifest(file) {
    const [area, member, type] = relative(root, file).split(sep);
    if (area === "frontend") return manifests.get(area);
    // Bundled platform adapters are compiled by the trusted Workbench.
    if (area === "plugins" && type === "mobile") return manifests.get("frontend");
    return manifests.get(area + "/" + member);
}

test("package boundary detection covers host aliases, package names, SDK paths and trusted Android composition", () => {
    const generic = resolve(root, "pkgs/workbench/src/runtime/model/test.ts");
    for (const specifier of ["$lib/platform/types", "@wailsio/runtime", "@milo-platform/frontend",
        "../../../../../frontend/bindings/events/index", "../../../../../plugins/mail/shared/client", "@milo-platform/project-ui",
        "@hcengineering/core"]) {
        assert.equal(forbidden(generic, specifier), true, specifier);
    }
    for (const specifier of ["./text.ts", "../../../../ui/src/internal/labels.ts", "@milo-platform/ui/button", "svelte/store"]) {
        assert.equal(forbidden(generic, specifier), false, specifier);
    }
    const source = 'import type { Foo } from "$lib/foo"; export { Bar } from "./bar"; const x = import("@wailsio/runtime");';
    assert.deepEqual(imports(generic, source), ["$lib/foo", "./bar", "@wailsio/runtime"]);
    assert.equal(computedImport(generic, source), false);
    assert.equal(computedImport(generic, 'const x = import(path);'), true);

    const plugin = resolve(root, "plugins/project/shared/client.ts");
    assert.equal(forbidden(plugin, "../../../sdk/typescript/workspace"), true);
    assert.equal(forbidden(plugin, "@milo-platform/plugin-ui/workspace"), false);
    assert.equal(forbidden(plugin, "../../drive/shared/client"), true);
    assert.equal(forbidden(plugin, "$lib/platform/plugins"), true);
    assert.equal(forbidden(resolve(root, "plugins/project/mobile/surface.svelte"), "$lib/platform/plugins"), false);
    assert.equal(forbidden(resolve(root, "frontend/src/lib/workbench/mobile/plugins.ts"), "@milo-platform/project-ui"), true);
    assert.equal(forbidden(resolve(root, "frontend/src/composition/android-plugins.ts"), "@milo-platform/project-ui"), false);
});

test("shared packages, plugins and host composition preserve source boundaries and declare imports", () => {
    const violations = [];
    const explicitExports = new Map(["pkgs/theme", "pkgs/ui", "pkgs/view", "pkgs/editor", "sdk/typescript"].map(area => {
        const { name, exports } = manifests.get(area);
        return [name, exports];
    }));
    function walk(dir) {
        if (!existsSync(dir)) return;
        for (const entry of readdirSync(dir, { withFileTypes: true })) {
            if (["node_modules", "dist", "build", ".git"].includes(entry.name)) continue;
            const file = resolve(dir, entry.name);
            if (entry.isDirectory()) walk(file);
            else if (entry.isFile() && /\.(?:ts|js|mjs|svelte|css)$/.test(file)) {
                const source = readFileSync(file, "utf8");
                const path = relative(root, file);
                const pkg = dependencyManifest(file);
                if (computedImport(file, source)) violations.push(path + " uses a computed dynamic import");
                for (const specifier of imports(file, source)) {
                    if (forbidden(file, specifier)) violations.push(path + " -> " + specifier);
                    const name = packageName(specifier);
                    if (pkg && name && name !== pkg.name && !Object.hasOwn(declarations(pkg), name)) {
                        violations.push(path + " uses undeclared dependency " + name);
                    }
                    const exports = explicitExports.get(name);
                    if (exports && !Object.hasOwn(exports, "." + specifier.slice(name.length))) {
                        violations.push(path + " uses a private entrypoint " + specifier);
                    }
                }
            } else if (entry.isFile() && entry.name === "package.json") {
                const pkg = JSON.parse(readFileSync(file, "utf8"));
                for (const name of Object.keys(declarations(pkg))) {
                    if (forbidden(file, name)) violations.push(relative(root, file) + " -> " + name);
                }
            }
        }
    }
    for (const directory of ["pkgs", "sdk/typescript", "plugins", "frontend/src"]) walk(resolve(root, directory));
    assert.deepEqual(violations, []);
});

test("workspace package dependencies are declared with workspace versions and form an acyclic graph", () => {
    const packages = new Map([...manifests.values()].map(pkg => [pkg.name, pkg]));
    const visited = new Set();
    const visiting = new Set();
    function visit(name) {
        assert.ok(!visiting.has(name), [...visiting, name].join(" -> "));
        if (visited.has(name)) return;
        visiting.add(name);
        for (const [dependency, version] of Object.entries(declarations(packages.get(name)))) {
            if (!packages.has(dependency)) continue;
            assert.equal(version, "workspace:*", name + " -> " + dependency);
            visit(dependency);
        }
        visiting.delete(name);
        visited.add(name);
    }
    for (const name of packages.keys()) visit(name);
});

test("first-party plugins share the isolated frontend package and SDK contract", () => {
    const names = ["mail", "contact", "drive", "project"];
    const reference = manifests.get("plugins/mail");
    const icons = readManifest(".").devDependencies["@lucide/svelte"];
    for (const name of names) {
        const path = "plugins/" + name;
        const pkg = manifests.get(path);
        assert.equal(pkg.name, "@milo-platform/" + name + "-ui");
        assert.equal(pkg.private, true);
        const dependencies = name === "contact" ? { ...reference.dependencies, "@lucide/svelte": icons } : reference.dependencies;
        assert.deepEqual(pkg.dependencies, dependencies, path);
        assert.deepEqual(pkg.devDependencies, reference.devDependencies, path);
        assert.equal(pkg.scripts.build, reference.scripts.build, path);
        for (const directory of ["frontend", "shared", "mobile", "locale"]) {
            assert.ok(existsSync(resolve(root, path, directory)), path + "/" + directory);
        }
        const manifest = JSON.parse(readFileSync(resolve(root, path, "manifest.json"), "utf8"));
        assert.equal(manifest.id, "pavlith." + (name === "project" ? "task" : name));
        assert.ok(manifest.entrypoints, path);
        for (const locale of ["en", "ru"]) {
            assert.ok(existsSync(resolve(root, path, "locale", locale + ".json")), path + "/" + locale);
        }
    }
});

test("mail compose and read surfaces reuse canonical UI on both platform entrypoints", () => {
    const read = path => readFileSync(resolve(root, "plugins/mail", path), "utf8");
    const composer = read("shared/composer.svelte");
    assert.equal((composer.match(/<FormField\b/g) ?? []).length, 6);
    for (const component of ["Toolbar", "LoadingState", "ErrorState", "InlineStatus"]) {
        assert.ok(composer.includes("<" + component));
    }
    assert.match(composer, /client\.saveDraft\(/);
    assert.match(composer, /job\.start\("send"/);
    const message = read("shared/message.svelte");
    assert.match(message, /<Toolbar\b/);
    assert.match(message, /<FormField\b/);
    assert.match(read("frontend/src/app.svelte"), /\.\.\/\.\.\/shared\/composer\.svelte/);
    assert.match(read("mobile/mailbox.svelte"), /<FormField\b/);
    assert.match(read("mobile/connection.svelte"), /<ErrorState\b/);
});

test("contacts, drive and tasks share editor and collection compositions", () => {
    const surfaces = {
        "contact/shared/channels-editor.svelte": ["Input", "Select", "Button", "fieldset"],
        "contact/shared/groups.svelte": ["GroupForm", "ConfirmDialog", "ListView", "ListItem", "EmptyState"],
        "contact/shared/group-form.svelte": ["FormField", "Input", "ErrorState"],
        "contact/shared/contact-editor.svelte": ["ContactForm", "SectionHeader"],
        "contact/shared/contact-form.svelte": ["ModalForm", "Toolbar"],
        "contact/shared/contact-fields.svelte": ["FormField"],
        "drive/shared/directory.svelte": ["FormField", "Progress", "Toolbar"],
        "drive/shared/file-view.svelte": ["FormField", "Progress", "SectionHeader", "ListView", "PageStatus"],
        "project/shared/task-editor.svelte": ["FormField", "Input", "Toolbar", "SectionHeader", "ConfirmDialog"],
        "project/shared/task-list.svelte": ["Board", "ListView", "DirectoryToolbar", "FilterPopover", "CollectionView"],
    };
    for (const [path, components] of Object.entries(surfaces)) {
        const source = readFileSync(resolve(root, "plugins", path), "utf8");
        for (const component of components) assert.ok(source.includes("<" + component), path + ": " + component);
    }
});

test("first-party plugin entrypoints use shared connection feedback", () => {
    const surface = readFileSync(resolve(root, "sdk/typescript/ui/surface.svelte"), "utf8");
    assert.match(surface, /<LoadingState\b/);
    assert.match(surface, /<ErrorState\b/);
    for (const plugin of ["calendar", "contact", "drive", "mail", "pages", "project"]) {
        const path = plugin + "/frontend/src/app.svelte";
        const source = readFileSync(resolve(root, "plugins", path), "utf8");
        assert.match(source, /<Surface\b[^>]*feedback=/, path);
        assert.doesNotMatch(source, /\.onResources\(/, path);
    }
    const paths = ["mail/mobile/connection.svelte", "contact/mobile/connection.svelte",
        "drive/mobile/surface.svelte", "project/mobile/surface.svelte"];
    for (const path of paths) {
        const source = readFileSync(resolve(root, "plugins", path), "utf8");
        assert.match(source, /<LoadingState\b/, path);
        assert.match(source, /<ErrorState\b/, path);
        if (path.includes("/mobile/")) assert.match(source, /onclick=\{retry\}/, path);
    }
    const picker = readFileSync(resolve(root, "plugins/mail/shared/folder-picker.svelte"), "utf8");
    assert.match(picker, /<FormField\b/);
    const accounts = readFileSync(resolve(root, "plugins/mail/accounts.svelte"), "utf8");
    for (const component of ["LoadingState", "ErrorState", "EmptyState", "InlineStatus"]) {
        assert.ok(accounts.includes("<" + component));
    }
    const avatar = readFileSync(resolve(root, "plugins/contact/shared/editable-avatar.svelte"), "utf8");
    assert.match(avatar, /<FormField\b/);
    assert.match(avatar, /<ErrorState\b/);
    assert.doesNotMatch(avatar, /<AttributeEditor\b/);
});
