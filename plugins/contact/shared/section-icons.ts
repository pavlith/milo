import type { ResourceIcon } from "@milo-platform/plugin-ui";
import type { sections } from "./client";

export const sectionIcons = {
    all: "contact",
    persons: "user",
    organizations: "building",
    favorites: "star",
    groups: "folder",
} as const satisfies Record<typeof sections[number], ResourceIcon>;
