import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const read = (path) => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("portable SDK entrypoints delegate to shared components", () => {
    for (const component of ["button", "avatar", "search-input", "segmented"]) {
        assert.ok(read("sdk/typescript/ui/" + component + ".svelte").includes("@milo-platform/ui/portable/" + component + ".svelte"));
        assert.ok(read("pkgs/ui/portable/" + component + ".svelte").includes("$props()"));
    }
    assert.match(read("sdk/typescript/ui/styles.css"), /@milo-platform\/ui\/portable\/styles\.css/);
    assert.match(read("sdk/typescript/settings.css"), /@milo-platform\/ui\/settings\.css/);
});

test("host theme is sourced from the shared package", () => {
    assert.match(read("frontend/src/main.css"), /@milo-platform\/theme\/styles\.css/);
    assert.doesNotMatch(read("frontend/src/main.css"), /--background\s*:/);
    assert.match(read("pkgs/theme/tokens.css"), /--background:\s*#ffffff/);
    assert.match(read("pkgs/theme/tokens.css"), /\.dark\s*\{/);
    assert.match(read("pkgs/theme/styles.css"), /@theme inline/);
});
