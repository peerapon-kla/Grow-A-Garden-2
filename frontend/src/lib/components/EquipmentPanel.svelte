<script lang="ts">
  import { game } from '../game.svelte'
  import { formatNumber } from '../format'

  const state = $derived(game.state)
  const can = $derived(game.equipmentDef('watering_can'))
  const sprinkler = $derived(game.equipmentDef('sprinkler'))
  const hasCan = $derived(game.hasEquipment('watering_can'))

  const ownedSprinklers = $derived(state ? state.sprinklers.length : 0)
  const stock = $derived(state?.sprinklerStock ?? 0)
  const maxSprinklers = $derived(state?.sprinklerMax ?? sprinkler?.maxOwned ?? 6)
  const totalSprinklers = $derived(ownedSprinklers + stock)

  function buy(id: string) {
    void game.act({ type: 'buy_equipment', equipment: id })
  }

  function placeSprinkler() {
    if (stock <= 0) {
      game.toast('info', 'ยังไม่มีสปริงเกอร์ในสต็อก — ซื้อก่อนนะ', '💦')
      return
    }
    game.beginSprinklerPlacement()
  }

  function pickup(id: string) {
    void game.act({ type: 'pickup_sprinkler', sprinklerId: id })
  }
</script>

{#if state}
  <div class="equipment-panel">
    {#if !hasCan}
      <div class="warn-box" role="alert">
        <span class="warn-icon">🚿</span>
        <div>
          <strong>ยังไม่มีบัวรดน้ำ — รดน้ำไม่ได้จนกว่าจะซื้อ</strong>
          <span>ซื้อได้ที่การ์ดด้านล่างในราคา {formatNumber(can?.price ?? 60)} 💰</span>
        </div>
      </div>
    {/if}

    <div class="hint-box">💡 อุปกรณ์ซื้อครั้งเดียวใช้ได้ตลอด สปริงเกอร์วางซ้ำได้สูงสุด {maxSprinklers} ตัว</div>

    {#each game.equipmentDefs as def (def.id)}
      {#if def.id === 'watering_can'}
        <div class="equipment-card" class:owned={hasCan}>
          <span class="equipment-emoji">🚿</span>
          <div class="equipment-main">
            <div class="equipment-title">
              {def.name}
              {#if hasCan}
                <span class="badge badge-green">มีแล้ว</span>
              {:else}
                <span class="badge badge-rose">ยังไม่มี</span>
              {/if}
            </div>
            <div class="equipment-desc">{def.description}</div>
            <div class="equipment-meta">ใช้รดน้ำแปลงทีละแปลง หรือกดรดน้ำทั้งสวนจากแถบเครื่องมือ</div>
          </div>
          {#if !hasCan}
            <button
              type="button"
              class="btn btn-sm btn-gold"
              disabled={!game.canAfford(def.price) || game.pending > 0}
              onclick={() => buy(def.id)}
            >
              ซื้อ {formatNumber(def.price)} 💰
            </button>
          {/if}
        </div>
      {:else if def.id === 'sprinkler'}
        <div class="equipment-card sprinkle-card">
          <span class="equipment-emoji">💦</span>
          <div class="equipment-main">
            <div class="equipment-title">
              {def.name}
              <span class="badge badge-sky">มี {totalSprinklers}/{maxSprinklers}</span>
            </div>
            <div class="equipment-desc">
              รดน้ำแปลงอัตโนมัติในรัศมี {def.radius ?? 4.2} ม.
              — วางในสวนแล้วพืชที่ยังไม่โตจะได้รับน้ำเองทุกวินาที
            </div>
            <div class="stat-row">
              <span class="stat-pill">วางแล้ว <strong>{ownedSprinklers}</strong></span>
              <span class="stat-pill">ในสต็อก <strong>{stock}</strong></span>
              <span class="stat-pill">สูงสุด <strong>{maxSprinklers}</strong></span>
            </div>
            <div class="equipment-actions">
              <button
                type="button"
                class="btn btn-sm btn-gold"
                disabled={
                  totalSprinklers >= maxSprinklers ||
                  !game.canAfford(def.price) ||
                  game.pending > 0
                }
                onclick={() => buy(def.id)}
              >
                ซื้อ {formatNumber(def.price)} 💰
              </button>
              <button
                type="button"
                class="btn btn-sm btn-primary"
                disabled={stock <= 0 || game.pending > 0}
                onclick={placeSprinkler}
              >
                วางในสวน
              </button>
            </div>
          </div>
        </div>
      {:else}
        <div class="equipment-card">
          <span class="equipment-emoji">{def.emoji}</span>
          <div class="equipment-main">
            <div class="equipment-title">{def.name}</div>
            <div class="equipment-desc">{def.description}</div>
          </div>
          <button
            type="button"
            class="btn btn-sm btn-gold"
            disabled={!game.canAfford(def.price) || game.pending > 0}
            onclick={() => buy(def.id)}
          >
            ซื้อ {formatNumber(def.price)} 💰
          </button>
        </div>
      {/if}
    {/each}

    <div class="placed-section">
      <div class="section-title">
        📍 สปริงเกอร์ที่วางแล้ว
        <span class="section-hint">{ownedSprinklers} ตัว</span>
      </div>
      {#if ownedSprinklers === 0}
        <div class="empty-state">
          <span class="empty-icon">💦</span>
          <span>ยังไม่ได้วางสปริงเกอร์ในสวน</span>
          <span class="empty-sub">ซื้อแล้วกด “วางในสวน” เพื่อเลือกตำแหน่ง</span>
        </div>
      {:else}
        <div class="placed-list">
          {#each state.sprinklers as item, index (item.id)}
            <div class="placed-card">
              <span class="placed-index">{index + 1}</span>
              <div class="placed-main">
                <span class="placed-title">สปริงเกอร์ตัวที่ {index + 1}</span>
                <span class="placed-sub tabular">
                  ตำแหน่ง {item.x.toFixed(1)}, {item.z.toFixed(1)} • รัศมี {sprinkler?.radius ?? 4.2} ม.
                </span>
              </div>
              <button
                type="button"
                class="btn btn-xs btn-danger"
                disabled={game.pending > 0}
                onclick={() => pickup(item.id)}
              >
                เก็บคืน
              </button>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  </div>
{/if}

<style>
  .equipment-panel {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .warn-box {
    display: flex;
    gap: 9px;
    padding: 10px 11px;
    border-radius: 13px;
    background: #fff1f2;
    border: 2px solid #fecdd3;
    color: #881337;
    font-size: 0.78rem;
    line-height: 1.45;
  }

  .warn-icon {
    font-size: 1.3rem;
    line-height: 1;
    flex-shrink: 0;
  }

  .warn-box strong {
    display: block;
    font-size: 0.82rem;
  }

  .warn-box span {
    color: #9f1239;
  }

  .equipment-card {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    padding: 10px;
    border-radius: 14px;
    background: #fff;
    border: 1.5px solid var(--line);
    box-shadow: var(--shadow-xs);
  }

  .equipment-card.owned {
    border-color: var(--green-300);
    background: linear-gradient(160deg, #ffffff, #f7fdf0);
  }

  .sprinkle-card {
    border-color: #bae6fd;
    background: linear-gradient(160deg, #ffffff, #f2fbff);
  }

  .equipment-emoji {
    display: grid;
    place-items: center;
    width: 42px;
    height: 42px;
    flex-shrink: 0;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1.5px solid var(--line);
    font-size: 1.45rem;
  }

  .equipment-main {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .equipment-title {
    display: flex;
    align-items: center;
    gap: 5px;
    flex-wrap: wrap;
    font-size: 0.86rem;
    font-weight: 700;
    color: var(--ink);
  }

  .equipment-desc {
    font-size: 0.74rem;
    line-height: 1.5;
    color: var(--ink-soft);
  }

  .equipment-meta {
    font-size: 0.68rem;
    line-height: 1.45;
    color: var(--muted);
  }

  .equipment-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 3px;
  }

  .equipment-card > .btn {
    flex-shrink: 0;
  }

  .stat-row {
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
    margin-top: 2px;
  }

  .stat-pill {
    padding: 2px 7px;
    border-radius: 999px;
    background: var(--surface-3);
    color: var(--ink-soft);
    font-size: 0.66rem;
    font-weight: 600;
  }

  .stat-pill strong {
    color: var(--green-700);
    font-variant-numeric: tabular-nums;
  }

  .placed-section {
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding-top: 2px;
  }

  .placed-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .placed-card {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 7px 9px;
    border-radius: 11px;
    background: #fff;
    border: 1.5px solid var(--line);
  }

  .placed-index {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    flex-shrink: 0;
    border-radius: 50%;
    background: #e0f2fe;
    color: #075985;
    font-size: 0.66rem;
    font-weight: 700;
  }

  .placed-main {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .placed-title {
    font-size: 0.76rem;
    font-weight: 700;
  }

  .placed-sub {
    font-size: 0.66rem;
    color: var(--muted);
  }

  @media (max-width: 430px) {
    .equipment-card {
      flex-wrap: wrap;
    }

    .equipment-card > .btn {
      margin-left: 52px;
    }
  }
</style>
