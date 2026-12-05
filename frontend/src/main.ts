import { System } from "@wailsio/runtime";
import { mount } from "svelte";
import { detectPlatform } from "./lib/platform/detect";
import "./main.css";

const target = document.getElementById("app")!;

async function start() {
    const androidBridge = (window as Window & { wails?: { invoke?: unknown } }).wails;
    const android = detectPlatform(System.IsAndroid(), androidBridge?.invoke) === "android";
    document.documentElement.dataset.density = android ? "touch" : "compact";
    if (android) {
        const [{ default: Mobile }, { createAndroidPlatform }, { androidPlugins }] = await Promise.all([
            import("./lib/workbench/mobile/shell.svelte"),
            import("./lib/platform/mobile/native"),
            import("./composition/android-plugins"),
        ]);
        const platform = createAndroidPlatform(window);
        try {
            return mount(Mobile, { target, props: { platform, bundledUI: androidPlugins } });
        } catch (error) {
            platform.dispose();
            throw error;
        }
    }
    const [{ default: App }, { createDesktopPlatform }] = await Promise.all([
        import("./app.svelte"),
        import("./lib/platform/desktop/native"),
    ]);
    const platform = createDesktopPlatform(window);
    try {
        return mount(App, { target, props: { platform } });
    } catch (error) {
        platform.dispose();
        throw error;
    }
}

void start().catch((error: unknown) => {
    console.error("Could not start Milo", error);
    target.textContent = "Could not start Milo.";
});
