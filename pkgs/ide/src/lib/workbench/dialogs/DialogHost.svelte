<script lang="ts">
    import Modal from '../../components/overlay/Modal.svelte';
    import * as Dialog from '@milo-platform/ui/dialog';
    import { Button } from '@milo-platform/ui/button';
    import { Input } from '@milo-platform/ui/input';
    import type { Dialogs } from '../dialogs.svelte';
    let { dialogs, t }: { t: (key: string) => string; dialogs: Dialogs } = $props();
    let value = $state('');
    let input = $state<HTMLInputElement>()!;
</script>

{#if dialogs.current}
    {@const request = dialogs.current}
    {#key request}
        <Modal
            closeLabel={t('editor.close')}
            open
            title={request.title}
            onclose={() => {
                if (request === dialogs.current) dialogs.finish(null);
            }}
            onfocusopen={(event) => {
                value = request.initial ?? '';
                if (request.initial !== undefined) {
                    event.preventDefault();
                    input?.focus();
                }
            }}
        >
            <form
                class="space-y-3"
                onsubmit={(event) => {
                    event.preventDefault();
                    dialogs.finish(request.initial === undefined ? '' : value);
                }}
            >
                {#if request.initial !== undefined}
                    <Input bind:ref={input} bind:value aria-label={request.title} required />
                {/if}
                <Dialog.Footer>
                    <Button type="button" variant="outline" onclick={() => dialogs.finish(null)}>
                        {t('dialog.cancel')}
                    </Button>
                    <Button type="submit">
                        {t(request.initial === undefined ? 'dialog.confirm' : 'dialog.ok')}
                    </Button>
                </Dialog.Footer>
            </form>
        </Modal>
    {/key}
{/if}
