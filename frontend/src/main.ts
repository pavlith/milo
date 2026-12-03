import { System } from "@wailsio/runtime";
import { mount } from "svelte";
import "./main.css";

const target = document.getElementById("app")!;
// The native Android bridge is available even before runtime environment metadata.
const androidBridge = (window as Window & { wails?: { invoke?: unknown } }).wails;
const android = System.IsAndroid() || typeof androidBridge?.invoke === "function";

async function start() {
    if (android) {
        const { default: Mobile } = await import("./lib/workbench/mobile/diagnostics.svelte");
        return mount(Mobile, { target });
    }
    const { default: App } = await import("./app.svelte");
    return mount(App, { target });
}

void start().catch((error: unknown) => {
    console.error("Could not start Milo", error);
    target.textContent = "Could not start Milo.";
});
