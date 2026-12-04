import { existsSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";
import { areas, git, goPackages, isBinding } from "./changes.mjs";

const validate = (kind, ...files) => ["node", "tools/ai/validate.mjs", kind, ...files];
const task = (...args) => ["task", "--exit-code", ...args];
const example = "examples/hello-world";
const portablePlugins = ["contact", "drive", "mail", "task"];

export function checks(files, mode, { exists, hasGo, tracked }) {
    const selected = new Set(files.flatMap(file => file.areas));
    const fallback = selected.has("unknown");
    const full = mode === "full" || fallback;
    const binding = files.some(file => isBinding(file.path)) || fallback;
    const includes = area => selected.has(area);
    const nativeAndroid = binding || files.some(({ path, areas }) => areas.includes("android") &&
        /^(mobile\/|build\/android\/|host_android\.go$|wails\.yaml$|main\.go$|assets_[^/]+\.go$|go\.(mod|sum)$)/.test(path));
    const desktopResources = files.some(({ path, areas }) => areas.includes("linux") &&
        /^(build\/linux\/|host_desktop\.go$|desktop\/icon\.|wails\.yaml$)/.test(path));
    const plan = [];
    const paths = files.map(file => file.path);
    const sharedPluginUI = paths.some(path => /^(pkgs\/(theme|ui|view)\/|sdk\/typescript\/|build\/plugins\/)/.test(path));
    const localSDK = paths.some(path => path.startsWith("sdk/go/"));
    const candidates = fallback ? [...new Set([...tracked(), ...paths])] : paths;
    const scripts = candidates
        .filter(path => /^(build\/|\.github\/|tools\/)/.test(path) && /\.sh$/.test(path) && exists(path));
    const yaml = candidates
        .filter(path => (/^\.github\/(workflows|actions)\/.+\.ya?ml$/.test(path) || path === "wails.yaml") && exists(path));

    if (includes("docs")) {
        const markdown = files.filter(file => file.areas.includes("docs") && /\.mdx?$/.test(file.path)).map(file => file.path);
        plan.push(validate("docs", ...markdown));
    }
    if (includes("ai") || fallback) {
        plan.push(validate("instructions", ...files.filter(file => file.path.endsWith("/AGENTS.md")).map(file => file.path)));
        if (fallback || files.some(file => file.path.startsWith("tools/ai/") || file.path === "Taskfile.yml")) {
            plan.push(["node", "--test", "tools/ai/check.test.mjs"]);
        }
    }
    if (includes("ci") || includes("ai") || fallback) plan.push(task("--offline", "--list-all", "--json"));
    if (yaml.length) plan.push(validate("yaml", ...yaml));
    for (const script of scripts) plan.push(["bash", "-n", "--", script]);
    // The pinned generator cleans the output directory even during a dry run.
    if (binding) plan.push(["wails3", "generate", "bindings", "-ts", "-i", "-dry", "-clean=false"]);
    if (full) {
        plan.push(task("verify:checks"));
    } else {
        if (includes("frontend") || includes("sdk") || paths.includes("tools/ai/i18n.mjs")) plan.push(task("i18n:check"));
        if (includes("frontend") || includes("sdk")) plan.push(task("frontend:check"), task("frontend:test"));
        for (const extension of portablePlugins) {
            if (sharedPluginUI || localSDK || paths.some(path => path.startsWith("plugins/" + extension + "/"))) {
                plan.push(task(extension + ":verify"));
            }
        }
        if (includes("go") || nativeAndroid || includes("sdk")) {
            const packages = new Set(goPackages(files, hasGo));
            if (includes("sdk")) packages.add("./services/plugins");
            if (nativeAndroid) packages.add("./mobile");
            if (files.some(file => file.path.startsWith("core/lifecycle/"))) packages.add("./desktop");
            if (binding || files.some(file => /^go\.(mod|sum)$/.test(file.path)) || !packages.size) {
                plan.push(task("go:test"), task("go:vet"));
            } else {
                plan.push(["go", "test", ...packages], ["go", "vet", ...packages]);
            }
        }
        if (desktopResources) plan.push(task("test:desktop"));
        if (includes("sdk")) plan.push(task("sdk:check"), task("sdk:test"));
    }
    if (includes("sdk") || sharedPluginUI || fallback) {
        plan.push(task("--dir", example, "test"), task("--dir", example, "check"));
    }
    for (const extension of portablePlugins) {
        if (localSDK || paths.some(path => path.startsWith("plugins/" + extension + "/backend/") ||
            path.startsWith("mobile/bundled/"))) plan.push(task(extension + ":android-check"));
    }
    if (nativeAndroid) plan.push(task("android:plan", "ARCH=arm64"));
    return plan;
}

export function verification(root, files, mode) {
    const exists = path => existsSync(join(root, path));
    const hasGo = path => statSync(join(root, path), { throwIfNoEntry: false })?.isDirectory() &&
        readdirSync(join(root, path)).some(file => file.endsWith(".go"));
    const tracked = () => git(root, "ls-files", "-z").split("\0").filter(Boolean);
    return checks(files, mode, { exists, hasGo, tracked });
}

export function listedAreas(files) {
    const present = new Set(files.flatMap(file => file.areas));
    return Object.entries(areas).filter(([id]) => present.has(id)).map(([, label]) => label);
}
