import { createContext } from 'svelte';
import type { WorkbenchAPI } from './api';

export const [useWorkbench, provideWorkbench] = createContext<WorkbenchAPI>();

/** @deprecated Use useWorkbench. */
export const getMolecule = useWorkbench;
/** @deprecated Use provideWorkbench. */
export const provideMolecule = provideWorkbench;
