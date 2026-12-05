import tailwindcss from "@tailwindcss/vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";
import { pluginBuild } from "../../../build/plugins/vite.mjs";

export default defineConfig(pluginBuild([svelte(), tailwindcss()], "hello-world"));
