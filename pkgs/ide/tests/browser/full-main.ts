import { mount } from 'svelte';
import '../../src/lib/styles.css';
import FullWorkbench from './FullWorkbench.svelte';
const target = document.getElementById('app')!;
mount(FullWorkbench, { target, props: { name: 'Full workbench' } });
mount(FullWorkbench, { target, props: { name: 'Other workbench' } });
