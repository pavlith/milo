import { defineConfig } from '@playwright/test';

export default defineConfig({
    testDir: './tests/browser',
    use: { baseURL: 'http://127.0.0.1:4178', headless: true },
    webServer: {
        command: 'pnpm exec vite --host 127.0.0.1 --port 4178 --strictPort',
        url: 'http://127.0.0.1:4178/tests/browser/',
        reuseExistingServer: false,
    },
});
