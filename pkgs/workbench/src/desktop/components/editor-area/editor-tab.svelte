<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { cn } from "@milo-platform/ui/utils";
    import {
        ContextMenu,
        ContextMenuContent,
        ContextMenuItem,
        ContextMenuLabel,
        ContextMenuSeparator,
        ContextMenuTrigger,
    } from "@milo-platform/ui/context-menu";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import type { CloseMode, Direction } from "@milo-platform/workbench/editors/model";
    import { Circle, Pin, X, type LucideProps } from "@lucide/svelte";
    import type { Component } from "svelte";

    interface Props {
        name: string;
        icon?: Component<LucideProps>;
        active: boolean;
        pinned: boolean;
        dirty?: boolean;
        preview?: boolean;
        focusedGroup?: boolean;
        tabId?: string;
        onpromote?: () => void;
        onnew?: () => void;
        onothergroup?: () => void;
        canMoveLeft: boolean;
        canMoveRight: boolean;
        onclick: () => void;
        onkeydown?: (event: KeyboardEvent) => void;
        onclose: (type: CloseMode) => void;
        onpin: (pinned: boolean) => void;
        onmove: (direction: Direction) => void;
    }

    let {
        name,
        icon: Icon,
        active,
        pinned,
        dirty = false,
        preview = false,
        focusedGroup = true,
        tabId,
        onpromote,
        onnew,
        onothergroup,
        canMoveLeft,
        canMoveRight,
        onclick,
        onkeydown,
        onclose,
        onpin,
        onmove,
    }: Props = $props();
    let button: HTMLButtonElement | undefined = $state();

    $effect(() => {
        if (active) button?.scrollIntoView({ block: "nearest", inline: "nearest" });
    });

    const openContextMenu = (event: KeyboardEvent) => {
        if (event.key !== "ContextMenu" && !(event.shiftKey && event.key === "F10")) return;

        const target = event.currentTarget as HTMLElement;
        const { left, bottom } = target.getBoundingClientRect();
        event.preventDefault();
        target.dispatchEvent(
            new MouseEvent("contextmenu", { bubbles: true, cancelable: true, clientX: left, clientY: bottom })
        );
    };
</script>

<ContextMenu>
    <ContextMenuTrigger>
        {#snippet child({ props })}
            <div
                {...props}
                onkeydown={openContextMenu}
                role="group"
                aria-label={name}
                class={cn(
                    "group/tab relative flex h-full max-w-60 items-center border-t border-r border-t-transparent",
                    active
                        ? focusedGroup
                            ? "border-t-primary bg-background text-foreground"
                            : "border-t-muted-foreground bg-background text-foreground"
                        : "text-muted-foreground hover:bg-accent hover:text-accent-foreground active:bg-pressed"
                )}
            >
                <button
                    bind:this={button}
                    type="button"
                    class="ui-focus flex h-full min-w-0 items-center gap-1.5 px-2 text-sm"
                    aria-pressed={active}
                    aria-label={[name, pinned && $t("workbench.tab.pinned"), dirty && $t("workbench.editor.dirty"), preview && $t("workbench.editor.preview")].filter(Boolean).join(" · ")}
                    data-editor-tab-button={tabId}
                    title={name}
                    ondblclick={onpromote}
                    onauxclick={(event) => {
                        if (event.button !== 1) return;
                        event.preventDefault();
                        onclose("self");
                    }}
                    {onclick}
                    {onkeydown}
                >
                    {#if Icon}<Icon class="text-muted-foreground size-toolbar-icon shrink-0" aria-hidden="true" />{/if}
                    <span class="truncate" class:italic={preview}>{name}</span>
                    {#if pinned}
                        <Pin size={12} class="text-muted-foreground shrink-0" aria-hidden="true" />
                    {/if}
                </button>
                <Button
                    variant="ghost"
                    size="icon-xs"
                    class={cn(
                        "group/close text-muted-foreground mr-1 size-5 min-h-0",
                        !active && !dirty && "opacity-0 group-focus-within/tab:opacity-100 group-hover/tab:opacity-100"
                    )}
                    aria-label={$t("workbench.tab.close", name)}
                    onclick={() => onclose("self")}
                >
                    {#if dirty}
                        <Circle
                            size={8}
                            aria-hidden="true"
                            class="size-2 fill-current group-hover/close:hidden group-focus-visible/close:hidden"
                        />
                    {/if}
                    <X
                        aria-hidden="true"
                        class={cn(
                            "size-toolbar-icon",
                            dirty && "hidden group-hover/close:block group-focus-visible/close:block"
                        )}
                    />
                </Button>
            </div>
        {/snippet}
    </ContextMenuTrigger>
    <ContextMenuContent class="min-w-48">
        <ContextMenuLabel>{name}</ContextMenuLabel>
        <ContextMenuSeparator />
        <ContextMenuItem onSelect={() => onclose("self")}>{$t("pane.header.menu.close.self")}</ContextMenuItem>
        <ContextMenuItem onSelect={() => onclose("others")}>{$t("pane.header.menu.close.others")}</ContextMenuItem>
        <ContextMenuItem onSelect={() => onclose("right")}>{$t("pane.header.menu.close.right")}</ContextMenuItem>
        <ContextMenuItem onSelect={() => onclose("all")}>{$t("pane.header.menu.close.all")}</ContextMenuItem>
        <ContextMenuSeparator />
        <ContextMenuItem onSelect={() => onpin(!pinned)}>
            {$t(pinned ? "pane.header.menu.unpin" : "pane.header.menu.pin")}
        </ContextMenuItem>
        <ContextMenuSeparator />
        <ContextMenuItem disabled={!canMoveLeft} onSelect={() => onmove(-1)}>
            {$t("workbench.tab.moveLeft")}
        </ContextMenuItem>
        <ContextMenuItem disabled={!canMoveRight} onSelect={() => onmove(1)}>
            {$t("workbench.tab.moveRight")}
        </ContextMenuItem>
        {#if onothergroup || onnew || (preview && onpromote)}
            <ContextMenuSeparator />
            {#if preview && onpromote}
                <ContextMenuItem onSelect={onpromote}>{$t("workbench.editor.keepOpen")}</ContextMenuItem>
            {/if}
            {#if onnew}
                <ContextMenuItem onSelect={onnew}>{$t("workbench.editor.newInstance")}</ContextMenuItem>
            {/if}
            {#if onothergroup}
                <ContextMenuItem onSelect={onothergroup}>{$t("workbench.editor.moveGroup")}</ContextMenuItem>
            {/if}
        {/if}
    </ContextMenuContent>
</ContextMenu>
