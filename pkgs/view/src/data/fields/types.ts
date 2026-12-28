import type { ComponentProps } from "svelte";
import ResourcePicker from "../../resources/resource-picker.svelte";
import ResourceLink from "../../resources/resource-link.svelte";
/** Consumers supply their existing authorized Resource Resolver and picker. */
export type FieldResources = {
    picker: Omit<ComponentProps<typeof ResourcePicker<string>>, "onPick" | "onCancel" | "selection">;
    providerType?: (provider: string) => { owner: string; type: string };
    address: (provider: string, id: string) => string;
    link?: (address: string) => Omit<ComponentProps<typeof ResourceLink>, "address" | "locale">;
};
