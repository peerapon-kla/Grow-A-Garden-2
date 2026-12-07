<script lang="ts">
  import { game } from '../game.svelte'
  import PlantIcon from './PlantIcon.svelte'
</script>

<div class="toast-stack" aria-live="polite" aria-atomic="false">
  {#each game.toasts as toast (toast.id)}
    <button
      type="button"
      class="toast {toast.kind}"
      title="คลิกเพื่อปิด"
      onclick={() => game.dismissToast(toast.id)}
    >
      <span class="toast-emoji">
        {#if toast.plantId}
          <PlantIcon plantId={toast.plantId} size={24} fallback={toast.icon} />
        {:else}
          {toast.icon}
        {/if}
      </span>
      <span class="toast-text">{toast.text}</span>
    </button>
  {/each}
</div>
