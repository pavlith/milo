<script lang="ts">
    import type { Snippet } from 'svelte';
    import {
        ContextMenu,
        ContextMenuContent,
        ContextMenuItem,
        ContextMenuLabel,
        ContextMenuSeparator,
        ContextMenuTrigger,
    } from '@milo-platform/ui/context-menu';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();
    import type { CloseMode, Direction } from '@pavlith/ide/runtime/editors/model';

    interface Props {
        children: Snippet;
        extras?: Snippet;
        name: string;
        pinned: boolean;
        preview?: boolean;
        onpromote?: () => void;
        onnew?: () => void;
        onothergroup?: () => void;
        canMoveLeft: boolean;
        canMoveRight: boolean;
        onclose: (type: CloseMode) => void;
        onpin: (pinned: boolean) => void;
        onmove: (direction: Direction) => void;
    }

    let {
        children,
        extras,
        name,
        pinned,
        preview = false,
        onpromote,
        onnew,
        onothergroup,
        canMoveLeft,
        canMoveRight,
        onclose,
        onpin,
        onmove,
    }: Props = $props();
    const openContextMenu = (event: KeyboardEvent) => {
        if (event.key !== 'ContextMenu' && !(event.shiftKey && event.key === 'F10')) return;

        const target = event.currentTarget as HTMLElement;
        const { left, bottom } = target.getBoundingClientRect();
        event.preventDefault();
        target.dispatchEvent(
            new MouseEvent('contextmenu', {
                bubbles: true,
                cancelable: true,
                clientX: left,
                clientY: bottom,
            })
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
                class="flex h-full"
            >
                {@render children()}
            </div>
        {/snippet}
    </ContextMenuTrigger>
    <ContextMenuContent class="min-w-48">
        <ContextMenuLabel>{name}</ContextMenuLabel>
        {@render extras?.()}
        <ContextMenuSeparator />
        <ContextMenuItem onSelect={() => onclose('self')}>
            {$t('pane.header.menu.close.self')}
        </ContextMenuItem>
        <ContextMenuItem onSelect={() => onclose('others')}>
            {$t('pane.header.menu.close.others')}
        </ContextMenuItem>
        <ContextMenuItem onSelect={() => onclose('right')}>
            {$t('pane.header.menu.close.right')}
        </ContextMenuItem>
        <ContextMenuItem onSelect={() => onclose('all')}>
            {$t('pane.header.menu.close.all')}
        </ContextMenuItem>
        <ContextMenuSeparator />
        <ContextMenuItem onSelect={() => onpin(!pinned)}>
            {$t(pinned ? 'pane.header.menu.unpin' : 'pane.header.menu.pin')}
        </ContextMenuItem>
        <ContextMenuSeparator />
        <ContextMenuItem disabled={!canMoveLeft} onSelect={() => onmove(-1)}>
            {$t('workbench.tab.moveLeft')}
        </ContextMenuItem>
        <ContextMenuItem disabled={!canMoveRight} onSelect={() => onmove(1)}>
            {$t('workbench.tab.moveRight')}
        </ContextMenuItem>
        {#if onothergroup || onnew || (preview && onpromote)}
            <ContextMenuSeparator />
            {#if preview && onpromote}
                <ContextMenuItem onSelect={onpromote}>{$t('workbench.editor.keepOpen')}</ContextMenuItem>
            {/if}
            {#if onnew}
                <ContextMenuItem onSelect={onnew}>{$t('workbench.editor.newInstance')}</ContextMenuItem>
            {/if}
            {#if onothergroup}
                <ContextMenuItem onSelect={onothergroup}>
                    {$t('workbench.editor.moveGroup')}
                </ContextMenuItem>
            {/if}
        {/if}
    </ContextMenuContent>
</ContextMenu>
