<script lang="ts">
    import { useWorkbench } from '../core/context';
    import type { ILocalizeProps } from './locale';
    let { sourceKey, defaultValue, args = [] }: ILocalizeProps = $props();
    const service = useWorkbench().i18n;
</script>

{service.localize(sourceKey, defaultValue, ...args)}
