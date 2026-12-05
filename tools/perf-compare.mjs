import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

export function compareReports(before, after) {
    const warnings = [];
    if (before.dirty || after.dirty) warnings.push("At least one revision had uncommitted changes.");
    for (const key of ["platform", "arch", "node", "session"]) {
        if (before.environment?.[key] !== after.environment?.[key]) warnings.push("Environment differs: " + key);
    }
    const compare = (a, b) => Number.isFinite(a) && Number.isFinite(b)
        ? { before: a, after: b, delta: b - a, percent: a === 0 ? null : Math.round((b - a) / a * 10000) / 100 }
        : null;
    const asset = (a, b) => Object.fromEntries(["files", "bytes", "gzipBytes"].map(key => [key, compare(a?.[key], b?.[key])]));
    if (!before.frontend || !after.frontend) warnings.push("A frontend build is missing.");
    return {
        baseline: before.commit,
        current: after.commit,
        warnings,
        frontend: asset(before.frontend, after.frontend),
        js: asset(before.frontend?.byType?.js, after.frontend?.byType?.js),
        css: asset(before.frontend?.byType?.css, after.frontend?.byType?.css),
        executableBytes: compare(before.executableBytes, after.executableBytes),
        android: Object.fromEntries(["arm64", "amd64"].map(arch => [arch,
            compare(before.android?.[arch]?.apkBytes, after.android?.[arch]?.apkBytes)])),
        caveat: "Only compare fresh builds with identical build settings. Runtime samples require the same scenario and device.",
    };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
    const [baseline, current] = process.argv.slice(2);
    if (!baseline || !current) throw Error("Usage: node tools/perf-compare.mjs baseline.json current.json");
    console.log(JSON.stringify(compareReports(JSON.parse(readFileSync(baseline, "utf8")), JSON.parse(readFileSync(current, "utf8"))), null, 2));
}
