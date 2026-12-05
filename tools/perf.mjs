import { execFileSync } from "node:child_process";
import { readFileSync, readdirSync, statSync } from "node:fs";
import { resolve, relative } from "node:path";
import { performance } from "node:perf_hooks";
import { gzipSync } from "node:zlib";

const root = resolve(import.meta.dirname, "..");
const git = (...args) => execFileSync("git", ["-C", root, ...args], { encoding: "utf8" }).trim();
const read = (file) => readFileSync(resolve(root, file));
const files = new Set(git("ls-files", "--cached", "--others", "--exclude-standard", "-z").split("\0").filter(Boolean));
const present = (file) => statSync(resolve(root, file), { throwIfNoEntry: false })?.isFile();
const sources = [...files].filter((file) =>
    /\.(go|ts|svelte|css|mjs)$/.test(file) &&
    (/^(desktop|core|services|mobile|frontend\/src|pkgs|sdk|plugins|examples)\//.test(file) || /^host_(android|desktop)\.go$/.test(file)) &&
    !/(?:^|\/)(?:bindings|dist|node_modules|tests)\//.test(file) &&
    !/(?:_test\.go|\.test\.[^/]+|\.d\.ts)$/.test(file) && present(file)
);
const source = { files: sources.length, lines: 0 };
for (const file of sources) {
    const content = read(file).toString();
    source.lines += content ? content.split("\n").length - Number(content.endsWith("\n")) : 0;
}
const pkg = JSON.parse(read("frontend/package.json"));
const assets = { files: 0, bytes: 0, gzipBytes: 0 };
const assetRoot = resolve(root, "frontend/dist");
const assetDetails = [];
const byType = { js: { files: 0, bytes: 0, gzipBytes: 0 }, css: { files: 0, bytes: 0, gzipBytes: 0 } };
function walk(dir) {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
        const path = resolve(dir, entry.name);
        if (entry.isDirectory()) walk(path);
        else if (/\.(js|css)$/.test(entry.name)) {
            const data = readFileSync(path);
            const gzipBytes = gzipSync(data).length;
            const type = entry.name.endsWith(".css") ? "css" : "js";
            for (const totals of [assets, byType[type]]) {
                totals.files++;
                totals.bytes += data.length;
                totals.gzipBytes += gzipBytes;
            }
            assetDetails.push({ path: relative(assetRoot, path), type, bytes: data.length, gzipBytes });
        }
    }
}
let frontend = null, executableBytes = null;
try {
    walk(assetRoot);
    frontend = { ...assets, byType, largest: assetDetails.sort((a, b) => b.gzipBytes - a.gzipBytes).slice(0, 10) };
} catch {}
try { executableBytes = statSync(resolve(root, "bin/milo")).size; } catch {}
const report = {
    commit: git("rev-parse", "HEAD"),
    dirty: !!git("status", "--porcelain"),
    environment: { platform: process.platform, arch: process.arch, node: process.version, session: process.env.XDG_SESSION_TYPE ?? null },
    source,
    frontendDirectDependencies: Object.keys({ ...pkg.dependencies, ...pkg.devDependencies }).length,
    frontend,
    buildCaveat: "Measures existing artifacts; rebuild at the recorded revision before comparing.",
    executableBytes,
    android: Object.fromEntries(["arm64", "amd64"].map(arch => {
        let apkBytes = null;
        try { apkBytes = statSync(resolve(root, `bin/android/milo-${arch}.apk`)).size; } catch {}
        return [arch, { apkBytes }];
    })),
};

function procSnapshot(rootPid) {
    const processes = new Map();
    for (const name of readdirSync("/proc")) {
        if (!/^\d+$/.test(name)) continue;
        try {
            const stat = readFileSync("/proc/" + name + "/stat", "utf8");
            const fields = stat.slice(stat.lastIndexOf(")") + 2).trim().split(/\s+/);
            processes.set(Number(name), {
                parent: Number(fields[1]),
                ticks: Number(fields[11]) + Number(fields[12]),
                start: fields[19],
            });
        } catch { /* process exited */ }
    }
    const selected = new Set([rootPid]);
    if (!processes.has(rootPid)) throw Error("Milo PID not found: " + rootPid);
    for (let changed = true; changed;) {
        changed = false;
        for (const [pid, item] of processes) {
            if (selected.has(item.parent) && !selected.has(pid)) {
                selected.add(pid);
                changed = true;
            }
        }
    }
    const rows = new Map();
    for (const pid of selected) {
        const row = processes.get(pid);
        if (!row) continue;
        let rssKiB = null, pssKiB = null;
        try {
            const status = readFileSync("/proc/" + pid + "/status", "utf8");
            const match = status.match(/^VmRSS:\s+(\d+)/m);
            if (match) rssKiB = Number(match[1]);
        } catch {}
        try {
            const rollup = readFileSync("/proc/" + pid + "/smaps_rollup", "utf8");
            const match = rollup.match(/^Pss:\s+(\d+)/m);
            if (match) pssKiB = Number(match[1]);
        } catch {}
        rows.set(pid, { ...row, rssKiB, pssKiB });
    }
    return rows;
}

function sumMemory(rows, field) {
    const values = [...rows.values()].map((row) => row[field]);
    return values.every((value) => value !== null) ? values.reduce((a, b) => a + b, 0) : null;
}

const pid = Number(process.argv[2] || 0);
const duration = Number(process.argv[3] || 10);
if (pid) {
    if (process.platform !== "linux" || !Number.isSafeInteger(pid) || pid <= 0 ||
        !Number.isFinite(duration) || duration < 1 || duration > 300) {
        throw Error("Usage: node tools/perf.mjs [Linux PID] [seconds: 1–300]");
    }
    const hz = Number(execFileSync("getconf", ["CLK_TCK"], { encoding: "utf8" }).trim());
    const before = procSnapshot(pid);
    const started = performance.now();
    await new Promise((resolve) => setTimeout(resolve, duration * 1000));
    const after = procSnapshot(pid);
    const seconds = (performance.now() - started) / 1000;
    if (before.get(pid)?.start !== after.get(pid)?.start) throw Error("Root process changed during sample");
    let ticks = 0, stable = 0;
    for (const [id, row] of after) {
        const previous = before.get(id);
        if (previous?.start !== row.start) continue;
        ticks += Math.max(0, row.ticks - previous.ticks);
        stable++;
    }
    report.processSample = {
        pid, seconds, processesBefore: before.size, processesAfter: after.size, stableProcesses: stable,
        cpuPercentOfOneCore: Math.round(ticks / hz / seconds * 10000) / 100,
        rssKiB: sumMemory(after, "rssKiB"), pssKiB: sumMemory(after, "pssKiB"),
        caveat: "CPU counts surviving descendants only; RSS double-counts shared memory. PSS may be unavailable. Detached processes are excluded.",
    };
}
console.log(JSON.stringify(report, null, 2));
