import { createContext } from "svelte";
import type { AppPlatform } from "./types";

export const [usePlatform, providePlatform] = createContext<AppPlatform>();
