import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { compareReports } from "../../tools/perf-compare.mjs";

const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("playground is a separate development entry with canonical UI fixtures", () => {
    assert.match(read("frontend/playground.html"), /src="\/src\/playground\/main.ts"/);
    assert.doesNotMatch(read("frontend/index.html"), /playground/);
    assert.doesNotMatch(read("frontend/src/main.ts"), /playground/);
    const fixture = read("frontend/src/playground/playground.svelte");
    for (const component of ["Button", "FormField", "SearchInput", "SettingsGroup", "ConfirmDialog",
        "ActionMenu", "LoadingState", "ErrorState", "EmptyState", "ListView", "DataTable", "Board"]) {
        assert.ok(fixture.includes("<" + component), component);
    }
    assert.match(fixture, /length: 1000/);
    assert.doesNotMatch(fixture, /@wailsio\/runtime|\$lib\/platform/);
});

test("performance comparison reports deltas, missing metrics and environment warnings", () => {
    const baseline = { commit: "a", dirty: false, environment: { arch: "x64" },
        frontend: { files: 2, bytes: 1000, gzipBytes: 500 } };
    const current = { commit: "b", dirty: true, environment: { arch: "arm64" },
        frontend: { files: 3, bytes: 1100, gzipBytes: 450 } };
    const result = compareReports(baseline, current);
    assert.deepEqual(result.frontend.gzipBytes, { before: 500, after: 450, delta: -50, percent: -10 });
    assert.equal(result.frontend.bytes.percent, 10);
    assert.equal(result.js.bytes, null);
    assert.equal(result.executableBytes, null);
    assert.equal(result.warnings.length, 2);
    assert.ok(compareReports({}, {}).warnings.includes("A frontend build is missing."));
});

function luminance(hex) {
    const channels = hex.slice(1).match(/../g).map(value => parseInt(value, 16) / 255)
        .map(value => value <= .04045 ? value / 12.92 : ((value + .055) / 1.055) ** 2.4);
    return channels[0] * .2126 + channels[1] * .7152 + channels[2] * .0722;
}
function contrast(a, b) {
    const values = [luminance(a), luminance(b)].sort((x, y) => y - x);
    return (values[0] + .05) / (values[1] + .05);
}
const hexTokens = text => Object.fromEntries([...text.matchAll(/--([\w-]+):\s*(#[\da-fA-F]{6})\s*;/g)].map(([, key, value]) => [key, value]));

test("core text and action token pairs meet 4.5:1 in light and dark themes", () => {
    const css = read("pkgs/theme/src/tokens/colors.css");
    const [light, dark] = css.split(".dark {");
    const base = hexTokens(light);
    for (const palette of [base, { ...base, ...hexTokens(dark) }]) {
        for (const [a, b] of [["foreground", "background"], ["muted-foreground", "muted"],
            ["primary-foreground", "primary"], ["primary-foreground", "primary-hover"],
            ["selection-foreground", "selection"], ["destructive", "background"]]) {
            assert.ok(contrast(palette[a], palette[b]) >= 4.5, a + "/" + b);
        }
        assert.ok(contrast(palette.ring, palette.background) >= 3, "focus ring");
    }
});

test("keyboard scroll focus and native selects use shared accessible styles", () => {
    const board = read("pkgs/view/src/collections/board/board.svelte");
    assert.match(board, /\.board:focus-visible/);
    assert.match(board, /tabindex=\{label \? 0 : undefined\}/);
    assert.match(read("pkgs/view/src/filters/value-selector.svelte"), /<Select\b/);
    assert.match(read("pkgs/ui/src/composites/toolbar/toolbar.svelte"), /white-space: normal/);
});
