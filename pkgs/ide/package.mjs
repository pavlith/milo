import { existsSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';

// svelte-package preserves TypeScript specifiers; publish resolvable ESM paths.
const directory = resolve('dist');
for (const name of ['main.js', 'main.d.ts']) rmSync(join(directory, name), { force: true });
function visit(path) {
    for (const entry of readdirSync(path, { withFileTypes: true })) {
        const file = join(path, entry.name);
        if (entry.isDirectory()) { visit(file); continue; }
        if (/\.test\./.test(entry.name)) { rmSync(file); continue; }
        if (!/\.(?:js|svelte|d\.ts)$/.test(file)) continue;
        const source = readFileSync(file, 'utf8');
        const output = source.replace(/(\b(?:from\s*|import\s*(?:\(\s*)?)["'])(\.{1,2}\/[^"']+)(["'])/g, (match, prefix, specifier, quote) => {
            let target = specifier.replace(/\.ts$/, '.js');
            if (!existsSync(resolve(dirname(file), target))) {
                target = [target + '.js', target + '/index.js'].find(candidate => existsSync(resolve(dirname(file), candidate))) ?? target;
            }
            return prefix + target + quote;
        });
        if (output !== source) writeFileSync(file, output);
    }
}
visit(directory);
