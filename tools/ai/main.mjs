import { existsSync, readFileSync } from "node:fs";
import { resolve } from "node:path";
import { areas, changes, git } from "./changes.mjs";
import { listedAreas, verification } from "./checks.mjs";
import { compactRunner, redact } from "./output.mjs";

const root = resolve(import.meta.dirname, "../..");
const branch = () => git(root, "rev-parse", "--abbrev-ref", "HEAD").trim();

function showStages() {
    console.log("Active stages");
    const path = resolve(root, "docs/ROADMAP.md");
    if (!existsSync(path)) {
        console.log("  Roadmap unavailable");
        return;
    }
    const roadmap = readFileSync(path, "utf8");
    const active = [];
    for (const row of roadmap.matchAll(/^\| ([\d.AMDXP]+) \| (.+?) \| ((?:In progress|Implemented;[^|]*pending)[^|]*?) \|/gm)) {
        const title = row[2].replace(/\[([^\]]+)\]\([^)]+\)/, "$1");
        active.push(`  ${row[1]} ${title} — ${row[3]}`);
    }
    console.log(active.length ? active.join("\n") : "  None listed");
}

function context() {
    console.log(`Branch ${redact(branch())}`);
    console.log(`Repository
  desktop/, core/, services/  Go host, lifecycle and built-in services
  frontend/              Host composition, native adapters and bindings
  pkgs/                  Shared theme, UI, view, editor and Workbench packages
  sdk/, plugins/          Public plugin contracts and implementations
  mobile/, host_android.go, build/android/  Android host and packaging
  build/plugins/         Shared plugin build tasks and package validation
  build/linux/, wails.yaml, .github/          Linux packaging and platform CI
  .agents/skills/, tools/ai/                 Codex workflows and tooling
Documentation
  AGENTS.md, CONTRIBUTING.md, docs/README.md       Start here
  docs/ARCHITECTURE.md, docs/MODULES.md            Core contracts
  docs/WORKBENCH.md, docs/PLUGINS.md            UI and plugin contracts
  docs/PACKAGES.md                                Shared package boundaries
  docs/MOBILE.md, docs/CI.md                      Platform verification
  docs/ROADMAP.md, docs/stages/, docs/DEVELOPMENT.md`);
    showStages();
    console.log(`Verification
  task ai:legacy (advisory source inventory)
  task ai:changed [BASE=<ref>]
  task ai:check [BASE=<ref>] [MODE=quick|full]
  task frontend:check | task frontend:test
  task go:test | task go:vet | task sdk:check | task sdk:test
  task contact:verify | task drive:verify | task task:verify
  task test:desktop | task linux:verify
  task --list for build, packaging and CI tasks`);
}

async function main(operation) {
    if (operation === "context") return context();
    const base = process.env.MILO_AI_BASE;
    const files = changes(root, base);
    const labels = listedAreas(files);
    if (operation === "status") {
        console.log(`Branch ${redact(branch())} · ${git(root, "rev-parse", "--short", "HEAD").trim()}`);
        console.log(redact(git(root, "status", "--short", "--untracked-files=all").trimEnd()) || "Clean working tree");
        console.log(`Changed subsystems ${labels.join(", ") || "none"}`);
        return showStages();
    }
    if (operation === "changed") {
        for (const file of files) {
            console.log(`${file.sources.join("+")}  ${redact(JSON.stringify(file.path))}  ${file.areas.map(area => areas[area]).join(", ")}`);
        }
        console.log(`Changed subsystems ${labels.join(", ") || "none"}`);
        return;
    }
    if (operation !== "check") throw new Error(`Unknown operation ${operation}`);

    const mode = process.env.MILO_AI_MODE || "quick";
    if (!["quick", "full"].includes(mode)) throw new Error("MODE must be quick or full");
    const plan = verification(root, files, mode);
    console.log(`Verification ${mode} · ${labels.join(", ") || "no changed subsystems"}`);
    if (labels.includes(areas.unknown)) console.log("Unclassified changes select the conservative verification plan.");
    if (!plan.length) {
        console.log("No changes to verify. Use BASE for committed changes or MODE=full for the shared suite.");
        return;
    }

    const run = compactRunner(root, {
        ...process.env,
        NO_COLOR: "1",
        GOPROXY: "off",
        GOSUMDB: "off",
        GOTOOLCHAIN: "local",
        GOWORK: "off",
        GOFLAGS: [process.env.GOFLAGS, "-mod=readonly"].filter(Boolean).join(" "),
        COREPACK_ENABLE_NETWORK: "0",
        npm_config_manage_package_manager_versions: "false",
    });
    let result = 0;
    for (const check of plan) {
        const code = await run(check);
        result ||= code;
    }
    process.exitCode = result;
}

main(process.argv[2]).catch(error => {
    console.error(redact(error.message));
    process.exitCode = 2;
});
