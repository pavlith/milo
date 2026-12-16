import { copyFile, mkdir, readFile, writeFile } from "node:fs/promises";
import { readPackageManifest, maxFrontendBytes } from "./manifest.mjs";

const { name, asset } = await readPackageManifest("..");
const [js, css] = await Promise.all([
    readFile("build/" + asset + ".js", "utf8"),
    readFile("build/" + asset + ".css", "utf8"),
]);
if (/\bprocess\.env\b/.test(js)) throw new Error("The frontend bundle requires Node.js process.env");

const title = name.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
const document = "<head><title>" + title + "</title><style>" +
    css.replaceAll(/<\/style/gi, "<\\/style") +
    '</style></head><body><main id="milo-plugin"></main><script>' +
    js.replaceAll(/<\/script/gi, "<\\/script") +
    "</script></body>";
if (Buffer.byteLength(document) > maxFrontendBytes) throw new Error(`Plugin HTML exceeds the host limit of ${maxFrontendBytes / (1024 * 1024)} MiB`);

await mkdir("dist", { recursive: true });
await Promise.all([
    writeFile("dist/index.html", document),
    copyFile("build/.vite/license.md", "dist/frontend-licenses.md"),
]);
