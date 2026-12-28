import { readFile } from "node:fs/promises";
import { basename, join, resolve } from "node:path";

function localPath(value) {
    if (typeof value !== "string" || /[\\:\u0000-\u001f]/u.test(value) ||
        value.split("/").some(part => !part || part === "." || part === "..")) {
        throw new Error("Invalid plugin package path");
    }
    return value;
}

export async function readPackageManifest(directory) {
    const manifest = JSON.parse(await readFile(join(directory, "manifest.json"), "utf8"));
    const host = manifest.entrypoints?.host;
    if (host && (typeof host !== "string" || !/^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$/.test(host) || manifest.entrypoints.backend)) {
        throw new Error("Invalid host backend");
    }
    const binary = host ? null : localPath(manifest.entrypoints?.backend?.["linux-amd64"]);
    const html = localPath(manifest.entrypoints.frontend);
    const locales = ["en", "ru"].map(locale => localPath(manifest.localization?.[locale]));
    const asset = binary ? basename(binary) : basename(resolve(directory));
    return { name: manifest.name, asset, binary, html, locales };
}

// The isolated, self-contained frontend includes its editor and styles.
// Keep in sync with services/plugins/package.go.
export const maxFrontendBytes = 2 * 1024 * 1024;
