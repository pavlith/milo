import type { RegisterContribution } from '../contributions.ts';
import { actionIDs, paneAction } from './ids.ts';
import type { Action, Binding } from './registry.ts';
import type { ResizableRegion } from '../state.ts';

export const layoutRegions = ['primary', 'panel', 'secondary'] as const;

const bindings: Record<ResizableRegion, Binding> = {
    primary: { key: 'b', code: 'KeyB', editable: true },
    panel: { key: 'j', code: 'KeyJ', editable: true },
    secondary: { key: 'b', code: 'KeyB', alt: true, editable: true },
};

export interface LayoutCommands {
    isOpen: (region: ResizableRegion) => boolean;
    canToggle: (region: ResizableRegion) => boolean;
    toggle: (region: ResizableRegion) => void;
    reset: () => void;
    toggleFocusMode: () => void;
    toggleZenMode?: () => void;
    applyPreset?: (preset: import('../../lib/layout/runtime.svelte').LayoutPreset) => void;
    isPanelMaximized: () => boolean;
    togglePanelMaximized: () => void;
}

export function registerLayoutActions(
    add: RegisterContribution,
    getLayout: () => LayoutCommands | undefined,
    icons: Partial<
        Record<ResizableRegion | 'focusMode' | 'reset' | 'maximizePanel', Action['icon']>
    > = {}
) {
    const available: Action['available'] = ({ layer }) => layer !== 'modal';
    for (const region of layoutRegions) {
        const title = 'workbench.' + region;
        add(
            'action',
            { id: paneAction(region), title, binding: bindings[region] },
            {
                available,
                icon: icons[region],
                formatTitle: (t) =>
                    t(
                        getLayout()?.isOpen(region)
                            ? 'workbench.command.hide'
                            : 'workbench.command.show',
                        t(title)
                    ),
                enabled: () => getLayout()?.canToggle(region) ?? false,
                run: () => getLayout()?.toggle(region),
            }
        );
    }
    add(
        'action',
        { id: actionIDs.maximizePanel, title: 'workbench.panel.maximize' },
        {
            available,
            icon: icons.maximizePanel,
            formatTitle: (t) =>
                t(
                    getLayout()?.isPanelMaximized()
                        ? 'workbench.panel.restore'
                        : 'workbench.panel.maximize'
                ),
            enabled: () => getLayout()?.isOpen('panel') ?? false,
            run: () => getLayout()?.togglePanelMaximized(),
        }
    );
    add(
        'action',
        { id: actionIDs.resetLayout, title: 'workbench.layout.reset' },
        { available, icon: icons.reset, enabled: () => !!getLayout(), run: () => getLayout()?.reset() }
    );
    add(
        'action',
        { id: actionIDs.focusMode, title: 'workbench.layout.focus' },
        {
            available,
            icon: icons.focusMode,
            enabled: () => !!getLayout(),
            run: () => getLayout()?.toggleFocusMode(),
        }
    );
    add(
        'action',
        { id: 'milo.workbench.layout.zen', title: 'workbench.layout.zen' },
        {
            available,
            enabled: () => !!getLayout()?.toggleZenMode,
            run: () => getLayout()?.toggleZenMode?.(),
        }
    );
    for (const preset of ['ide', 'document', 'data', 'minimal', 'custom'] as const) {
        add(
            'action',
            { id: 'milo.workbench.layout.preset.' + preset, title: 'layout.preset.' + preset },
            {
                available,
                enabled: () => !!getLayout()?.applyPreset,
                run: () => getLayout()?.applyPreset?.(preset),
            }
        );
    }
}
