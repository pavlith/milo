import { untrack } from 'svelte';
import type { Activity } from '../../runtime/contributions.ts';
import { retainedActivities, visitedActivities } from './sidebar-views';

// Keep mount order independent of activity order. Moving an iframe reloads its document.
export function primaryContainers(
    available: () => readonly Activity[],
    active: () => Activity | undefined
) {
    const entries = $derived(available());
    let visited = $state.raw<ReadonlySet<string>>(new Set());
    $effect(() => {
        visited = visitedActivities(untrack(() => visited), entries, active());
    });
    const containers = $derived(retainedActivities(visited, entries));
    return () => containers;
}
