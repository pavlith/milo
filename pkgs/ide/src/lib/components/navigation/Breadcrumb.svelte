<script lang="ts">
    import { Breadcrumbs } from '@milo-platform/ui/breadcrumbs';
    let { path, label, onselect }: { path: string; label: string; onselect?: (path: string) => void } =
        $props();
    const items = $derived(
        path.split('/').map((part, index, parts) => ({
            id: String(index),
            label: part,
            current: index === parts.length - 1,
            navigate:
                index < parts.length - 1 && onselect
                    ? () => onselect?.(parts.slice(0, index + 1).join('/'))
                    : undefined,
        }))
    );
</script>

<div class="overflow-x-auto border-b border-border px-4 py-1 text-xs text-muted-foreground">
    <Breadcrumbs {label} {items} />
</div>
