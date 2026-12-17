import { mount } from 'svelte';
import '../../src/lib/styles.css';
import Fixture from './Fixture.svelte';
mount(Fixture, { target: document.getElementById('app')! });
