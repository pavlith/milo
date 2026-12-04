import { createContext } from "svelte";
import type { Readable } from "svelte/store";
import type { Locale } from "../../i18n.ts";
import type { EditorChoice } from "@milo-platform/workbench/editors/model";
import type { WorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";
import type { registerMobileDiagnostics } from "./diagnostics.ts";
import type { connectMobileExtensions } from "./extensions.ts";
import type { createMobileNavigation } from "@milo-platform/workbench/mobile/navigation";
import type { createMobilePreferences } from "./preferences.ts";
import type { createMobileSearch } from "@milo-platform/workbench/mobile/search";

export const mobileOwner = "milo.mobile";
export const homeId = mobileOwner + ".home";
export const searchId = mobileOwner + ".search";
export const settingsId = mobileOwner + ".settings";
export const aboutId = mobileOwner + ".about";
export const aboutAction = aboutId + ".open";

export const [getMobileContext, setMobileContext] = createContext<{
    runtime: WorkbenchRuntime;
    visible: Readable<boolean>;
    locale: Readable<Locale>;
    navigation: ReturnType<typeof createMobileNavigation>;
    preferences: ReturnType<typeof createMobilePreferences>;
    settingsCategory: import("svelte/store").Writable<string | undefined>;
    extensions: ReturnType<typeof connectMobileExtensions>;
    diagnostics: ReturnType<typeof registerMobileDiagnostics>;
    search: ReturnType<typeof createMobileSearch>;
    choices: Readable<readonly EditorChoice[]>;
    openSettingsPage: (id: string, section?: string) => void;
    openResource: (choice: string) => Promise<boolean>;
}>();
