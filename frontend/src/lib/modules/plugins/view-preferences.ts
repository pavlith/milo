import type { PreferenceStorage } from "../../platform/types.ts";

/** Only the trusted host chooses profile keys; plugins supply bounded view state. */
export function pluginViewPreferences(storage: PreferenceStorage, owner: string) {
    const key = "milo.workbench.views." + owner;
    const memory = new Map<string,string>();
    const validID = (id: string) => id.startsWith(owner + ".") && id.length <= 256;
    function read() {
        const raw = storage.getItem(key);
        const views = new Map<string,string>();
        if (!raw || raw.length > 65536) return views;
        try {
            const value: unknown = JSON.parse(raw);
            if (!value || typeof value !== "object" || Array.isArray(value)) return views;
            for (const [id,state] of Object.entries(value)) {
                if (views.size >= 32) break;
                if(validID(id) && typeof state === "string" && state.length <= 2048) views.set(id,state);
            }
        } catch { /* Corrupt UI preferences start from defaults, not document data. */ }
        return views;
    }
    return {
        get(id: string) {
            if(!validID(id))return;
            try { return read().get(id) ?? memory.get(id); } catch { return memory.get(id); }
        },
        set(id: string, value: string) {
            if(!validID(id)||value.length>2048)return;
            memory.set(id,value);
            try {
                const views=read();views.set(id,value);
                const raw=JSON.stringify(Object.fromEntries(views));
                if(views.size<=32 && raw.length<=65536 && storage.getItem(key)!==raw)storage.setItem(key,raw);
            } catch { /* Keep this activation's state if profile storage is unavailable. */ }
        },
    };
}
