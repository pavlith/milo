import { mkdir, readFile, writeFile } from "node:fs/promises";

const [js, css] = await Promise.all([readFile("build/contact.js", "utf8"), readFile("build/contact.css", "utf8")]);
if (/\bprocess\.env\b/.test(js)) throw new Error("The frontend bundle requires Node.js process.env");
await mkdir("dist", { recursive: true });
await writeFile(
    "dist/index.html",
    "<head><title>Contacts</title><style>" +
        css.replaceAll(/<\/style/gi, "<\\/style") +
        '</style></head><body><main id="contacts"></main><script>' +
        js.replaceAll(/<\/script/gi, "<\\/script") +
        "</script></body>",
);
