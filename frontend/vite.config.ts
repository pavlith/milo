import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { resolve } from "node:path";
import { defineConfig } from "vite";

export default defineConfig({
    plugins: [tailwindcss(), svelte()],
    server: {
        host: "127.0.0.1",
        port: Number(process.env.WAILS_VITE_PORT) || 9245,
        strictPort: true,
    },
    build: {
        license: true,
        rolldownOptions: {
            checks: {
                pluginTimings: false,
            },
            output: {
                comments: false,
            },
        },
    },
    resolve: {
        dedupe: ["svelte"],
        alias: {
            "$lib/components/ui/alert-dialog": resolve("../pkgs/ui/shadcn/alert-dialog"),
            "$lib/components/ui/button": resolve("../pkgs/ui/shadcn/button"),
            "$lib/components/ui/context-menu": resolve("../pkgs/ui/shadcn/context-menu"),
            "$lib/components/ui/dropdown-menu": resolve("../pkgs/ui/shadcn/dropdown-menu"),
            "$lib/components/ui/input": resolve("../pkgs/ui/shadcn/input"),
            "$lib/components/ui/input-group": resolve("../pkgs/ui/shadcn/input-group"),
            "$lib/components/ui/menubar": resolve("../pkgs/ui/shadcn/menubar"),
            "$lib/components/ui/popover": resolve("../pkgs/ui/shadcn/popover"),
            "$lib/components/ui/progress": resolve("../pkgs/ui/shadcn/progress"),
            "$lib/components/ui/resizable": resolve("../pkgs/ui/shadcn/resizable"),
            "$lib/components/ui/sidebar": resolve("../pkgs/ui/shadcn/sidebar"),
            "$lib/components/ui/switch": resolve("../pkgs/ui/shadcn/switch"),
            "$lib/components/ui/tabs": resolve("../pkgs/ui/shadcn/tabs"),
            "$lib/components/ui/tooltip": resolve("../pkgs/ui/shadcn/tooltip"),
            "$lib/components/ui/command": resolve("../pkgs/ui/shadcn/command"),
            "$lib/components/ui/dialog": resolve("../pkgs/ui/shadcn/dialog"),
            "$lib/components/ui/sonner": resolve("../pkgs/ui/shadcn/sonner"),
            "$lib/components/contribution-content.svelte": resolve("../pkgs/workbench/components/contribution-content.svelte"),
            "$lib/components/view-refresh-button.svelte": resolve("../pkgs/workbench/components/view-refresh-button.svelte"),
            "$lib/components/left-sidebar.svelte": resolve("../pkgs/workbench/components/left-sidebar.svelte"),
            "$lib/components/workbench-layout.svelte": resolve("../pkgs/workbench/components/workbench-layout.svelte"),
            "$lib/components/workbench-header.svelte": resolve("../pkgs/workbench/components/workbench-header.svelte"),
            "$lib/components/editor-area": resolve("../pkgs/workbench/components/editor-area"),
            "$lib/components/command.svelte": resolve("../pkgs/workbench/components/command.svelte"),
            "$lib/components/app-menu.svelte": resolve("../pkgs/workbench/components/app-menu.svelte"),
            "$lib/modules/panel.svelte": resolve("../pkgs/workbench/components/panel.svelte"),
            "$lib/workbench/mobile/components": resolve("../pkgs/workbench/mobile/components"),
            $lib: resolve("./src/lib"),
        },
    },
});
