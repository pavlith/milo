import { createContext } from 'svelte';
import type { WorkbenchAPI } from './api';

export const [useWorkbench, provideWorkbench] = createContext<WorkbenchAPI>();

