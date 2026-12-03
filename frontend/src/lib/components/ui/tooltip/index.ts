export { default as Content } from "./tooltip-content.svelte";
export { default as Provider } from "./tooltip-provider.svelte";
export { default as Trigger } from "./tooltip-trigger.svelte";
export { default as Root } from "./tooltip.svelte";
import { Tooltip } from "bits-ui";
export const createTether = Tooltip.createTether;
