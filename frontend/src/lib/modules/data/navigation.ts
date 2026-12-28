import { writable } from "svelte/store";
export const dataActivityID = "milo.data.activity";
export const dataEditorID = "milo.data.collection";
export const openDataCollectionID = "milo.data.openCollection";
export const selectedCollection = writable("");

// Native record identities use collectionId:recordId, both validated by local.ValidID.
export function validDataResource(id: string) {
    return /^[0-9a-f]{32}(:[0-9a-f]{32})?$/.test(id);
}

export function dataTarget(ref: { type: string; id: string }) {
    return ref.type === "record" ? ref.id : ref.id.split(":")[0];
}
