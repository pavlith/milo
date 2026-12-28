import { surfaceKey } from '../src/runtime/contributions';
import { get } from 'svelte/store';
import type { Component } from 'svelte';
import { describe, expect, it } from 'vitest';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';

const create = () => new WorkbenchState({ name: 'Contributions', files: [] });
const component = (() => ({})) as Component<{ bench: WorkbenchState }>;

describe('canonical contributions in the file host', () => {
    it('updates live view providers, metadata and order without invalidating owner disposal', async () => {
        const bench = create();
        const entries = () => [
            ...get(bench.runtime.contributions.views),
            ...get(bench.runtime.contributions.panels),
            ...get(bench.runtime.contributions.statusItems),
        ];
        for (const service of [
            bench.api.sidebar,
            bench.api.auxiliaryBar,
            bench.api.panel,
            bench.api.statusBar,
        ]) {
            const release = service.add({ id: 'example', title: 'Before', component });
            const entry = entries().find((entry) => bench.extensions.viewID(entry) === 'example')!;
            service.update({ id: 'example', title: 'Renamed', component });
            const renamed = entries().find(item => item.id === entry.id)!;
            expect(surfaceKey(renamed)).toBe(surfaceKey(entry));
            expect('component' in renamed && renamed.component).toBe('component' in entry && entry.component);
            const replacement = (() => ({})) as typeof component;
            service.update({ id: 'example', title: 'After', order: -10, component: replacement });
            const updated = entries().find((item) => item.id === entry.id)!;
            expect(updated.title).toBe('After');
            expect(updated.order).toBe(-10);
            expect('component' in updated && updated.component).not.toBe(
                'component' in entry && entry.component
            );
            expect(service.get('example')?.component).toBe(replacement);
            expect(
                bench.runtime.contributions.update(
                    'foreign',
                    'panel',
                    { id: entry.id, title: 'Foreign' },
                    { component: component as Component }
                )
            ).toBe(false);
            release.dispose();
            expect(entries().find((item) => item.id === entry.id)).toBeUndefined();
            const next = service.add({ id: 'example', title: 'New', component });
            expect(surfaceKey(entries().find(item => item.id === entry.id)!)).not.toBe(surfaceKey(entry));
            next.dispose();
        }
        await bench.disposeRegistrations();
    });

    it('projects direct activities and navigation through shared sidebar rules and isolates owners and hosts', async () => {
        const first = create();
        const second = create();
        let count = 0;
        const release = first.runtime.contributions.activate('example', (add) => {
            add('activity', { id: 'example.activity', title: 'Direct' }, {});
            add(
                'view',
                {
                    id: 'example.view',
                    title: 'Direct view',
                    kind: 'custom',
                    region: 'primary',
                    activity: 'example.activity',
                    movable: true,
                },
                { component: component as Component }
            );
            add(
                'action',
                { id: 'example.open', title: 'Open' },
                {
                    run: () => {
                        count++;
                    },
                }
            );
            add(
                'view',
                {
                    id: 'example.navigation',
                    title: 'Navigation',
                    kind: 'navigation',
                    activity: 'example.activity',
                    action: { id: 'example.open' },
                },
                {}
            );
        });
        expect(first.activity.getAll().some((item) => item.id === 'example.activity')).toBe(true);
        expect(second.activity.getAll().some((item) => item.id === 'example.activity')).toBe(false);
        first.activity.toggleBar('example.activity');
        expect(first.view).toBe('example.activity');
        expect(first.activity.sidebars.primary.get('example.activity')?.map((view) => view.id)).toEqual([
            'example.view',
            'example.navigation',
        ]);
        const navigation = first.activity.sidebars.primary
            .get('example.activity')!
            .find((view) => view.kind === 'navigation')!;
        if (navigation.kind === 'navigation')
            await first.runtime.actions.invoke(navigation.action, navigation.owner);
        expect(count).toBe(1);
        first.activity.relocate('example.view');
        expect(first.activity.sidebars.secondary.some((view) => view.id === 'example.view')).toBe(true);
        expect(second.activity.sidebars.secondary.some((view) => view.id === 'example.view')).toBe(
            false
        );
        await release();
        expect(first.activity.sidebars.primary.has('example.activity')).toBe(false);
        expect(first.activity.sidebars.secondary.some((view) => view.id === 'example.view')).toBe(false);
        expect(first.runtime.actions.lookup('example.open')).toBeUndefined();
        await Promise.all([first.disposeRegistrations(), second.disposeRegistrations()]);
    });

    it('adapts activity overrides to the existing registration and restores it without duplicating views', async () => {
        const bench = create();
        const original = get(bench.runtime.contributions.activities).find(
            (item) => bench.activity.id(item) === 'Explorer'
        )!;
        let count = 0;
        bench.api.activityBar.add({ id: 'Explorer', title: 'Files' });
        bench.api.activityBar.add({
            id: 'Run',
            title: 'Run',
            run: () => {
                count++;
            },
        });
        expect(bench.activity.getAll().filter((item) => item.id === 'Explorer')).toHaveLength(1);
        expect(bench.activity.sidebars.primary.get(original.id)).toHaveLength(1);
        bench.activity.toggleBar('Run');
        await Promise.resolve();
        expect(count).toBe(1);
        bench.activity.reset();
        expect(bench.activity.getAll().find((item) => item.id === 'Explorer')?.title).toBe('Explorer');
        expect(bench.runtime.actions.list().some((item) => item.id.endsWith('.activityRun'))).toBe(
            false
        );
        await bench.disposeRegistrations();
    });

    it('keeps canonical updates reactive and rejects invalid providers without replacing the live view', async () => {
        const bench = create();
        const registry = bench.runtime.contributions;
        const release = registry.register(
            'example',
            'view',
            { id: 'example.view', title: 'Before', kind: 'custom', region: 'secondary' },
            { component: component as Component }
        );
        const titles: string[] = [];
        const stop = registry.views.subscribe((entries) => {
            titles.push(String(entries.find((entry) => entry.id === 'example.view')?.title));
        });
        expect(() =>
            registry.update(
                'example',
                'view',
                { id: 'example.view', title: 'Invalid', kind: 'custom', region: 'secondary' },
                {} as never
            )
        ).toThrow('Missing view provider');
        expect(get(registry.views).find((entry) => entry.id === 'example.view')?.title).toBe('Before');
        expect(
            registry.update(
                'example',
                'view',
                { id: 'example.view', title: 'After', kind: 'custom', region: 'secondary' },
                { load: async () => ({ default: component as Component }) }
            )
        ).toBe(true);
        await release();
        expect(titles).toEqual(['Before', 'After', 'undefined']);
        expect(
            registry.update(
                'example',
                'view',
                { id: 'example.view', title: 'Late', kind: 'custom', region: 'secondary' },
                { component: component as Component }
            )
        ).toBe(false);
        stop();
        await bench.disposeRegistrations();
    });
});
