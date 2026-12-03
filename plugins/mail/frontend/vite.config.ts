import tailwindcss from "@tailwindcss/vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";

export default defineConfig({
    plugins: [svelte(), tailwindcss()],
    resolve: { dedupe: ["svelte"] },
    define: { "process.env.NODE_ENV": JSON.stringify("production") },
    build: {
        outDir: "build",
        lib: {
            entry: "src/main.ts",
            name: "Mail",
            formats: ["iife"],
            fileName: () => "mail.js",
            cssFileName: "mail",
        },
    },
});
