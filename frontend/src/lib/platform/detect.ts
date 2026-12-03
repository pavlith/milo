// The bridge can be present before Wails publishes environment metadata.
export function detectPlatform(isAndroid: boolean, androidBridge: unknown): "desktop" | "android" {
    return isAndroid || typeof androidBridge === "function" ? "android" : "desktop";
}
