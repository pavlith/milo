import type { WorkbenchState } from '../workbench/state.svelte';

export interface QuickAccessItem {
    id: string;
    label: string;
    select(): unknown;
}

export interface QuickAccessProvider {
    prefix: string;
    label: string;
    items(query: string): QuickAccessItem[];
}

export class QuickAccess {
    private providers = new Map<string, QuickAccessProvider>();
    active = $state.raw<QuickAccessProvider>();
    query = $state('');
    items = $derived(this.active?.items(this.query) ?? []);

    register(provider: QuickAccessProvider) {
        this.providers.set(provider.prefix, provider);
        return {
            dispose: () => {
                if (this.providers.get(provider.prefix) === provider)
                    this.providers.delete(provider.prefix);
                if (this.active === provider) this.close();
            },
        };
    }

    show(value: string) {
        const provider = [...this.providers.values()]
            .filter((entry) => value.startsWith(entry.prefix))
            .sort((a, b) => b.prefix.length - a.prefix.length)[0];
        if (!provider) return false;
        this.open(provider, value.slice(provider.prefix.length).trimStart());
        return true;
    }

    open(provider: QuickAccessProvider, query = '') {
        this.query = query;
        this.active = provider;
    }

    close() {
        this.active = undefined;
    }

    dispose() {
        this.close();
        this.query = '';
        this.providers.clear();
    }
}

export function showChoices(bench: WorkbenchState, label: string, choices: () => QuickAccessItem[]) {
    bench.quickAccess.open({
        prefix: '',
        label,
        items: (query) =>
            choices().filter((item) => item.label.toLowerCase().includes(query.trim().toLowerCase())),
    });
}
