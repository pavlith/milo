import { createContext } from 'svelte';
import type { Molecule } from './api';

export const [getMolecule, provideMolecule] = createContext<Molecule>();
