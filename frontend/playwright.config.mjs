import { defineConfig } from "@playwright/test";

export default defineConfig({
    testDir: "./tests/browser",
    workers: 1,
    outputDir: "node_modules/.cache/settings-tests",
    use: { baseURL: "http://127.0.0.1:9247", locale: "ru-RU" },
    webServer: {
        command: "pnpm exec vite --port 9247 --force",
        url: "http://127.0.0.1:9247/tests/browser/",
    },
});
