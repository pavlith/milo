<script lang="ts">
    import { Tooltip as TooltipPrimitive } from "bits-ui";
    import { tooltipDelay } from "@milo-platform/theme/appearance";

    let {
        delayDuration = tooltipDelay,
        skipDelayDuration = 0,
        ignoreNonKeyboardFocus = true,
        ...restProps
    }: TooltipPrimitive.ProviderProps = $props();
</script>

<TooltipPrimitive.Provider {delayDuration} {skipDelayDuration} {ignoreNonKeyboardFocus} {...restProps} />
