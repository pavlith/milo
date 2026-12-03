import { Application, Events, Flags, Window } from "@wailsio/runtime";
import { MiloCloseRequested } from "../../../../bindings/events";
import { browserEnvironment } from "../environment";
import { nativeSystem } from "../system";
import { createDesktopAdapter } from "./adapter";

export function createDesktopPlatform(window: globalThis.Window) {
    return createDesktopAdapter(
        browserEnvironment(window),
        {
            quit: () => Application.Quit(),
            async closeProtocol() {
                const { WorkbenchReady, ResolveWindowClose } =
                    await import("../../../../bindings/github.com/pavlith/milo/desktop/host");
                return { ready: WorkbenchReady, resolve: ResolveWindowClose };
            },
            customTitlebar: () => Flags.GetFlag("milo.customTitlebar") === true,
            onClose: (receive) => Events.On(MiloCloseRequested, ({ data }) => receive(data)),
            window: {
                minimize: () => Window.Minimise(),
                toggleMaximize: () => Window.ToggleMaximise(),
                close: () => Window.Close(),
                isMaximized: () => Window.IsMaximised(),
                onMaximized(receive) {
                    const offMaximize = Events.On(Events.Types.Common.WindowMaximise, () => receive(true));
                    const offRestore = Events.On(Events.Types.Common.WindowUnMaximise, () => receive(false));
                    return () => {
                        offRestore();
                        offMaximize();
                    };
                },
            },
        },
        nativeSystem
    );
}
