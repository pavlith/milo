import { existsSync, readdirSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { extname, isAbsolute, join, relative, resolve, sep } from "node:path";

const root = resolve(import.meta.dirname, "../..");
const require = createRequire(join(root, "frontend/package.json"));
const ts = require("typescript");
const { parse: parseSvelte } = require("svelte/compiler");
const locales = ["en", "ru"];
const keyPattern = /^[a-z][a-z0-9._-]{0,127}$/i;
const errors = [];

function fail(file, message) {
    errors.push(`${relative(root, file)}: ${message}`);
}

function json(file) {
    const data = readFileSync(file, "utf8");
    const value = JSON.parse(data);
    // JSON.parse accepts duplicate properties. Use TypeScript's JSON AST to
    // check each object before relying on its parsed value.
    const tree = ts.parseJsonText(file, data);
    function inspect(node) {
        if (ts.isObjectLiteralExpression(node)) {
            const names = new Set();
            for (const property of node.properties) {
                const name = property.name.text;
                if (names.has(name)) fail(file, `duplicate property "${name}"`);
                names.add(name);
            }
        }
        ts.forEachChild(node, inspect);
    }
    inspect(tree);
    return value;
}

function dictionary(file, bounded = false) {
    if (bounded && Buffer.byteLength(readFileSync(file)) > 64 * 1024) fail(file, "dictionary exceeds 64 KiB");
    const data = json(file);
    if (!data || typeof data !== "object" || Array.isArray(data)) {
        fail(file, "expected a JSON object");
        return {};
    }
    for (const [key, text] of Object.entries(data)) {
        if (!keyPattern.test(key) || typeof text !== "string" || !text.trim())
            fail(file, `invalid translation "${key}"`);
    }
    return data;
}

const parameters = (text) => [...new Set(text.match(/\{[0-9]+\}/g) ?? [])].sort().join(" ");

function dictionaries(files, requireRussian) {
    if (!files.en || (requireRussian && !files.ru)) {
        fail(files.en ?? root, "expected an English dictionary and a Russian dictionary for first-party code");
    }
    const en = files.en ? dictionary(files.en) : {};
    if (!files.ru) return en;
    const ru = dictionary(files.ru);
    for (const [key, text] of Object.entries(ru)) {
        if (!Object.hasOwn(en, key)) fail(files.ru, `"${key}" is missing from English`);
        else if (typeof text === "string" && typeof en[key] === "string" && parameters(text) !== parameters(en[key])) {
            fail(files.ru, `interpolation differs for "${key}"`);
        }
    }
    if (requireRussian) {
        for (const key of Object.keys(en)) if (!Object.hasOwn(ru, key)) fail(files.ru, `missing "${key}"`);
    }
    return en;
}

function localeDirectory(dir) {
    const files = {};
    for (const name of readdirSync(dir).filter((entry) => extname(entry) === ".json")) {
        const locale = name.slice(0, -5);
        if (!locales.includes(locale)) fail(join(dir, name), "unsupported locale");
        else files[locale] = join(dir, name);
    }
    return files;
}

function checkManifest(dir, firstParty) {
    const file = join(dir, "manifest.json");
    const manifest = json(file);
    const files = {};
    for (const [locale, name] of Object.entries(manifest.localization ?? {})) {
        if (
            !locales.includes(locale) ||
            typeof name !== "string" ||
            isAbsolute(name) ||
            name.split("/").some((part) => !part || part === "." || part === "..") ||
            /[\\:\0]/.test(name) ||
            extname(name) !== ".json"
        ) {
            fail(file, `invalid localization entry "${locale}"`);
        } else {
            files[locale] = join(dir, name);
            dictionary(files[locale], true);
        }
    }
    const sources = firstParty ? localeDirectory(join(dir, "locale")) : undefined;
    if (sources) {
        for (const locale of locales) {
            if (sources[locale] !== files[locale]) fail(file, `use the plugin's locale/${locale}.json dictionary`);
        }
    }
    const en = Object.keys(files).length || firstParty ? dictionaries(files, firstParty) : {};
    function reference(entry, name) {
        const key = entry[name + "Key"];
        if (key !== undefined && (typeof key !== "string" || !Object.hasOwn(en, key))) {
            fail(file, `unknown ${name} translation "${key}" for "${entry.id}"`);
        }
    }
    reference(manifest, "name");
    reference(manifest, "description");
    for (const provider of manifest.capabilities?.provides ?? []) {
        if (provider.presentation) reference({ id: provider.resourceType, ...provider.presentation }, "title");
    }
    for (const entries of Object.values(manifest.contributes ?? {})) {
        for (const entry of entries) {
            reference(entry, "title");
            reference(entry, "description");
        }
    }
    return en;
}

function references(dir, en, translations) {
    const check = (file, key) => {
        if (!Object.hasOwn(en, key)) fail(file, `unknown translation "${key}"`);
    };
    function inspectSvelte(file, source) {
        function literals(node) {
            if (node?.type === "Literal" && typeof node.value === "string") check(file, node.value);
            if (node?.type === "ConditionalExpression") {
                literals(node.consequent);
                literals(node.alternate);
            }
        }
        function visit(node) {
            if (!node || typeof node !== "object") return;
            if (node.type === "CallExpression" && translations.has(node.callee.name)) literals(node.arguments[0]);
            for (const [key, value] of Object.entries(node)) {
                if (key === "parent" || key === "metadata") continue;
                if (Array.isArray(value)) value.forEach(visit);
                else visit(value);
            }
        }
        const { fragment, instance } = parseSvelte(source, { modern: true, filename: file });
        visit(fragment);
        visit(instance?.content);
    }
    function inspectTS(file, source) {
        function literals(node) {
            if (node && ts.isStringLiteralLike(node)) check(file, node.text);
            if (node && ts.isConditionalExpression(node)) {
                literals(node.whenTrue);
                literals(node.whenFalse);
            }
        }
        function visit(node) {
            if (
                ts.isCallExpression(node) &&
                ts.isIdentifier(node.expression) &&
                translations.has(node.expression.text)
            ) {
                literals(node.arguments[0]);
            }
            ts.forEachChild(node, visit);
        }
        visit(ts.createSourceFile(file, source, ts.ScriptTarget.Latest, false, ts.ScriptKind.TS));
    }
    for (const entry of readdirSync(dir, { withFileTypes: true, recursive: true })) {
        if (!entry.isFile() || ![".svelte", ".ts"].includes(extname(entry.name))) continue;
        const file = join(entry.parentPath, entry.name);
        if (file.split(sep).some((part) => ["node_modules", "dist", "build"].includes(part))) continue;
        const source = readFileSync(file, "utf8");
        if (file.endsWith(".svelte")) inspectSvelte(file, source);
        else inspectTS(file, source);
    }
}

try {
    const args = process.argv.slice(2);
    if (args.length === 2 && args[0] === "--package") {
        checkManifest(resolve(args[1]), false);
    } else if (!args.length) {
        const core = join(root, "frontend/src");
        const en = dictionaries(localeDirectory(join(core, "locale")), true);
        references(core, en, new Set(["$t", "t", "translate"]));
        references(join(root, "pkgs/ide/src/desktop"), en, new Set(["$t", "t", "translate"]));
        references(join(root, "pkgs/ide/src/shared"), en, new Set(["$t", "t", "translate"]));
        references(join(root, "pkgs/ide/src/runtime"), en, new Set(["$t", "t", "translate"]));
        references(join(root, "pkgs/workbench"), en, new Set(["$t", "t", "translate"]));
        // These registries construct keys from stable IDs and enum values.
        const families = {
            "plugins.state": ["disabled", "activating", "active", "failed", "incompatible"],
            "settings.category": ["general", "appearance", "workbench"],
            "settings.option": ["light", "dark", "system", "en", "ru", "debug", "info", "warn", "error"],
            "notify.severity": ["info", "success", "warning", "error"],
            "task.status": ["running", "succeeded", "failed", "cancelled"],
            "workbench.resize": ["primary", "secondary", "panel"],
            "workbench.editor.failed": ["save", "discard"],
            "workbench.search": ["timeout", "failed"],
            "workbench.action": ["missing", "unavailable", "arguments", "failed"],
            "mobile.action": ["missing", "unavailable", "arguments", "failed"],
            "mobile.runtime": ["idle", "testing", "passed", "failed"],
            "mobile.diagnostics.storage": ["idle", "passed", "failed"],
            "mobile.diagnostics.event": ["idle", "testing", "passed", "failed"],
        };
        for (const [prefix, values] of Object.entries(families)) {
            for (const value of values) {
                const key = `${prefix}.${value}`;
                if (!Object.hasOwn(en, key)) fail(join(core, "locale/en.json"), `unknown translation "${key}"`);
            }
        }
        const pluginDirectories = readdirSync(join(root, "plugins"), { withFileTypes: true })
            .filter(entry => entry.isDirectory() && existsSync(join(root, "plugins", entry.name, "manifest.json")))
            .map(entry => "plugins/" + entry.name);
        for (const plugin of pluginDirectories) {
            const dir = join(root, plugin);
            const translations = checkManifest(dir, true);
            for (const folder of ["frontend/src", "mobile", "shared"]) {
                const source = join(dir, folder);
                // Desktop-only plugins do not need mobile or shared sources.
                if (folder !== "frontend/src" && !existsSync(source)) continue;
                references(source, translations, new Set(["t"]));
            }
        }
    } else {
        throw new Error("Usage: node tools/ai/i18n.mjs [--package DIRECTORY]");
    }
} catch (error) {
    errors.push(error.message);
}
if (errors.length) {
    for (const error of [...new Set(errors)]) console.error(error);
    process.exitCode = 1;
} else {
    console.log("Localization validation passed");
}
