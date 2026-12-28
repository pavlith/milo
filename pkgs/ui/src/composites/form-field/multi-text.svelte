<script lang="ts">
    // Adapted from Temphia lib/core/form/_multi_text.svelte (MIT, see Temphia-LICENSE).
    import { Input } from "../../components/input";
    import { Button } from "../../components/button";
    let { id, values, label, disabled, onchange, locale = "en", limit = 128 }: {
        id?: string; values: readonly string[]; label: string; disabled?: boolean;
        onchange: (values: string[]) => void; locale?: "en" | "ru"; limit?: number;
    } = $props();

    let next = $state("");
    function changeInner(index: number, value: string) {
        const updated = [...values];
        updated[index] = value;
        onchange(updated);
    }
    function removeInner(index: number) {
        onchange(values.filter((_, idx) => idx !== index));
    }
    function append() {
        if (disabled || values.length >= limit || !next.trim() || values.includes(next.trim())) return;
        onchange([...values, next.trim()]);
        next = "";
    }
</script>

{#each values as value, index}
    <div>
        <Input aria-label={label + " " + (index + 1)} {disabled} {value} oninput={event => changeInner(index, event.currentTarget.value)}/>
        <Button type="button" variant="ghost" size="xs" {disabled} onclick={() => removeInner(index)}>{locale === "ru" ? "Удалить" : "Remove"}</Button>
    </div>
{/each}
<div>
    <Input {id} aria-label={label} {disabled} bind:value={next} onkeydown={event => {
        if (event.key === "Enter" && !event.isComposing) { event.preventDefault(); append(); }
    }}/>
    <Button type="button" variant="outline" size="xs" disabled={disabled || values.length >= limit || !next.trim() || values.includes(next.trim())} onclick={append}>
        {locale === "ru" ? "Добавить" : "Add"}
    </Button>
</div>

<style>
    div { display: flex; gap: var(--milo-space-2); align-items: center; min-inline-size: 0; }
</style>
