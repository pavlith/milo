import { Call, Events } from "@wailsio/runtime";
import { browserEnvironment } from "../environment";
import { nativeSystem } from "../system";
import { createAndroidAdapter } from "./adapter";

const service = "github.com/pavlith/milo/mobile.Service";

export function createAndroidPlatform(window: Window) {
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
        nativeSystem
    );
}
