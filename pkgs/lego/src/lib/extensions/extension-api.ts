import { toCommand, type Action2, type ActionConstructor } from '../monaco/actions';
import type { WorkbenchState } from '../workbench/state.svelte';
import type { Command, Extension } from './contributions.svelte';
export function createExtensionServices(bench: WorkbenchState) {
    const listen = bench.events.listen;
    const registerAction = (input: Command | Action2 | ActionConstructor) => {
        const item = toCommand(input);
        const id = 'command:' + item.id;
        bench.extensions.load({ id, commands: [item] }, bench);
        return { dispose: () => bench.extensions.unload(id) };
    };
    return {
        menuBar: {
            setMenus: (menus: import('../commands/menu.svelte').MenuGroup[]) =>
                bench.commands.menu.setMenus(menus),
            append: (item: Command, parent?: string) => bench.commands.menu.append(item, parent),
            update: (id: string, patch: Partial<Command>) => bench.commands.menu.update(id, patch),
            getMenuById: (id: string) => bench.commands.menu.getMenuById(id),
            reset: () => bench.commands.menu.reset(),
            remove: (id: string) => bench.commands.menu.remove(id),
            getMenuItem: (id: string) => bench.commands.get(id),
            getMenus: () => bench.commands.menus,
            onSelect: listen('command'),
        },
        extension: {
            registerAction,
            executeCommand: (id: string, ...args: unknown[]) =>
                bench.commands.executeCommand(id, ...args),
            isLoaded: () => bench.extensions.initialized,
            setLoaded: (flag = true) => (bench.extensions.initialized = flag),
            splitLanguagesExts: (items: Extension[]): [Extension[], Extension[]] => [
                items.filter((item) => item.contributes?.languages?.length),
                items.filter((item) => !item.contributes?.languages?.length),
            ],
            reset: () => bench.extensions.dispose(),
            load: (items: Extension[]) => items.forEach((item) => bench.extensions.load(item, bench)),
            add: (items: Extension[]) => bench.extensions.add(items),
            activate: (items: Extension[]) => bench.extensions.activate(items, bench),
            inactive: (filter: (extension: Extension) => boolean) => bench.extensions.inactive(filter),
            getExtension: (id: string) => bench.extensions.getExtension(id),
            getAllExtensions: () => bench.extensions.getAllExtensions(),
            dispose: (id: string) => bench.extensions.unload(id),
            disposeAll: () => bench.extensions.dispose(),
        },
    };
}
