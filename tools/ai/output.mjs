import { spawn } from "node:child_process";
import { closeSync, mkdirSync, mkdtempSync, openSync, writeSync } from "node:fs";
import { stripVTControlCharacters } from "node:util";
import { dirname, join } from "node:path";
import { createInterface } from "node:readline";
import { constants as osConstants } from "node:os";

const credentialName = /token|secret|password|passwd|passphrase|api.?key|private.?key|credential|authorization|cookie/i;
const secrets = [...new Set(Object.entries(process.env)
    .filter(([name]) => credentialName.test(name))
    .flatMap(([, value]) => value.split(/\r?\n/))
    .filter(value => value.length >= 4))].sort((a, b) => b.length - a.length);

export function redact(value) {
    let line = stripVTControlCharacters(value).replace(/[\x00-\x08\x0b-\x1f\x7f]/g, "");
    for (const secret of secrets) line = line.replaceAll(secret, "[redacted]");
    return line
        .replace(/(https?:\/\/)[^\s/@]+@/gi, "$1[redacted]@")
        .replace(/(?:Bearer|Basic)\s+\S+/gi, "[redacted authorization]")
        .replace(/\b(?:gh[pousr]_[\w]+|github_pat_[\w]+|sk-[\w-]{12,})\b/g, "[redacted token]")
        .replace(/(["']?[\w-]*(?:token|secret|password|passwd|passphrase|api[_-]?key|credential|authorization|cookie)["']?\s*[:=]\s*)\S.*/gi, "$1[redacted]");
}

export function compactRunner(root, env, logPrefix = join(root, "logs", "ai", "run-")) {
    let logDir;
    let step = 0;
    return async function run([command, ...args]) {
        if (!logDir) {
            mkdirSync(dirname(logPrefix), { recursive: true, mode: 0o700 });
            logDir = mkdtempSync(logPrefix);
        }
        const path = join(logDir, `${++step}.log`);
        const fd = openSync(path, "wx", 0o600);
        const label = redact([command, ...args].map(arg => /[^\w./:=@,+-]/.test(arg) ? JSON.stringify(arg) : arg).join(" "));
        const excerpt = [];
        let privateKey = false;
        function record(raw) {
            if (/-----BEGIN .*PRIVATE KEY-----/.test(raw)) privateKey = true;
            const line = privateKey ? "[redacted private key]" : redact(raw);
            if (/-----END .*PRIVATE KEY-----/.test(raw)) privateKey = false;
            writeSync(fd, line + "\n");
            excerpt.push(line.length > 220 ? line.slice(0, 217) + "..." : line);
            if (excerpt.length > 14) excerpt.shift();
        }
        console.log(`> ${label.length > 260 ? label.slice(0, 257) + "..." : label}`);
        writeSync(fd, `> ${label}\n`);
        let status;
        try {
            const child = spawn(command, args, { cwd: root, env, stdio: ["ignore", "pipe", "pipe"] });
            const finished = new Promise((resolve) => {
                child.on("error", error => {
                    record(error.message);
                    resolve(error.code === "ENOENT" ? 127 : 126);
                });
                child.on("close", (code, signal) => resolve(code ?? (128 + (osConstants.signals[signal] ?? 0))));
            });
            for (const stream of [child.stdout, child.stderr]) {
                createInterface({ input: stream, crlfDelay: Infinity }).on("line", record);
            }
            status = await finished;
            writeSync(fd, `Exit ${status}\n`);
        } finally {
            closeSync(fd);
        }
        if (status === 0) console.log("  OK");
        else {
            console.error(`  Failed (${status}). Log ${redact(path)}`);
            for (const line of excerpt) console.error(`  ${line}`);
        }
        return status;
    };
}
