<script lang="ts">
    import StatusBar from "@milo-platform/workbench/components/status-bar.svelte";
    import type { EditorStatus, StatusItem } from "@milo-platform/workbench/contributions";
    import { useSystemState } from "$lib/modules/system-state";
    import { editorStatusID, preference } from "./settings/state";
    const { settings } = useSystemState();
    let props: EditorStatus & { items: readonly StatusItem[] } = $props();
</script>

<StatusBar {...props} showEditorStatus={preference($settings, editorStatusID)?.value.enabled ?? true} />
