import { describe, expect, it } from 'vitest';
import { readResourceDrag, writeResourceDrag } from './drag';

function drag() {
    const values = new Map<string, string>();
    return { dataTransfer: {
        setData: (key: string, value: string) => values.set(key, value),
        getData: (key: string) => values.get(key) ?? '',
    } } as unknown as DragEvent;
}
describe('resource drag ownership', () => {
    it('preserves resource and source group only for the originating workbench', () => {
        const owner = {}, other = {}, event = drag();
        writeResourceDrag(event, owner, { path: 'same.txt', group: 'two' });
        expect(readResourceDrag(event, owner)).toMatchObject({ path: 'same.txt', group: 'two' });
        expect(readResourceDrag(event, other)).toBeUndefined();
    });
    it('ignores malformed external data', () => {
        const event = drag();
        event.dataTransfer!.setData('application/x-pavlith-ide-resource', '{');
        expect(readResourceDrag(event, {})).toBeUndefined();
    });
});
