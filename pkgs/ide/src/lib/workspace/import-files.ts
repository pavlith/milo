import type { WorkbenchState } from '../workbench/state.svelte';

// Keep the original file untouched. A browser file picker only grants read access.
export async function importFiles(bench: WorkbenchState, files: File[]) {
    for (const source of files) {
        try {
            const value = await source.text();
            if (value.includes('\0')) throw Error('Binary files cannot be opened in the text editor');
            const path = source.webkitRelativePath || source.name;
            const parts = path.split('/');
            for (let i = 1; i < parts.length; i++) {
                const parent = parts.slice(0, i).join('/');
                if (bench.files.some((file) => file.path === parent))
                    throw Error('A file occupies ' + parent);
            }
            const suffix =
                path.lastIndexOf('.') > path.lastIndexOf('/') + 1 ? path.lastIndexOf('.') : path.length;
            let candidate = path;
            let count = 1;
            while (
                bench.files.some((file) => file.path === candidate) ||
                bench.directories.includes(candidate)
            ) {
                candidate = path.slice(0, suffix) + ' (' + ++count + ')' + path.slice(suffix);
            }
            await bench.change('create', candidate, false, undefined, value);
        } catch (error) {
            bench.notify(source.name + ': ' + String(error));
        }
    }
}
