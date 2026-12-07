<script lang="ts">
  import { game } from '../game.svelte'
  import { formatNumber } from '../format'
  import PlantIcon from './PlantIcon.svelte'

  const state = $derived(game.state)
  const seed = $derived(game.selectedSeed)
  const pending = $derived(game.pending > 0)
  const hasCan = $derived(game.hasEquipment('watering_can'))
  const helpReady = $derived(state?.helpReady ?? false)
  const stock = $derived(state?.sprinklerStock ?? 0)
  const wetting = $derived(
    state ? state.plots.some((plot) => plot.plantId && plot.stage < 3 && !plot.watered) : false,
  )

  const tools = [
    { id: 'water', emoji: '💧', label: 'รดน้ำ' },
    { id: 'harvest', emoji: '🧺', label: 'เก็บเกี่ยว' },
    { id: 'clear', emoji: '⛏️', label: 'ขุด' },
  ] as const

  function seedSlot() {
    if (!seed) {
      game.toast('info', 'เดินไปที่ร้านเมล็ดพันธุ์ในตลาดเพื่อเลือกเมล็ด', '🛒')
      return
    }
    game.toast('info', `กำลังเลือก ${seed.name} — เดินไปที่แปลงว่างเพื่อปลูก`, '🌱', seed.id)
  }

  function sprinklerSlot() {
    if (game.placingSprinkler) {
      game.cancelSprinklerPlacement()
      return
    }
    if (stock <= 0) {
      game.toast('info', 'ซื้อสปริงเกอร์ได้ที่ร้านอุปกรณ์', '💦')
      return
    }
    game.beginSprinklerPlacement()
  }

  function waterAll() {
    if (!hasCan) {
      game.toast('info', 'ไม่พบบัวรดน้ำ — ลองรีเฟรชหน้า', '🚿')
      return
    }
    void game.act({ type: 'water_all' })
  }

  function claimHelp() {
    void game.act({ type: 'claim_help' })
  }
</script>

<div class="hotbar-wrap">
  <div class="hotbar" class:pending aria-label="แถบเครื่องมือทำสวน">
    <div class="tool-group" role="toolbar" aria-label="เครื่องมือ">
      {#each tools as tool (tool.id)}
        <button
          type="button"
          class="hot-slot tool-slot"
          class:active={game.tool === tool.id}
          aria-pressed={game.tool === tool.id}
          aria-label={tool.label}
          title={tool.label}
          disabled={pending}
          onclick={() => game.setTool(tool.id)}
        >
          <span class="slot-emoji">{tool.emoji}</span>
          <span class="slot-label">{tool.label}</span>
        </button>
      {/each}
    </div>

    <button
      type="button"
      class="hot-slot seed-slot"
      class:active={!!seed && game.tool === seed.id}
      class:empty={!seed}
      aria-label={seed ? `เมล็ดที่เลือก ${seed.name}` : 'ยังไม่เลือกเมล็ด'}
      title={seed ? `${seed.name} • ${formatNumber(game.buyPrice(seed))} เหรียญ` : 'ยังไม่เลือกเมล็ด'}
      disabled={pending}
      onclick={seedSlot}
    >
      {#if seed}
        <PlantIcon plantId={seed.id} size={26} />
        <span class="seed-info">
          <span class="seed-name">{seed.name}</span>
          <span class="seed-meta tabular">
            {formatNumber(game.buyPrice(seed))} 💰 • {seed.time} วิ
          </span>
        </span>
      {:else}
        <span class="slot-emoji">🌱</span>
        <span class="seed-info">
          <span class="seed-name">ยังไม่เลือกเมล็ด</span>
          <span class="seed-meta">ไปที่ร้านเมล็ดพันธุ์</span>
        </span>
      {/if}
    </button>

    <button
      type="button"
      class="hot-slot sprinkler-slot"
      class:active={game.placingSprinkler}
      aria-label={`สปริงเกอร์ในสต็อก ${stock} ตัว`}
      title={stock > 0 ? 'วางสปริงเกอร์ในสวน' : 'ยังไม่มีสปริงเกอร์ในสต็อก'}
      disabled={pending}
      onclick={sprinklerSlot}
    >
      <span class="slot-emoji">💦</span>
      <span class="stock-count" class:empty={stock <= 0}>x{stock}</span>
      <span class="slot-label">สปริงเกอร์</span>
    </button>

    {#if hasCan}
      <button
        type="button"
        class="hot-slot water-all-slot"
        aria-label="รดน้ำทั้งสวน"
        title="รดน้ำทุกแปลงที่ยังไม่ได้รับน้ำ"
        disabled={!wetting || pending}
        onclick={waterAll}
      >
        <span class="slot-emoji">🚿</span>
        <span class="slot-label">รดทั้งสวน</span>
      </button>
    {/if}

    {#if helpReady}
      <button
        type="button"
        class="hot-slot help-slot"
        aria-label="ขอเมล็ดฟรี"
        title="เงินหมดแล้ว — ขอเมล็ดฟรีเพื่อเริ่มปลูกใหม่"
        disabled={pending}
        onclick={claimHelp}
      >
        <span class="slot-emoji">🌱</span>
        <span class="slot-label">ขอเมล็ดฟรี</span>
      </button>
    {/if}

    {#if game.placingSprinkler}
      <button
        type="button"
        class="hot-slot cancel-slot"
        aria-label="ยกเลิกโหมดวางสปริงเกอร์"
        title="ยกเลิกโหมดวาง (Esc)"
        onclick={() => game.cancelSprinklerPlacement()}
      >
        <span class="slot-emoji">✕</span>
        <span class="slot-label">ยกเลิกวาง</span>
      </button>
    {/if}
  </div>
</div>

<style>
  .hotbar-wrap {
    position: absolute;
    left: 50%;
    bottom: max(14px, env(safe-area-inset-bottom));
    transform: translateX(-50%);
    z-index: 27;
    display: flex;
    justify-content: center;
    max-width: calc(100vw - 20px);
    pointer-events: none;
  }

  .hotbar {
    display: flex;
    align-items: stretch;
    gap: 5px;
    max-width: 100%;
    padding: 5px;
    border-radius: 16px;
    background: rgba(255, 253, 244, 0.94);
    border: 2px solid rgba(255, 255, 255, 0.85);
    box-shadow: var(--shadow-md);
    pointer-events: auto;
  }

  .tool-group {
    display: flex;
    gap: 4px;
  }

  .hot-slot {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
    min-height: 42px;
    padding: 5px 9px;
    border-radius: 11px;
    border: 1.5px solid var(--line);
    background: #fff;
    color: var(--ink-soft);
    font-size: 0.72rem;
    font-weight: 700;
    line-height: 1.2;
    transition:
      background 0.13s ease,
      border-color 0.13s ease,
      transform 0.1s ease,
      color 0.13s ease;
  }

  .hot-slot:hover:not(:disabled) {
    border-color: var(--green-300);
    transform: translateY(-1px);
  }

  .hot-slot:active:not(:disabled) {
    transform: scale(0.97);
  }

  .hot-slot:disabled {
    opacity: 0.45;
    filter: grayscale(0.35);
  }

  .hot-slot.active {
    background: linear-gradient(180deg, #dcfce7, #bbf7d0);
    border-color: var(--green-500);
    color: var(--green-800);
    box-shadow: inset 0 -2px 0 var(--green-400);
  }

  .slot-emoji {
    font-size: 1.15rem;
    line-height: 1;
    flex-shrink: 0;
  }

  .slot-label {
    white-space: nowrap;
  }

  .seed-slot {
    min-width: 138px;
    justify-content: flex-start;
    background: linear-gradient(170deg, #fffdf4, #f7f9ec);
  }

  .seed-slot.empty {
    border-style: dashed;
    color: var(--muted);
  }

  .seed-info {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 1px;
    min-width: 0;
  }

  .seed-name {
    max-width: 112px;
    font-size: 0.72rem;
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .seed-meta {
    font-size: 0.62rem;
    font-weight: 500;
    color: var(--muted);
    white-space: nowrap;
  }

  .sprinkler-slot {
    position: relative;
    flex-direction: column;
    gap: 0;
    min-width: 56px;
  }

  .sprinkler-slot .slot-label {
    font-size: 0.58rem;
    color: var(--muted);
  }

  .stock-count {
    position: absolute;
    top: 2px;
    right: 3px;
    padding: 0 4px;
    border-radius: 999px;
    background: #e0f2fe;
    color: #075985;
    font-size: 0.58rem;
    font-weight: 800;
    font-variant-numeric: tabular-nums;
  }

  .stock-count.empty {
    background: var(--surface-3);
    color: var(--muted);
  }

  .water-all-slot {
    background: linear-gradient(180deg, #e0f2fe, #bae6fd);
    border-color: #7dd3fc;
    color: #075985;
  }

  .help-slot {
    background: linear-gradient(180deg, #fef9c3, #fde68a);
    border-color: #facc15;
    color: #713f12;
    animation: help-pulse 2.2s ease-in-out infinite;
  }

  @keyframes help-pulse {
    0%,
    100% {
      box-shadow: 0 0 0 0 rgba(250, 204, 21, 0.4);
    }
    50% {
      box-shadow: 0 0 0 5px rgba(250, 204, 21, 0);
    }
  }

  .cancel-slot {
    background: linear-gradient(180deg, #fee2e2, #fecaca);
    border-color: #fca5a5;
    color: #991b1b;
  }

  @media (max-width: 1023px), (pointer: coarse) {
    .hotbar-wrap {
      left: auto;
      right: max(8px, env(safe-area-inset-right));
      bottom: max(14px, calc(env(safe-area-inset-bottom) + 8px));
      transform: none;
      max-width: calc(100vw - 136px);
      justify-content: flex-end;
    }

    .hotbar {
      display: grid;
      grid-template-columns: repeat(4, 40px);
      gap: 3px;
      padding: 4px;
      border-radius: 14px;
    }

    .tool-group {
      display: contents;
    }

    .hot-slot {
      min-width: 0;
      min-height: 40px;
      padding: 4px;
      border-radius: 10px;
    }

    .slot-label,
    .seed-name,
    .seed-meta,
    .sprinkler-slot .slot-label {
      display: none;
    }

    .seed-slot {
      justify-content: center;
    }

    .sprinkler-slot {
      min-width: 0;
    }

    .stock-count {
      top: 1px;
      right: 1px;
      font-size: 0.54rem;
    }

    .slot-emoji {
      font-size: 1.22rem;
    }
  }

  @media (max-width: 360px) {
    .hotbar-wrap {
      right: 6px;
      max-width: calc(100vw - 124px);
    }

    .hotbar {
      grid-template-columns: repeat(4, 36px);
    }

    .hot-slot {
      min-height: 36px;
    }
  }
</style>
