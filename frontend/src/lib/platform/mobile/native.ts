import { Android, Call, Clipboard, Events, Window as NativeWindow } from "@wailsio/runtime";
import { browserEnvironment } from "../environment";
import { nativeSystem } from "../system";
import type { MobileNative } from "../types";
import { createAndroidAdapter } from "./adapter";
import { verifiedClipboard } from "./clipboard";
import { documentExporter, documentPicker, documentShare } from "./documents";
import { createMobileLifecycle } from "./lifecycle";

const service = "github.com/pavlith/milo/mobile.Service";
const nativeService = "github.com/pavlith/milo/mobile.Native";

export function createAndroidPlatform(window: Window) {
    const device = Android.Device.Info().catch(() => null);
    return createAndroidAdapter(
        browserEnvironment(window),
        {
            // The Android-only service is outside the desktop binding build.
            probe: (signal) => Call.ByName(service + ".Probe").cancelOn(signal),
            emitProbe: (nonce, signal) => Call.ByName(service + ".EmitProbe", nonce).cancelOn(signal),
            onProbe: (receive) => Events.On("milo:mobile-probe", ({ data }) => receive(data)),
            nonce: () =>
                Array.from(window.crypto.getRandomValues(new Uint32Array(4)), (word) => word.toString(36)).join("-"),
        },
        undefined,
        nativeSystem,
        (lifetime) => ({
            lifecycle: createMobileLifecycle(
                window.document,
                (receive) =>
                    Events.On("milo:mobile-activity", ({ data }) => {
                        if (typeof data === "boolean") receive(data);
                    }),
                lifetime
            ),
            native: {
                clipboard: verifiedClipboard(Clipboard, lifetime),
                selectDocument: documentPicker(window.document, lifetime),
                exportDocument: documentExporter(window as Parameters<typeof documentExporter>[0], lifetime),
                share: documentShare(window.navigator, lifetime),
                notifications: null,
                async systemBarInsets(request) {
                    const signal = AbortSignal.any([lifetime, request]);
                    const info = await device;
                    signal.throwIfAborted();
                    // The app targets SDK 36. API 35+ lays out the WebView edge to edge.
                    if (!info || !Number.isInteger(info.sdkInt) || info.sdkInt < 35) return null;
                    const { Bounds, WorkArea } = await NativeWindow.GetScreen();
                    signal.throwIfAborted();
                    return {
                        top: Math.max(0, WorkArea.Y - Bounds.Y),
                        right: Math.max(0, Bounds.X + Bounds.Width - WorkArea.X - WorkArea.Width),
                        bottom: Math.max(0, Bounds.Y + Bounds.Height - WorkArea.Y - WorkArea.Height),
                        left: Math.max(0, WorkArea.X - Bounds.X),
                    };
                },
                async setStatusBarTheme(theme, request) {
                    const signal = AbortSignal.any([lifetime, request]);
                    signal.throwIfAborted();
                    await Call.ByName(nativeService + ".SetStatusBarDarkIcons", theme === "light").cancelOn(signal);
                },
                async network(request) {
                    const signal = AbortSignal.any([lifetime, request]);
                    signal.throwIfAborted();
                    const response = await Call.ByName(nativeService + ".Network").cancelOn(signal);
                    const status = response as Awaited<ReturnType<NonNullable<MobileNative["network"]>>>;
                    signal.throwIfAborted();
                    if (
                        !status ||
                        typeof status.connected !== "boolean" ||
                        !["wifi", "cellular", "ethernet", "none", "unknown"].includes(status.type)
                    ) {
                        throw new Error("Invalid Android network status");
                    }
                    return status;
                },
            },
        })
    );
}
