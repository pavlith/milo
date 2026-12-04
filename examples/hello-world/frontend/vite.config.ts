import tailwindcss from "@tailwindcss/vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";
import { extensionBuild } from "../../../build/plugins/vite.mjs";

export default defineConfig(extensionBuild([svelte(), tailwindcss()], "hello-world"));
