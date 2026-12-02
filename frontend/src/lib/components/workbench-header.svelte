<script lang="ts" module>
    import { PanelBottom, PanelLeft, PanelRight } from "@lucide/svelte";

    export const paneIcons = { primary: PanelLeft, panel: PanelBottom, secondary: PanelRight };
</script>

<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import * as Tooltip from "$lib/components/ui/tooltip";
    import { useActions } from "$lib/modules/action/context";
    import { actionIDs } from "$lib/modules/action/ids";
    import { formatShortcut } from "$lib/modules/action/shortcuts";
    import { t } from "$lib/i18n";
    import type { HeaderAction } from "$lib/contributions";
    import { Copy, Minus, Search, Square, X } from "@lucide/svelte";
    import type { Snippet } from "svelte";
    import mark from "./milo-mark.svg";

    interface Props {
        appName: string;
        desktop?: typeof import("@wailsio/runtime");
        customTitlebar: boolean;
        applicationMenu: Snippet;
        items: readonly HeaderAction[];
    }

    let { appName, desktop, customTitlebar, applicationMenu, items }: Props = $props();
    const actions = useActions();
    let searchBinding = $derived($actions.find(({ id }) => id === actionIDs.search)?.binding);
    let searchShortcut = $derived(searchBinding ? formatShortcut(searchBinding) : "");
    let header: HTMLElement;
    let maximized = $state(false);

    const tooltip = Tooltip.createTether<string>();
    const report = (error: unknown) => console.error("Could not control the window", error);

    $effect(() => {
        if (!desktop || !customTitlebar) return;
        const { Events, Window } = desktop;
        let observed = false;
        let disposed = false;

        const offMaximize = Events.On(Events.Types.Common.WindowMaximise, () => {
            observed = true;
            maximized = true;
        });
        const offRestore = Events.On(Events.Types.Common.WindowUnMaximise, () => {
            observed = true;
            maximized = false;
        });
        void Window.IsMaximised()
            .then((value) => {
                if (!disposed && !observed) maximized = value;
            })
            .catch(report);

        const doubleClick = (event: MouseEvent) => {
            if (
                event.button === 0 &&
                event.target instanceof Element &&
                !event.target.closest("[data-header-control]")
            ) {
                void Window.ToggleMaximise().catch(report);
            }
        };
        header.addEventListener("dblclick", doubleClick);
        return () => {
            disposed = true;
            offMaximize();
            offRestore();
            header.removeEventListener("dblclick", doubleClick);
        };
    });
</script>

{#snippet control(
    label: string,
    Icon: HeaderAction["icon"],
    run: () => void,
    controls?: string,
    pressed?: boolean,
    disabled = false,
    destructive = false
)}
    <Tooltip.Trigger tether={tooltip} payload={label}>
        {#snippet child({ props })}
            <Button
                {...props}
                size="icon-xs"
                variant="ghost"
                aria-label={label}
                aria-controls={controls}
                aria-pressed={pressed}
                {disabled}
                class={[
                    "aria-pressed:border-input aria-pressed:bg-background aria-pressed:hover:bg-accent dark:aria-pressed:hover:bg-accent rounded-sm active:translate-y-0",
                    Icon ? "size-7" : "h-7 w-auto px-2",
                    destructive && "hover:bg-destructive dark:hover:bg-destructive hover:text-white",
                ]}
                onclick={run}
            >
                {#if Icon}<Icon class="size-3.5" />{:else}<span>{label}</span>{/if}
            </Button>
        {/snippet}
    </Tooltip.Trigger>
{/snippet}

<Tooltip.Provider>
    <header
        bind:this={header}
        data-region="header"
        class:frameless={customTitlebar}
        class="bg-sidebar grid h-9 shrink-0 grid-cols-[1fr_minmax(0,18rem)_1fr] items-center gap-2 border-b px-2 select-none"
    >
        <div class="flex min-w-max items-center gap-1.5">
            <div class="bg-primary grid size-5 shrink-0 place-items-center rounded-sm">
                <img src={mark} alt={appName} class="size-5 invert dark:invert-0" />
            </div>
            <div data-header-control>
                {@render applicationMenu()}
            </div>
        </div>
        <Tooltip.Trigger tether={tooltip} payload={`${$t("workbench.search")} (${searchShortcut})`}>
            {#snippet child({ props })}
                <Button
                    {...props}
                    data-header-control
                    variant="outline"
                    size="xs"
                    class="min-w-0 justify-center gap-2 rounded-sm shadow-none"
                    aria-haspopup="dialog"
                    data-command-center
                    onclick={() => void actions.invoke({ id: actionIDs.search })}
                >
                    <Search />
                    <span class="truncate">{$t("workbench.search")}</span>
                    <kbd class="text-muted-foreground hidden text-xs lg:inline">{searchShortcut}</kbd>
                </Button>
            {/snippet}
        </Tooltip.Trigger>
        <div class="flex min-w-max items-center gap-0.5 justify-self-end" data-header-control>
            {#each items as item (item.id)}
                {@const enabled =
                    $actions.some(({ id }) => id === item.action.id) &&
                    actions.status(item.action, item.owner) === "enabled"}
                {@render control(
                    $t(item.title),
                    item.icon,
                    () => void actions.invoke(item.action, item.owner),
                    item.controls,
                    item.pressed?.(),
                    !enabled
                )}
            {/each}
            {#if desktop && customTitlebar}
                {@const Window = desktop.Window}
                {@const maximizeLabel = $t(maximized ? "workbench.window.restore" : "workbench.window.maximize")}
                {@render control($t("workbench.window.minimize"), Minus, () => void Window.Minimise().catch(report))}
                {@render control(
                    maximizeLabel,
                    maximized ? Copy : Square,
                    () => void Window.ToggleMaximise().catch(report)
                )}
                {@render control(
                    $t("workbench.window.close"),
                    X,
                    () => void Window.Close().catch(report),
                    undefined,
                    undefined,
                    false,
                    true
                )}
            {/if}
        </div>
    </header>
    <Tooltip.Root tether={tooltip}>
        {#snippet children({ payload })}
            <Tooltip.Content side="bottom" sideOffset={4}>{payload}</Tooltip.Content>
        {/snippet}
    </Tooltip.Root>
</Tooltip.Provider>

<style>
    .frameless {
        --wails-draggable: drag;
    }

    :global([data-header-control]) {
        --wails-draggable: no-drag;
    }
</style>
