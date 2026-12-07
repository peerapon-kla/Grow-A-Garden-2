<script lang="ts">
  import { game } from '../game.svelte'
  import { formatNumber } from '../format'
  import PlantIcon from './PlantIcon.svelte'

  const state = $derived(game.state)
  const totalUnits = $derived(
    state ? state.inventory.reduce((sum, entry) => sum + entry.units, 0) : 0,
  )

  function toggleAutoSell(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    void game.act({ type: 'set_auto_sell', value: input.checked })
  }
</script>

{#if state}
  <div class="panel-toolbar">
    <div class="inv-head">
      <div>
        <div class="section-title">📦 โกดังพืช</div>
        <div class="section-hint">
          {formatNumber(totalUnits)} หน่วย • มูลค่าตลาด {formatNumber(state.inventoryValue)} 💰
        </div>
      </div>
      <button
        type="button"
        class="btn btn-gold"
        disabled={totalUnits === 0 || game.pending > 0}
        onclick={() => void game.act({ type: 'sell_all' })}
      >
        ขายทั้งหมด
      </button>
    </div>

    <label class="toggle-row" class:on={state.autoSell}>
      <span class="toggle-icon">💰</span>
      <span class="toggle-text">
        <span class="toggle-title">ขายอัตโนมัติเมื่อเก็บเกี่ยว</span>
        <span class="toggle-hint">
          {state.autoSell
            ? 'เก็บเกี่ยวแล้วได้เหรียญทันที (ไม่เก็บเข้าออเดอร์)'
            : 'พืชจะถูกเก็บในโกดังเพื่อส่งออเดอร์หรือรอราคาดี'}
        </span>
      </span>
      <span class="switch">
        <input type="checkbox" checked={state.autoSell} onchange={toggleAutoSell} />
        <span class="slider"></span>
      </span>
    </label>

    {#if !state.autoSell && totalUnits > 0}
      <div class="hint-box">
        💡 เก็บพืชไว้ส่งออเดอร์ลูกค้าได้โบนัสสูงกว่าขายตลาด 10–70% และได้ค่าประสบการณ์เพิ่ม
      </div>
    {/if}
  </div>

  {#if state.inventory.length === 0}
    <div class="empty-state">
      <span class="empty-icon">🧺</span>
      <span>โกดังยังว่างอยู่</span>
      <span class="empty-sub">เก็บเกี่ยวพืชที่โตเต็มที่เพื่อนำมาเก็บไว้ที่นี่</span>
    </div>
  {:else}
    <div class="inv-list">
      {#each state.inventory as entry (entry.plantId)}
        {@const plant = game.plantOf(entry.plantId)}
        {#if plant}
          {@const unit = game.unitValue(plant)}
          <div class="list-card">
            <span class="list-emoji"><PlantIcon plantId={plant.id} size={30} /></span>
            <div class="list-main">
              <div class="list-title">
                {plant.name}
                <span class="badge badge-green">{entry.units} หน่วย</span>
              </div>
              <div class="list-sub">
                <span>ราคา/หน่วย {formatNumber(unit)} 💰</span>
                <span class="value-total">รวม {formatNumber(unit * entry.units)} 💰</span>
              </div>
            </div>
            <div class="sell-actions">
              <button
                type="button"
                class="btn btn-xs"
                disabled={game.pending > 0}
                onclick={() => void game.act({ type: 'sell', plantId: plant.id, qty: 1 })}
              >
                ขาย 1
              </button>
              <button
                type="button"
                class="btn btn-xs btn-primary"
                disabled={game.pending > 0}
                onclick={() => void game.act({ type: 'sell', plantId: plant.id, qty: entry.units })}
              >
                ขายหมด
              </button>
            </div>
          </div>
        {/if}
      {/each}
    </div>
  {/if}
{/if}

<style>
  .inv-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
  }

  .toggle-row {
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 8px 10px;
    border-radius: 12px;
    background: #fff;
    border: 1.5px solid var(--line);
    cursor: pointer;
    transition:
      border-color 0.15s,
      background 0.15s;
  }

  .toggle-row.on {
    background: linear-gradient(160deg, #fffbeb, #fef3c7);
    border-color: #fde68a;
  }

  .toggle-icon {
    font-size: 1.05rem;
  }

  .toggle-text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .toggle-title {
    font-size: 0.78rem;
    font-weight: 700;
    color: var(--ink);
  }

  .toggle-hint {
    font-size: 0.66rem;
    color: var(--muted);
    line-height: 1.35;
  }

  .switch {
    position: relative;
    width: 40px;
    height: 22px;
    flex-shrink: 0;
  }

  .switch input {
    position: absolute;
    opacity: 0;
    width: 100%;
    height: 100%;
    margin: 0;
    cursor: pointer;
    z-index: 2;
  }

  .slider {
    position: absolute;
    inset: 0;
    border-radius: 999px;
    background: #d1d5db;
    transition: background 0.18s;
  }

  .slider::before {
    content: '';
    position: absolute;
    top: 3px;
    left: 3px;
    width: 16px;
    height: 16px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.25);
    transition: transform 0.18s ease;
  }

  .switch input:checked + .slider {
    background: var(--green-600);
  }

  .switch input:checked + .slider::before {
    transform: translateX(18px);
  }

  .switch input:focus-visible + .slider {
    box-shadow: var(--ring);
  }

  .inv-list {
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .value-total {
    color: var(--green-700);
    font-weight: 700;
  }

  .sell-actions {
    display: flex;
    flex-direction: column;
    gap: 4px;
    flex-shrink: 0;
  }

  .empty-sub {
    font-size: 0.72rem;
    opacity: 0.8;
  }
</style>
