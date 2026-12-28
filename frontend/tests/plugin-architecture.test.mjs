import assert from "node:assert/strict";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";

const root = fileURLToPath(new URL("../../", import.meta.url));
const manifests = new Map(["plugins", "examples"].filter(area => existsSync(resolve(root, area))).flatMap(area =>
    readdirSync(resolve(root, area), { withFileTypes: true })
        .filter(entry => entry.isDirectory() && existsSync(resolve(root, area, entry.name, "manifest.json")))
        .map(entry => {
            const path = area + "/" + entry.name;
            return [path, JSON.parse(readFileSync(resolve(root, path, "manifest.json"), "utf8"))];
        })
));
// This exact platform contract is host-owned, not a first-party domain capability.
const platformCapabilities = new Set(["milo.knowledge.resource", "milo.resource.references"]);
const domainIDs = new Set([...manifests.values()].flatMap(manifest => [
    manifest.id,
    ...(manifest.capabilities?.provides ?? []).map(capability => capability.id).filter(id => !platformCapabilities.has(id)),
]));
const bundledUI = "frontend/src/composition/android-plugins.ts";
const linkedGo = new Set(["desktop/linked/pages.go"]);
const bundledGo = new Set(["mobile/bundled/bundled.go", "mobile/bundled/mail.go"]);
// These end-to-end Go fixtures instantiate real plugins; production runtime stays provider-neutral.
const integrationFixtures = new Set([
    "services/agent/domain_content_integration_test.go",
    "services/plugins/contact_mail_test.go",
    "services/plugins/drive_export_test.go",
    "services/plugins/i18n_test.go",
    "desktop/linked/pages_test.go",
]);

function* sources(directory) {
    for (const entry of readdirSync(resolve(root, directory), { withFileTypes: true })) {
        if (["node_modules", "dist", "build"].includes(entry.name)) continue;
        const path = directory + "/" + entry.name;
        if (entry.isDirectory()) yield* sources(path);
        else if (/\.(?:go|ts|svelte)$/.test(path) || entry.name === "go.mod") yield path;
    }
}

test("universal runtime sources contain neither first-party identifiers nor domain imports", () => {
    const violations = [];
    const universal = ["core", "services", "desktop", "frontend/src", "mobile", "pkgs", "sdk"];
    for (const path of universal.flatMap(directory => [...sources(directory)])) {
        const source = readFileSync(resolve(root, path), "utf8");
        if (path === bundledUI || bundledGo.has(path) || linkedGo.has(path) || integrationFixtures.has(path)) continue;
        if (path.endsWith(".go") || path.endsWith("/go.mod")) {
            for (const match of source.matchAll(/github\.com\/pavlith\/milo\/(?:plugins\/|examples\/|mobile\/bundled\b)\S*/g)) {
                violations.push(path + " imports " + match[0]);
            }
        }
        for (const id of domainIDs) {
            if (source.includes(id)) violations.push(path + " embeds " + id);
        }
    }
    assert.deepEqual(violations, []);
});

test("domain bridge methods and retired grants cannot re-enter the host or SDK", () => {
    const forbidden = /\b(?:contact-mail|contactMail|exportDrive|ExportDrive|drive\.export|integration\.contacts|integration\.mail|mail-recipients|add-sender|compose-contact)\b/;
    const paths = ["services/plugins", "sdk", "frontend/src/lib/modules/plugins", "frontend/src/lib/workbench/mobile", "frontend/src/lib/platform"]
        .flatMap(directory => [...sources(directory)]);
    assert.deepEqual(paths.filter(path => !path.endsWith("_test.go") && forbidden.test(readFileSync(resolve(root, path), "utf8"))), []);
});

test("standalone Go packages depend on the SDK without importing host or peer implementations", () => {
    const violations = [];
    for (const owner of manifests.keys()) {
        for (const path of sources(owner)) {
            if (!path.endsWith(".go") && !path.endsWith("/go.mod")) continue;
            const source = readFileSync(resolve(root, path), "utf8");
            for (const [, target] of source.matchAll(/github\.com\/pavlith\/milo\/([a-z0-9_/-]+)/g)) {
                if (target === owner || target.startsWith(owner + "/") || target === "sdk/go" || target.startsWith("sdk/go/")) continue;
                violations.push(path + " -> " + target);
            }
        }
    }
    assert.deepEqual(violations, []);
});

test("Android composes each plugin-owned lazy UI registration once", () => {
    const composition = readFileSync(resolve(root, bundledUI), "utf8");
    const bundled = [];
    for (const [path, manifest] of manifests) {
        const packageEntry = path + "/mobile/contribution.ts";
        const fromComposition = relative(resolve(root, "frontend/src/composition"), resolve(root, packageEntry));
        if (!composition.includes(fromComposition.replace(/\.ts$/, ""))) continue;
        const source = readFileSync(resolve(root, packageEntry), "utf8");
        const owner = manifest.id;
        assert.equal(composition.split(`"${owner}"`).length, 2, owner);
        assert.match(source, /\(\)\s*=>\s*import\("\.\/.+\.svelte"\)/);
        bundled.push(owner);
    }
    const ids = [...composition.matchAll(/^    "([a-z0-9.-]+)":/gm)].map(([, owner]) => owner);
    assert.ok(ids.length > 0);
    assert.deepEqual(ids.sort(), bundled.sort());
});

test("peer resource lookup uses only the canonical capability and shared picker", () => {
    const retired = /contacts\.directory|relationCapabilities|const referenceProviders\s*=|task_links_next/;
    const violations = [];
    for (const [owner, manifest] of manifests) {
        for (const capability of [...(manifest.capabilities?.provides ?? []), ...(manifest.capabilities?.requires ?? [])]) {
            if (retired.test(capability.id)) violations.push(owner + " declares " + capability.id);
        }
        for (const path of sources(owner)) {
            if (path.endsWith("_test.go")) continue;
            const source = readFileSync(resolve(root, path), "utf8");
            if (retired.test(source)) violations.push(path);
        }
    }
    assert.deepEqual(violations, []);
    const desktop = readFileSync(resolve(root, "frontend/src/lib/modules/plugins/frame.svelte"), "utf8");
    const mobile = readFileSync(resolve(root, "frontend/src/lib/workbench/mobile/plugin-client.ts"), "utf8");
    const host = readFileSync(resolve(root, "services/plugins/services.go"), "utf8");
    assert.match(desktop, /"integration\.discover"/);
    assert.match(mobile, /pluginIntegrations\(/);
    assert.match(host, /case integrationDiscover:/);
});

test("workspace manifests use shared build versions and aligned native dependencies", () => {
    const read = path => readFileSync(resolve(root, path), "utf8");
    const shared = new Set([
        "@lucide/svelte", "@sveltejs/vite-plugin-svelte", "@tailwindcss/vite", "@tsconfig/svelte",
        "bits-ui", "paneforge", "svelte", "svelte-check", "svelte-sonner", "tailwindcss",
        "typescript", "vite",
    ]);
    const owners = [...manifests.keys()].filter(path => path.startsWith("plugins/"));
    const packages = [
        ".", "frontend", "sdk/typescript",
        ...readdirSync(resolve(root, "pkgs")).filter(name => existsSync(resolve(root, "pkgs", name, "package.json"))).map(name => "pkgs/" + name),
        ...owners.map(path => path + "/frontend"),
    ];
    for (const dir of packages) {
        const { dependencies, devDependencies } = JSON.parse(read(dir + "/package.json"));
        for (const group of [dependencies, devDependencies]) {
            for (const [name, specifier] of Object.entries(group ?? {})) {
                if (name.startsWith("@milo-platform/")) assert.equal(specifier, "workspace:*", dir + ": " + name);
                if (shared.has(name) || name.startsWith("@tiptap/")) assert.equal(specifier, "catalog:", dir + ": " + name);
            }
        }
    }

    const moduleVersion = (file, module) => read(file).split("\n")
        .map(line => line.trim().split(/\s+/)).find(([name]) => name === module)?.[1];
    const frontend = JSON.parse(read("frontend/package.json"));
    assert.equal("v" + frontend.dependencies["@wailsio/runtime"], moduleVersion("go.mod", "github.com/wailsapp/wails/v3"));
    const sqlite = moduleVersion("go.mod", "modernc.org/sqlite");
    assert.ok(sqlite);
    for (const owner of owners) assert.equal(moduleVersion(owner + "/go.mod", "modernc.org/sqlite"), sqlite, owner);
});
