import { mount } from 'svelte';
import '../../src/lib/styles.css';
import RuntimeFixture from './RuntimeFixture.svelte';
const target = document.getElementById('app')!;
mount(RuntimeFixture, { target, props: { name: 'Runtime one' } });
mount(RuntimeFixture, { target, props: { name: 'Runtime two' } });
