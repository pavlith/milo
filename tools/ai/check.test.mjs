import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { changes, classify, git } from "./changes.mjs";
import { checks } from "./checks.mjs";
import { linkErrors } from "./validate.mjs";
import { inventory } from "./legacy.mjs";

function temporary(t) {
    const root = mkdtempSync(join(tmpdir(), "milo-ai-test-"));
    t.after(() => rmSync(root, { recursive: true, force: true }));
    return root;
}

test("Git detection covers staged, unstaged, untracked, committed and renamed paths", t => {
    const root = temporary(t);
    const run = (...args) => git(root, ...args);
    const write = (file, value = "content\n") => writeFileSync(join(root, file), value);
    run("init", "--quiet");
    for (const dir of ["services/task", "frontend", "docs"]) mkdirSync(join(root, dir), { recursive: true });
    write("services/task/workbench.go");
    write("frontend/old name.svelte");
    run("add", ".");
    const commit = message => run("-c", "user.name=AI test", "-c", "user.email=test@example.invalid",
        "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", message);
    commit("initial");
    write("docs/committed.md");
    run("add", ".");
    commit("second");
    write("services/task/workbench.go", "stage\n");
    run("add", "services/task/workbench.go");
    write("services/task/workbench.go", "worktree\n");
    run("mv", "frontend/old name.svelte", "docs/new name.md");
    write("docs/odd\nname.md");

    const diff = new Map(changes(root, "HEAD^").map(file => [file.path, file]));
    assert.deepEqual(diff.get("services/task/workbench.go").sources, ["staged", "unstaged"]);
    assert.deepEqual(diff.get("frontend/old name.svelte").sources, ["staged"]);
    assert.deepEqual(diff.get("docs/new name.md").sources, ["staged"]);
    assert.deepEqual(diff.get("docs/committed.md").sources, ["committed"]);
    assert.deepEqual(diff.get("docs/odd\nname.md").sources, ["untracked"]);
    assert.equal(changes(root).some(file => file.path === "docs/committed.md"), false);
    assert.throws(() => changes(root, "--not-a-commit"));
});

test("paths classify managed subsystems and cross-platform contracts", () => {
    const examples = {
        "desktop/modules.go": ["go", "contracts", "frontend", "android"],
        "frontend/src/lib/components/command.svelte": ["frontend"],
        "frontend/src/main.ts": ["frontend", "contracts", "android", "linux"],
        "frontend/bindings/events/index.ts": ["frontend", "contracts", "android"],
        "sdk/go/go.mod": ["sdk", "contracts"],
        "mobile/diagnostics.go": ["go", "android", "contracts", "frontend"],
        "build/linux/release.sh": ["linux"],
        ".github/workflows/ci-android.yml": ["android", "ci"],
        "docs/ROADMAP.md": ["docs"],
        ".agents/skills/milo-module/SKILL.md": ["ai"],
        "pkgs/ui/src/components/button/button.svelte": ["frontend", "sdk", "contracts", "android", "linux"],
        "unrecognized/file": ["unknown"],
    };
    for (const [file, expected] of Object.entries(examples)) {
        assert.deepEqual(classify(file).sort(), expected.sort(), file);
    }
});

test("quick, full and fallback plans select applicable read-only checks", () => {
    const repository = {
        exists: path => !path.includes("deleted"),
        hasGo: dir => dir !== "services/deleted",
        tracked: () => [".github/workflows/ci-linux.yml", "build/linux/install.sh"],
    };
    const plan = (paths, mode = "quick") => checks(paths.map(path => ({ path, areas: classify(path) })), mode, repository)
        .map(args => args.join(" "));
    const task = name => "task --exit-code " + name;
    assert.deepEqual(plan([]), []);
    assert.deepEqual(plan(["docs/ROADMAP.md"]), ["node tools/ai/validate.mjs docs docs/ROADMAP.md"]);
    assert.deepEqual(plan(["build/linux/INSTALL.md"]), ["node tools/ai/validate.mjs docs build/linux/INSTALL.md"]);
    assert.deepEqual(plan(["frontend/src/lib/components/command.svelte"]), [task("i18n:check"), task("frontend:check"), task("frontend:test")]);
    assert.deepEqual(plan(["services/task/task_test.go"]), ["go test ./services/task", "go vet ./services/task"]);
    assert.deepEqual(plan(["services/notify/notify_test.go"]), ["go test ./services/notify", "go vet ./services/notify"]);
    assert.deepEqual(plan(["core/lifecycle/manager.go"]), ["go test ./core/lifecycle ./desktop", "go vet ./core/lifecycle ./desktop"]);
    assert.ok(plan(["services/deleted/gone.go"]).includes(task("go:test")));
    assert.deepEqual(plan(["AGENTS.md", ".agents/skills/milo-ci/SKILL.md"]), [
        "node tools/ai/validate.mjs instructions", task("--offline --list-all --json"),
    ]);

    const sdk = plan(["sdk/typescript/index.ts"]);
    assert.ok(sdk.includes(task("sdk:check")));
    assert.ok(sdk.includes(task("i18n:check")));
    assert.ok(plan(["plugins/mail/locale/ru.json"]).includes(task("mail:verify")));
    assert.ok(sdk.includes(task("frontend:test")));
    assert.ok(sdk.includes("go test ./services/plugins"));
    const ide = plan(["pkgs/ide/src/runtime/editors/manager.ts"]);
    assert.ok(ide.includes(task("ide:check")));
    assert.ok(ide.includes(task("ide:test")));
    assert.ok(!ide.some(command => command.startsWith("go ")));
    const theme = plan(["pkgs/theme/src/styles/plugin.css"]);
    assert.ok(theme.includes(task("mail:verify")));
    assert.ok(plan(["sdk/go/local/sqlite.go"]).includes(task("drive:verify")));
    assert.ok(!plan(["mobile/diagnostics.go"]).some(command => command.startsWith("go ")));
    assert.ok(plan(["build/android/apk.sh"]).includes("bash -n -- build/android/apk.sh"));
    assert.ok(plan([".github/workflows/ci-android.yml"]).includes("node tools/ai/validate.mjs yaml .github/workflows/ci-android.yml"));
    assert.ok(!plan([".github/workflows/ci-android.yml"]).includes(task("android:plan ARCH=arm64")));
    assert.ok(plan(["build/linux/install.sh"]).includes(task("test:desktop")));

    const binding = plan(["frontend/bindings/events/index.ts"]);
    for (const command of [task("frontend:check"), task("go:test"),
        "wails3 generate bindings -ts -i -dry -clean=false"]) {
        assert.ok(binding.includes(command), command);
    }
    const full = plan(["mobile/diagnostics.go"], "full");
    assert.ok(full.includes(task("verify:checks")));
    assert.ok(!full.includes("go test ./mobile"));
    const fallback = plan(["mystery.config"]);
    assert.ok(fallback.includes(task("verify:checks")));
    assert.ok(fallback.includes("node tools/ai/validate.mjs yaml .github/workflows/ci-linux.yml"));
    assert.ok(fallback.includes("bash -n -- build/linux/install.sh"));
    for (const command of [...sdk, ...binding, ...full, ...fallback, ...plan(["sdk/go/local/sqlite.go"])]) {
        assert.doesNotMatch(command, /\b(task (bindings|deps|build)|pnpm install|android:(?:build|plan)|android-check|go test \.\/mobile|ci:race)\b/);
    }
});

test("Markdown validation checks relative paths and anchors outside examples", t => {
    const root = temporary(t);
    writeFileSync(join(root, "to.md"), "# Stage 10.1 — Go\n");
    writeFileSync(join(root, "from.md"), "[valid](to.md#stage-101--go) [broken](to.md#absent)\n\n```md\n[x](ignored.md)\n```\n");
    assert.deepEqual(linkErrors(root, ["from.md"]), ["from.md: missing anchor to.md#absent"]);
});

test("compact runner retains bounded diagnostics, redacts credentials and preserves child status", t => {
    const root = temporary(t);
    const module = new URL("./output.mjs", import.meta.url).href;
    const run = (script, token) => spawnSync(process.execPath, ["--input-type=module", "-e", `
        import { compactRunner } from ${JSON.stringify(module)};
        const run = compactRunner(process.cwd(), process.env);
        process.exitCode = await run([process.execPath, "-e", ${JSON.stringify(script)}]);
    `], { cwd: root, encoding: "utf8", env: { ...process.env, MILO_TEST_TOKEN: token } });

    const ok = run('console.log("hidden success details")', "local-test-credential");
    assert.equal(ok.status, 0);
    assert.match(ok.stdout, /OK/);
    // Keep detail generation out of the command label so the output check can distinguish it.
    mkdirSync(join(root, "test"));
    writeFileSync(join(root, "test/command.mjs"), `
        for (let i = 0; i < 40; ++i) console.log("detail-line", i);
        console.log(process.env.MILO_TEST_TOKEN);
        console.log("https://user:test-password@invalid.example/path");
        console.log("-----BEGIN TEST PRIVATE KEY-----");
        console.log("private-material");
        console.log("-----END TEST PRIVATE KEY-----");
        process.exitCode = 37;
    `);
    const failed = run('import("./test/command.mjs")', "local-test-credential");
    assert.equal(failed.status, 37);
    assert.match(failed.stderr, /Failed \(37\)\. Log .+\/logs\/ai\/run-.+\/1\.log/);
    assert.match(failed.stderr, /detail-line 39/);
    assert.doesNotMatch(failed.stderr, /detail-line 1\b|local-test-credential|test-password|private-material/);
    assert.ok(failed.stderr.trimEnd().split("\n").length <= 15);

    const logPath = failed.stderr.match(/Log (.+\.log)/)[1];
    const log = readFileSync(logPath, "utf8");
    assert.match(log, /detail-line 1\b/);
    assert.match(log, /Exit 37/);
    assert.doesNotMatch(log, /local-test-credential|test-password|private-material/);
    assert.equal(statSync(logPath).mode & 0o777, 0o600);
    const successLog = readdirSync(join(root, "logs/ai")).map(dir => readFileSync(join(root, "logs/ai", dir, "1.log"), "utf8"))
        .find(content => content.includes("Exit 0"));
    assert.match(successLog, /\nhidden success details\n/);
    assert.doesNotMatch(ok.stdout, /\nhidden success details\n/);
});

test("legacy inventory preserves entrypoints, recognizes literal references and separates test-only files", () => {
    const files = {
        "pkgs/ui/package.json": JSON.stringify({ name: "@milo-platform/ui", exports: {
            "./button": "./src/button.svelte", "./wild/*": "./src/wild/*.ts", "./future": "./src/future.ts",
        }, dependencies: { "bits-ui": "1", unused: "1" } }),
        "pkgs/ui/src/button.svelte": '<script>import { Button } from "bits-ui"; import "./used";</script><style>@import "./style.css";</style>',
        "pkgs/ui/src/used.ts": "",
        "pkgs/ui/src/style.css": "",
        "pkgs/ui/src/wild/item.ts": "",
        "pkgs/ui/src/future.ts": "",
        "pkgs/ui/src/orphan.ts": "",
        "pkgs/ui/src/tested.ts": "",
        "frontend/package.json": JSON.stringify({ name: "@milo-platform/frontend", dependencies: { "@milo-platform/ui": "workspace:*" } }),
        "frontend/src/main.ts": 'import "@milo-platform/ui/button"; import("$lib/active");',
        "frontend/src/lib/active.ts": "",
        "frontend/tests/demo.test.mjs": 'import "../../pkgs/ui/src/tested.ts";',
    };
    const result = inventory(Object.keys(files), path => files[path]);
    assert.deepEqual(result.unreferenced, ["pkgs/ui/src/orphan.ts"]);
    assert.deepEqual(result.testOnly, ["pkgs/ui/src/tested.ts"]);
    assert.deepEqual(result.unusedEntrypoints, ["@milo-platform/ui:./future"]);
    assert.deepEqual(result.unusedDependencies, ["@milo-platform/ui -> unused"]);
});


test("first-party packaging reuses workspace dependencies and the common Taskfile", () => {
    const root = new URL("../../", import.meta.url);
    const read = path => readFileSync(new URL(path, root), "utf8");
    const shared = read("build/plugins/Taskfile.yml");
    assert.doesNotMatch(shared, /pnpm install|deps: \[deps\]/);
    assert.ok(shared.includes('package.mjs {{default "" .PLUGIN_PACKAGE_ARGS}}'));
    assert.ok(shared.includes('package.mjs --verify {{default "" .PLUGIN_PACKAGE_ARGS}}'));
    const tasks = read("Taskfile.yml");
    const aggregate = tasks.split("  plugins:package:\n")[1]?.split("\n  linux:build:")[0];
    assert.ok(aggregate);
    for (const plugin of ["mail", "contact", "drive", "project", "pages"]) {
        const taskfile = read("plugins/" + plugin + "/Taskfile.yml");
        assert.match(taskfile, /flatten: true/);
        assert.match(taskfile, /taskfile: \.\.\/\.\.\/build\/plugins\/Taskfile\.yml/);
        assert.ok(aggregate.includes("- task: " + plugin + ":package"));
        assert.equal(taskfile.includes("--editor-source"), plugin === "pages");
    }
    const dev = read("build/linux/dev.sh");
    assert.ok(dev.indexOf("pnpm install --frozen-lockfile") < dev.indexOf("task plugins:package"));
    assert.doesNotMatch(dev, /task --dir/);
});
