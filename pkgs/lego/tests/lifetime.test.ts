import { describe, expect, it } from 'vitest';
import { Lifetime } from '../src/lib/core/lifetime';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';

describe('Lifetime', () => {
    it('aborts before releasing resources in reverse order exactly once', () => {
        const scope = new Lifetime();
        const calls: string[] = [];
        scope.add(() => calls.push('first'));
        scope.add(() => {
            expect(scope.signal.aborted).toBe(true);
            calls.push('second');
        });
        scope.dispose();
        scope.dispose();
        expect(calls).toEqual(['second', 'first']);
    });

    it('continues after errors and immediately releases late registrations', () => {
        const errors: unknown[] = [];
        const scope = new Lifetime((error) => errors.push(error));
        const calls: string[] = [];
        scope.add(() => calls.push('remaining'));
        const early = scope.add(() => calls.push('early'));
        early();
        early();
        scope.add(() => { throw Error('cleanup'); });
        scope.dispose();
        scope.add(() => calls.push('late'));
        expect(calls).toEqual(['early', 'remaining', 'late']);
        expect(errors).toHaveLength(1);
    });
});

describe('Workbench lifetime', () => {
    const create = () => new WorkbenchState({ name: 'Test', files: [] });

    it('isolates workbench cancellation and registrations', () => {
        const first = create();
        const second = create();
        let released = 0;
        first.api.onDispose(() => released++);
        first.disposeRegistrations();
        first.disposeRegistrations();
        expect(released).toBe(1);
        expect(first.api.signal.aborted).toBe(true);
        expect(second.api.signal.aborted).toBe(false);
        second.disposeRegistrations();
    });

    it('aborts extension scope on unload without disposing the workbench', () => {
        const bench = create();
        const calls: string[] = [];
        let signal: AbortSignal | undefined;
        bench.extensions.load({
            id: 'test.scope',
            activate(_bench, context) {
                signal = context.signal;
                context.onDispose(() => calls.push('registered'));
                return () => calls.push('returned');
            },
        }, bench);
        bench.extensions.unload('test.scope');
        expect(signal?.aborted).toBe(true);
        expect(calls).toEqual(['returned', 'registered']);
        expect(bench.api.signal.aborted).toBe(false);
        bench.disposeRegistrations();
        expect(calls).toHaveLength(2);
    });

    it('rolls back registrations and aborts extension scope on failed activation', () => {
        const bench = create();
        let signal: AbortSignal | undefined;
        let released = false;
        expect(() => bench.extensions.load({
            id: 'test.failure',
            commands: [{ id: 'test.command', title: 'Test', run: () => {} }],
            activate(_bench, context) {
                signal = context.signal;
                context.onDispose(() => { released = true; });
                throw Error('activation failed');
            },
        }, bench)).toThrow('activation failed');
        expect(released).toBe(true);
        expect(signal?.aborted).toBe(true);
        expect(bench.extensions.commands.has('test.command')).toBe(false);
        expect(bench.extensions.loaded.has('test.failure')).toBe(false);
        bench.disposeRegistrations();
    });
});
