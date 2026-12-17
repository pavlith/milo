import { mount } from 'svelte';
import '../../src/lib/styles.css';
import LayoutFixture from './LayoutFixture.svelte';
const target = document.getElementById('app')!;
mount(LayoutFixture, { target, props: { name: 'First' } });
mount(LayoutFixture, { target, props: { name: 'Second' } });
