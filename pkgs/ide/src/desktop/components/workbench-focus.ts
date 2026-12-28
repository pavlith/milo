const regionOrder = ['header', 'left', 'primary', 'editor', 'secondary', 'panel', 'footer'] as const;
export type WorkbenchRegion = (typeof regionOrder)[number];

export function nextRegion<T>(
    visible: readonly T[],
    current: T | undefined,
    direction: 1 | -1
): T | undefined {
    if (!visible.length) return;
    const index = current === undefined ? -1 : visible.indexOf(current);
    if (index < 0) return visible[direction === 1 ? 0 : visible.length - 1];
    return visible[(index + direction + visible.length) % visible.length];
}

function visibleControl(element: HTMLElement) {
    if (!element.isConnected || element.closest('[hidden], [inert], [aria-hidden="true"]')) return false;
    if (element.matches(':disabled, [aria-disabled="true"]')) return false;
    const rect = element.getBoundingClientRect();
    return rect.width > 0 && rect.height > 0 && getComputedStyle(element).visibility === 'visible';
}

const focusable =
    'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])';

function regionTarget(region: HTMLElement, name: WorkbenchRegion) {
    const preferred =
        name === 'header'
            ? ['[data-command-center]']
            : name === 'editor'
              ? [
                    '[data-editor-group][data-focused="true"] [data-editor-tab-button][aria-pressed="true"]',
                    '[data-editor-group][data-focused="true"] [data-editor-actions]',
                ]
              : name === 'panel'
                ? ['[role="tab"][aria-selected="true"]']
                : name === 'primary' || name === 'secondary'
                  ? ['[data-workbench-focus]']
                  : [];
    for (const selector of preferred) {
        const target = Array.from(region.querySelectorAll<HTMLElement>(selector)).find(visibleControl);
        if (target) return target;
    }
    return Array.from(region.querySelectorAll<HTMLElement>(focusable)).find(visibleControl);
}

export function focusWorkbenchRegion(
    direction: 1 | -1,
    root = document.activeElement?.closest<HTMLElement>('[data-workbench-shell]')
) {
    if (!root) return;
    const targets = new Map<WorkbenchRegion, HTMLElement>();
    for (const name of regionOrder) {
        const region = root.querySelector<HTMLElement>('[data-region="' + name + '"]');
        if (!region || !visibleControl(region)) continue;
        const target = regionTarget(region, name);
        if (target) targets.set(name, target);
    }
    const current = document.activeElement?.closest<HTMLElement>('[data-region]')?.dataset.region as
        WorkbenchRegion | undefined;
    const next = nextRegion([...targets.keys()], current, direction);
    if (next) targets.get(next)?.focus();
}
