import { Controller } from './base';
import { initializeExtensions } from '../extensions/initialize';
import type { Extension } from '../extensions/contributions.svelte';

/** @deprecated Use the extension runtime directly. */
export class ExtensionController extends Controller {
    initView(items?: Extension[]) {
        return initializeExtensions(this.bench, items);
    }
}
