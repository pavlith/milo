import { vi } from 'vitest';

// State tests exercise the host contract without starting Monaco's DOM and workers.
// Real editor behavior must be verified separately in a browser.
vi.mock('../src/lib/editor/monaco', () => ({
    monaco: { editor: { create: () => { throw Error('Monaco requires a browser'); } } },
}));
