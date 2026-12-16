import type { Component } from "svelte";
import type { LucideProps } from "@lucide/svelte";

export type SidebarActionVisibility = "always" | "hover-focus";

export interface SidebarControl {
    id: string;
    label: string;
    icon?: Component<LucideProps>;
    visibility?: SidebarActionVisibility;
    disabled?: boolean;
    loading?: boolean;
    destructive?: boolean;
    run: (origin: HTMLElement) => void;
}
