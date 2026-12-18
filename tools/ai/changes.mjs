import { execFileSync } from "node:child_process";
import { posix } from "node:path";

export const areas = {
    go: "Go/Core/services",
    frontend: "Frontend/Workbench",
    sdk: "SDK/plugins",
    android: "Android",
    linux: "Linux/build",
    ci: "CI",
    docs: "Documentation",
    contracts: "Shared contracts",
    ai: "AI development tooling",
    unknown: "Unknown",
};

export function git(root, ...args) {
    try {
        return execFileSync("git", args, { cwd: root, encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] });
    } catch (error) {
        throw new Error(error.stderr?.trim() || error.message, { cause: error });
    }
}

export function changes(root, base) {
    const queried = [
        ["staged", ["diff", "--cached", "--name-only", "--no-renames"]],
        ["unstaged", ["diff", "--name-only", "--no-renames"]],
        ["untracked", ["ls-files", "--others", "--exclude-standard"]],
    ];
    if (base) {
        const commit = git(root, "rev-parse", "--verify", "--end-of-options", base + "^{commit}").trim();
        queried.push(["committed", ["diff", "--name-only", "--no-renames", commit, "HEAD"]]);
    }
    const files = new Map();
    for (const [source, args] of queried) {
        for (const path of git(root, ...args, "-z", "--").split("\0").filter(Boolean)) {
            if (!files.has(path)) files.set(path, { path, sources: [], areas: classify(path) });
            files.get(path).sources.push(source);
        }
    }
    return [...files.values()].sort((a, b) => a.path.localeCompare(b.path));
}

export function isBinding(path) {
    return path.startsWith("frontend/bindings/") ||
        /^(desktop\/(app|close|host|modules)\.go|services\/[^/]+\/workbench\.go)$/.test(path) ||
        // These packages' service models are exposed through their Workbench adapters.
        /^services\/(action\/action|plugins\/(host|package|services|file_save|integration)|logger\/logger|search\/search|settings\/settings|task\/task)\.go$/.test(path) ||
        /^services\/notification\/notify\.go$/.test(path);
}

export function classify(path) {
    if (path.startsWith("tools/ide/")) return ["frontend", "ci"];
    if (/^(\.agents\/skills\/|tools\/ai\/)|(^|\/)AGENTS\.md$/.test(path) || path === ".gitignore") return ["ai"];
    if (path.startsWith("docs/") || /\.(md|mdx)$/.test(path) || path === "LICENSE") return ["docs"];
    if (path === "Taskfile.yml") return ["ai", "ci"];
    if (path.startsWith("build/plugins/")) return ["ci", "linux", "frontend", "sdk"];
    if (path === "build/go-licenses.sh") return ["ci", "linux"];
    if (["package.json", "pnpm-lock.yaml", "pnpm-workspace.yaml"].includes(path)) return ["frontend", "sdk", "contracts", "ci", "android", "linux"];

    const touched = [];
    if (/^(desktop|core|services|mobile)\//.test(path) || /^[^/]+\.go$/.test(path) || /^go\.(mod|sum)$/.test(path)) touched.push("go");
    if (path.startsWith("frontend/")) touched.push("frontend");
    if (path.startsWith("pkgs/")) touched.push("frontend", "sdk", "contracts", "android", "linux");
    if (/^(sdk|plugins)\//.test(path) || /^services\/plugins\//.test(path) || /^frontend\/src\/lib\/modules\/plugins\//.test(path)) touched.push("sdk");
    if (/^(mobile\/|plugins\/[^/]+\/mobile\/|host_android\.go$|build\/android\/|frontend\/src\/lib\/workbench\/mobile\/|\.github\/workflows\/ci-android\.yml$)/.test(path)) touched.push("android");
    if (/^(build\/linux\/|host_desktop\.go$|desktop\/icon\.|\.github\/workflows\/(ci-linux|release-linux)\.yml$)/.test(path)) touched.push("linux");
    if (/^(\.github\/(workflows|actions)\/|build\/ci\/|\.go-version$|\.node-version$|tools\/perf\.mjs$)/.test(path)) touched.push("ci");
    if (isBinding(path)) touched.push("contracts", "frontend", "android");
    if (/^(mobile\/diagnostics\.go|host_android\.go)$/.test(path)) touched.push("contracts", "frontend");
    if (/^(frontend\/src\/(lib\/workbench\/shared\/|lib\/contributions\.ts$|app\.svelte$|main\.ts$|main\.css$)|wails\.yaml$|main\.go$|assets_[^/]+\.go$|go\.(mod|sum)$)/.test(path)) {
        touched.push("contracts", "frontend", "android", "linux");
    }
    if (path.startsWith("sdk/")) touched.push("contracts");
    if (path.startsWith(".github/actions/") || path.startsWith("build/ci/") || /^\.(go|node)-version$/.test(path)) touched.push("android", "linux");
    if (path === "wails.yaml") touched.push("ci");
    return touched.length ? [...new Set(touched)] : ["unknown"];
}

export function goPackages(files, hasGo) {
    const dirs = [...new Set(files.filter(file => file.areas.includes("go") && file.path.endsWith(".go"))
        .map(file => posix.dirname(file.path)))].filter(hasGo);
    return dirs.map(dir => dir === "." ? "." : "./" + dir).sort();
}
