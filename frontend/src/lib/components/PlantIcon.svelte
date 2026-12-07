<script lang="ts">
  import { plantIconUrl } from '../plantIcons'

  interface Props {
    plantId: string
    size: number
    fallback?: string
  }

  let { plantId, size, fallback = '🌱' }: Props = $props()
  const src = $derived(plantIconUrl(plantId))
</script>

{#if src}
  <img {src} alt="" width={size} height={size} decoding="async" draggable="false" />
{:else}
  <span aria-hidden="true">{fallback}</span>
{/if}

<style>
  img {
    vertical-align: middle;
    object-fit: contain;
    flex-shrink: 0;
  }
</style>
