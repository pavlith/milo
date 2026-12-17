<script lang="ts">
    import { getMolecule } from '../core/context';
    import type { ILocalizeProps } from './locale';
    let { sourceKey, defaultValue, args = [] }: ILocalizeProps = $props();
    const service = getMolecule().i18n;
</script>

{service.localize(sourceKey, defaultValue, ...args)}
