import { defineConfig } from 'vitest/config';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
    plugins: [svelte()],
    resolve: { conditions: ['browser'] },
    test: { exclude: ['tests/browser/**', 'node_modules/**'], setupFiles: ['./tests/setup.ts'] },
});
