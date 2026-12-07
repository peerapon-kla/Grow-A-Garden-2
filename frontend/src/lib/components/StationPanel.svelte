<script lang="ts">
  import { onMount, tick } from 'svelte'
  import { game } from '../game.svelte'
  import { stationInfo } from '../stationMeta'
  import type { Plant } from '../types'
  import ShopPanel from './ShopPanel.svelte'
  import EquipmentPanel from './EquipmentPanel.svelte'
  import InventoryPanel from './InventoryPanel.svelte'
  import OrdersPanel from './OrdersPanel.svelte'
  import QuestsPanel from './QuestsPanel.svelte'
  import UpgradesPanel from './UpgradesPanel.svelte'

  const station = $derived(game.station)
  const info = $derived(station ? stationInfo(station) : null)

  let closeButton = $state<HTMLButtonElement | null>(null)
  let modalElement = $state<HTMLElement | null>(null)

  const FOCUSABLE =
    'button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])'

  function close() {
    game.closeStation()
  }

  function closeOnBackdrop(event: MouseEvent) {
    if (event.target === event.currentTarget) close()
  }

  function focusables(): HTMLElement[] {
    if (!modalElement) return []
    return Array.from(modalElement.querySelectorAll<HTMLElement>(FOCUSABLE))
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      event.preventDefault()
      close()
      return
    }
    if (event.key !== 'Tab') return
    const items = focusables()
    if (items.length === 0) {
      event.preventDefault()
      return
    }
    const first = items[0]
    const last = items[items.length - 1]
    const active = document.activeElement
    if (event.shiftKey) {
      if (active === first || !modalElement?.contains(active)) {
        event.preventDefault()
        last.focus()
      }
    } else if (active === last || !modalElement?.contains(active)) {
      event.preventDefault()
      first.focus()
    }
  }

  function pickSeed(plant: Plant) {
    game.closeStation()
    game.toast('success', `เลือก ${plant.name} แล้ว — เดินไปปลูกที่สวน`, '🌱', plant.id)
  }

  onMount(() => {
    const previous = document.activeElement
    window.addEventListener('keydown', onKeydown)
    void tick().then(() => closeButton?.focus())
    return () => {
      window.removeEventListener('keydown', onKeydown)
      if (previous instanceof HTMLElement && previous.isConnected) previous.focus()
    }
  })
</script>

{#if station && info}
  <div class="station-backdrop" role="presentation" onclick={closeOnBackdrop}>
    <div
      class="station-modal"
      role="dialog"
      aria-modal="true"
      aria-labelledby="station-title"
      aria-describedby="station-desc"
      bind:this={modalElement}
    >
      <header class="station-head">
        <div class="station-heading">
          <span class="station-icon" aria-hidden="true">{info.icon}</span>
          <div class="station-heading-text">
            <h2 class="station-title" id="station-title">{info.label}</h2>
            <p class="station-blurb" id="station-desc">{info.blurb}</p>
          </div>
        </div>
        <button
          type="button"
          class="station-close"
          aria-label="ปิดแผงร้าน"
          bind:this={closeButton}
          onclick={close}
        >
          ✕
        </button>
      </header>

      <div class="station-body">
        {#if station === 'seeds'}
          <ShopPanel onPick={pickSeed} />
        {:else if station === 'tools'}
          <EquipmentPanel />
        {:else if station === 'produce'}
          <InventoryPanel />
        {:else if station === 'orders'}
          <OrdersPanel />
        {:else if station === 'quests'}
          <QuestsPanel />
        {:else if station === 'upgrade'}
          <UpgradesPanel />
        {/if}
      </div>

      <footer class="station-foot">
        <span class="station-foot-hint">
          {#if station === 'seeds'}
            เลือกเมล็ดแล้วเดินออกไปปลูกในสวน
          {:else if station === 'produce'}
            ราคาขายเปลี่ยนตามตลาด — ขายตอนราคาสูงจะได้กำไรมากขึ้น
          {:else if station === 'tools'}
            อุปกรณ์อยู่ติดตัวตลอด ไม่ต้องซื้อซ้ำ
          {:else}
            กด Esc หรือปุ่ม ✕ เพื่อกลับไปเดินในสวน
          {/if}
        </span>
        <button type="button" class="btn btn-sm btn-ghost" onclick={close}>กลับไปเดินต่อ</button>
      </footer>
    </div>
  </div>
{/if}
<style>
  .station-backdrop {
    position: fixed;
    inset: 0;
    z-index: 60;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
    background: rgba(6, 25, 12, 0.56);
    animation: station-fade 0.18s ease;
  }

  .station-modal {
    width: min(500px, 100%);
    max-height: 86dvh;
    display: flex;
    flex-direction: column;
    border-radius: var(--radius-lg);
    background: var(--surface);
    border: 3px solid #fff;
    box-shadow: var(--shadow-lg);
    overflow: hidden;
    animation: station-in 0.22s cubic-bezier(0.2, 0.9, 0.3, 1.2);
  }

  .station-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 12px 14px;
    background: linear-gradient(160deg, var(--green-700), var(--green-800));
    color: #f0fdf4;
    flex-shrink: 0;
  }

  .station-heading {
    display: flex;
    align-items: center;
    gap: 9px;
    min-width: 0;
  }

  .station-icon {
    display: grid;
    place-items: center;
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.14);
    border: 1.5px solid rgba(255, 255, 255, 0.24);
    font-size: 1.25rem;
  }

  .station-heading-text {
    min-width: 0;
  }

  .station-title {
    font-size: 0.98rem;
    font-weight: 700;
    color: var(--gold-300);
    line-height: 1.25;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .station-blurb {
    font-size: 0.68rem;
    line-height: 1.4;
    color: #bbf7d0;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .station-close {
    display: grid;
    place-items: center;
    width: 34px;
    height: 34px;
    flex-shrink: 0;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.16);
    border: 1.5px solid rgba(255, 255, 255, 0.26);
    color: #f0fdf4;
    font-size: 0.9rem;
  }

  .station-close:hover {
    background: rgba(255, 255, 255, 0.28);
  }

  .station-body {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    overflow-x: hidden;
    padding: 12px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .station-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 8px 12px;
    border-top: 1px solid var(--line);
    background: var(--surface-2);
    flex-shrink: 0;
  }

  .station-foot-hint {
    font-size: 0.66rem;
    line-height: 1.4;
    color: var(--muted);
  }

  @keyframes station-fade {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  @keyframes station-in {
    from {
      opacity: 0;
      transform: translateY(14px) scale(0.97);
    }
    to {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
  }

  @media (max-width: 640px) {
    .station-backdrop {
      align-items: flex-end;
      padding: 0;
    }

    .station-modal {
      width: 100%;
      height: 72dvh;
      max-height: 72dvh;
      border-radius: var(--radius-lg) var(--radius-lg) 0 0;
      border-bottom: 0;
      animation: station-sheet-in 0.24s cubic-bezier(0.2, 0.9, 0.3, 1.15);
    }

    .station-head {
      padding: 10px 12px;
    }

    .station-close {
      width: 44px;
      height: 44px;
      font-size: 1rem;
    }

    .station-blurb {
      white-space: normal;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }

    .station-body {
      padding: 10px;
      padding-bottom: max(10px, env(safe-area-inset-bottom));
    }

    .station-foot {
      padding-bottom: max(8px, env(safe-area-inset-bottom));
    }

    .station-foot-hint {
      display: none;
    }

    .station-foot .btn {
      width: 100%;
      min-height: 44px;
    }

    /* ปุ่มทุกปุ่มในแผงต้องแตะง่ายบนมือถือ (>= 44px) */
    .station-body :global(.btn),
    .station-body :global(.chip) {
      min-height: 44px;
    }

    .station-body :global(.search-input) {
      min-height: 40px;
    }
  }

  @keyframes station-sheet-in {
    from {
      opacity: 0;
      transform: translateY(40px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
</style>
