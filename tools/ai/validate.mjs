import { existsSync, readFileSync, readdirSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, relative, resolve } from "node:path";
import { git } from "./changes.mjs";

const requiredSkills = ["milo-module", "milo-workbench", "milo-extension", "milo-android", "milo-ci"];

function prose(text) {
    return text.replace(/^`{3,}[^\n]*\n[\s\S]*?^`{3,}[^\n]*$/gm, "");
}

function headings(text) {
    const seen = new Map();
    const anchors = new Set();
    for (const match of prose(text).matchAll(/^#{1,6}\s+(.+)$/gm)) {
        const slug = match[1].toLowerCase().replace(/[^\p{L}\p{M}\p{N}\s_-]/gu, "").trim().replace(/ /g, "-");
        const count = seen.get(slug) ?? 0;
        anchors.add(count ? slug + "-" + count : slug);
        seen.set(slug, count + 1);
    }
    return anchors;
}

export function linkErrors(root, files) {
    const errors = [];
    const anchors = new Map();
    for (const file of new Set(files)) {
        const source = resolve(root, file);
        if (!existsSync(source)) continue;
        const text = prose(readFileSync(source, "utf8"));
        for (const match of text.matchAll(/\]\(<?([^\s)>]+)>?(?:\s+"[^"]*")?\)/g)) {
            const link = match[1];
            if (/^(?:[\w+.-]+:|\/\/)/.test(link)) continue;
            const [pathname, fragment] = link.split("#", 2);
            const target = pathname ? resolve(dirname(source), decodeURIComponent(pathname)) : source;
            if (!existsSync(target)) {
                errors.push(`${file}: missing ${link}`);
            } else if (fragment && /\.mdx?$/.test(target)) {
                if (!anchors.has(target)) anchors.set(target, headings(readFileSync(target, "utf8")));
                if (!anchors.get(target).has(decodeURIComponent(fragment))) errors.push(`${file}: missing anchor ${link}`);
            }
        }
    }
    return errors;
}

export function instructionErrors(root) {
    const dir = resolve(root, ".agents/skills");
    const skills = new Set(requiredSkills);
    if (existsSync(dir)) {
        for (const entry of readdirSync(dir, { withFileTypes: true })) {
            if (entry.isDirectory() && entry.name.startsWith("milo-")) skills.add(entry.name);
        }
    }
    const files = ["AGENTS.md"];
    const errors = [];
    if (!existsSync(resolve(root, "AGENTS.md")) || !readFileSync(resolve(root, "AGENTS.md"), "utf8").trim()) {
        errors.push("Missing or empty AGENTS.md");
    }
    for (const name of skills) {
        const file = `.agents/skills/${name}/SKILL.md`;
        files.push(file);
        if (!existsSync(resolve(root, file))) {
            errors.push(`Missing ${file}`);
            continue;
        }
        // Milo skills use two plain YAML scalars and a nonempty Markdown body.
        const match = readFileSync(resolve(root, file), "utf8").match(/^---\r?\nname: ([a-z0-9-]+)\r?\ndescription: ([^#:\r\n][^\r\n]*)\r?\n---\r?\n([\s\S]+)/);
        if (!match || match[1] !== name || /:\s|\s#|^[\s[\]{}&*!|>'"%@\x60?-]/.test(match[2]) || !match[3].trim()) {
            errors.push(`${file}: expected name matching the directory, a plain YAML description and a nonempty body`);
        }
    }
    return [...errors, ...linkErrors(root, files)];
}

async function main(root, kind, files) {
    let errors = [];
    if (kind === "instructions") {
        errors = [...instructionErrors(root), ...linkErrors(root, files.filter(file => file.endsWith("/AGENTS.md")))];
    } else if (kind === "docs") {
        if (files.some(file => !existsSync(resolve(root, file)))) {
            files.push(...git(root, "ls-files", "-z", "--", "*.md", "*.mdx").split("\0").filter(Boolean));
        }
        errors = linkErrors(root, files);
    } else if (kind === "yaml") {
        const require = createRequire(resolve(root, "frontend/package.json"));
        const prettier = require("prettier");
        for (const file of files) {
            try {
                await prettier.format(readFileSync(resolve(root, file), "utf8"), { parser: "yaml" });
            } catch (error) {
                errors.push(`${file}: ${error.message}`);
            }
        }
    } else {
        throw new Error(`Unknown validation kind ${kind}`);
    }
    if (errors.length) {
        for (const error of errors) console.error(error);
        process.exitCode = 1;
    } else {
        console.log(`${kind} validation passed`);
    }
}

if (process.argv[1] && resolve(process.argv[1]) === import.meta.filename) {
    const root = resolve(import.meta.dirname, "../..");
    main(root, process.argv[2], process.argv.slice(3).map(file => relative(root, resolve(root, file)))).catch(error => {
        console.error(error.message);
        process.exitCode = 1;
    });
}
