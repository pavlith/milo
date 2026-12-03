import type { RegisterContribution } from "./contributions.ts";
import { actionIDs, paneAction } from "./modules/action/ids.ts";
import type { Action, Binding } from "./modules/action/registry.ts";
import type { ResizableRegion } from "./state.ts";

export const layoutRegions = ["primary", "panel", "secondary"] as const;

const bindings: Record<ResizableRegion, Binding> = {
    primary: { key: "b", code: "KeyB", editable: true },
    panel: { key: "j", code: "KeyJ", editable: true },
    secondary: { key: "b", code: "KeyB", alt: true, editable: true },
};

export interface LayoutCommands {
    isOpen: (region: ResizableRegion) => boolean;
    canToggle: (region: ResizableRegion) => boolean;
    toggle: (region: ResizableRegion) => void;
    reset: () => void;
    toggleFocusMode: () => void;
    isPanelMaximized: () => boolean;
    togglePanelMaximized: () => void;
}

export function registerLayoutActions(
    add: RegisterContribution,
    getLayout: () => LayoutCommands | undefined,
    icons: Partial<Record<ResizableRegion | "focusMode" | "reset" | "maximizePanel", Action["icon"]>> = {}
) {
    const available: Action["available"] = ({ layer }) => layer !== "modal";
    for (const region of layoutRegions) {
        const title = "workbench." + region;
        add(
            "action",
            { id: paneAction(region), title, binding: bindings[region] },
            {
                available,
                icon: icons[region],
                formatTitle: (t) =>
                    t(getLayout()?.isOpen(region) ? "workbench.command.hide" : "workbench.command.show", t(title)),
                enabled: () => getLayout()?.canToggle(region) ?? false,
                run: () => getLayout()?.toggle(region),
            }
        );
    }
    add(
        "action",
        { id: actionIDs.maximizePanel, title: "workbench.panel.maximize" },
        {
            available,
            icon: icons.maximizePanel,
            formatTitle: (t) =>
                t(getLayout()?.isPanelMaximized() ? "workbench.panel.restore" : "workbench.panel.maximize"),
            enabled: () => getLayout()?.isOpen("panel") ?? false,
            run: () => getLayout()?.togglePanelMaximized(),
        }
    );
    add(
        "action",
        { id: actionIDs.resetLayout, title: "workbench.layout.reset" },
        { available, icon: icons.reset, enabled: () => !!getLayout(), run: () => getLayout()?.reset() }
    );
    add(
        "action",
        { id: actionIDs.focusMode, title: "workbench.layout.focus" },
        { available, icon: icons.focusMode, enabled: () => !!getLayout(), run: () => getLayout()?.toggleFocusMode() }
    );
}
