import { LocaleService } from '../i18n/locale';
import type { WorkbenchState } from '../workbench/state.svelte';
export function createLocaleService(bench: WorkbenchState) {
    return new LocaleService(bench.prefs, bench.events);
}
