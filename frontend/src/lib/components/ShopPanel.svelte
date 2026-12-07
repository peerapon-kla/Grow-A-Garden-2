<script lang="ts">
  import { game } from '../game.svelte'
  import { formatNumber, marketTrend, rarityLabel } from '../format'
  import type { Plant } from '../types'
  import PlantIcon from './PlantIcon.svelte'

  interface Props {
    /** เรียกเมื่อผู้เล่นเลือกเมล็ดสำเร็จ (ใช้โดยแผงร้านในตลาด) */
    onPick?: (plant: Plant) => void
  }

  let { onPick }: Props = $props()

  const state = $derived(game.state)

  const visible = $derived.by(() => {
    if (!state) return []
    const query = game.shopQuery.trim().toLowerCase()
    return game.plants.filter((plant) => {
      if (plant.retired) return false
      if (game.shopGroup !== 'ทั้งหมด' && plant.group !== game.shopGroup) return false
      if (game.onlyUnlocked && plant.unlockLevel > state.level) return false
      if (!query) return true
      return plant.name.toLowerCase().includes(query) || plant.id.includes(query)
    })
  })

  function pick(plant: Plant) {
    if (!state) return
    if (plant.unlockLevel > state.level) {
      game.toast('info', `ต้องถึงเลเวล ${plant.unlockLevel} จึงจะปลดล็อก ${plant.name}`, '🔒')
      return
    }
    game.setTool(plant.id)
    onPick?.(plant)
  }
</script>

<div class="panel-toolbar">
  <div class="search-wrap">
    <span class="search-icon" aria-hidden="true">🔍</span>
    <input
      class="search-input"
      type="search"
      placeholder="ค้นหาเมล็ดพันธุ์..."
      aria-label="ค้นหาเมล็ดพันธุ์"
      bind:value={game.shopQuery}
    />
    {#if game.shopQuery}
      <button
        type="button"
        class="search-clear"
        aria-label="ล้างคำค้นหา"
        onclick={() => (game.shopQuery = '')}
      >
        ✕
      </button>
    {/if}
  </div>

  <div class="chip-row" role="group" aria-label="หมวดพืช">
    <button
      type="button"
      class="chip"
      class:active={game.shopGroup === 'ทั้งหมด'}
      onclick={() => (game.shopGroup = 'ทั้งหมด')}
    >
      ทั้งหมด
    </button>
    {#each game.groups as group (group)}
      <button
        type="button"
        class="chip"
        class:active={game.shopGroup === group}
        onclick={() => (game.shopGroup = group)}
      >
        {group}
      </button>
    {/each}
  </div>

  <div class="shop-sub">
    <span class="section-hint">{visible.length} ชนิด • ราคาเปลี่ยนตามตลาด</span>
    <label class="check-row">
      <input type="checkbox" bind:checked={game.onlyUnlocked} />
      <span>เฉพาะที่ปลดล็อก</span>
    </label>
  </div>
</div>

{#if state}
  <div class="plant-grid">
    {#each visible as plant (plant.id)}
      {@const locked = plant.unlockLevel > state.level}
      {@const price = game.buyPrice(plant)}
      {@const poor = !locked && !game.canAfford(price)}
      {@const trend = marketTrend(game.marketOf(plant.id))}
      {@const harvest = plant.regrows ? 'เก็บได้หลายรอบ' : 'เก็บได้ครั้งเดียว'}
      <button
        type="button"
        class="plant-card"
        class:locked
        class:poor
        class:selected={game.tool === plant.id}
        class:flower={plant.type === 'flower'}
        class:vine={plant.type === 'vine'}
        onclick={() => pick(plant)}
        aria-label={`${plant.name} ราคา ${price} เหรียญ · ${harvest}${locked ? ' · ยังไม่ปลดล็อก' : ''}`}
      >
        <div class="card-head">
          <span class="plant-icon"><PlantIcon plantId={plant.id} size={40} /></span>
          <span class="card-status">
            {#if locked}
              <span class="lock-pill">🔒 เลเวล {plant.unlockLevel}</span>
            {/if}
            <span class="trend {trend.direction}" title={`ราคาตลาด ${trend.label}`}>
              {trend.direction === 'up' ? '▲' : trend.direction === 'down' ? '▼' : '▬'}
              <span class="trend-label">{trend.label}</span>
            </span>
          </span>
        </div>

        <div class="name-row">
          <span class="plant-name">{plant.name}</span>
          {#if plant.rarity !== 'common'}
            <span class="rarity-dot {plant.rarity}" title={`ความหายาก: ${rarityLabel(plant.rarity)}`}></span>
          {/if}
        </div>

        <div class="plant-meta">
          <span>⏱ {plant.time} วิ</span>
          <span>🧺 {plant.yield} หน่วย</span>
        </div>
        <div class="plant-meta">{harvest}</div>

        <div class="price-row">
          <span class="buy">-{formatNumber(price)}</span>
          <span class="sell">+{formatNumber(game.harvestValue(plant))}</span>
        </div>

      </button>
    {:else}
      <div class="empty-state">
        <span class="empty-icon">🔍</span>
        <span>ไม่พบเมล็ดพันธุ์ที่ตรงกับคำค้นหา</span>
      </div>
    {/each}
  </div>
{/if}

{#if game.selectedSeed}
  <div class="selected-bar">
    <span>🌱 เลือก <strong>{game.selectedSeed.name}</strong> แล้ว — คลิกแปลงว่างเพื่อปลูก</span>
    <button type="button" class="btn btn-xs btn-ghost" onclick={() => game.setTool('water')}>
      ยกเลิก
    </button>
  </div>
{/if}

<style>
  .search-wrap {
    display: flex;
    align-items: center;
    gap: 7px;
    padding: 7px 10px;
    border-radius: 12px;
    background: #fff;
    border: 1.5px solid var(--line);
    box-shadow: var(--shadow-xs);
  }

  .search-wrap:focus-within {
    border-color: var(--green-400);
    box-shadow: var(--ring);
  }

  .search-icon {
    font-size: 0.85rem;
    opacity: 0.7;
  }

  .search-input {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: none;
    background: transparent;
    font-size: 0.82rem;
    color: var(--ink);
  }

  .search-input::placeholder {
    color: var(--muted);
  }

  .search-clear {
    display: grid;
    place-items: center;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: var(--surface-3);
    color: var(--muted);
    font-size: 0.62rem;
  }

  .search-clear:hover {
    background: var(--danger-soft);
    color: var(--danger);
  }

  .shop-sub {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
  }

  .check-row {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 0.72rem;
    color: var(--ink-soft);
    cursor: pointer;
    user-select: none;
  }

  .check-row input {
    accent-color: var(--green-600);
    width: 14px;
    height: 14px;
  }

  .plant-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
    padding-bottom: 4px;
  }

  .plant-card {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 5px;
    padding: 9px;
    border-radius: 14px;
    background: linear-gradient(170deg, #ffffff, #fbfdf3);
    border: 2px solid var(--line);
    box-shadow: var(--shadow-xs);
    text-align: left;
    transition:
      transform 0.13s ease,
      box-shadow 0.13s ease,
      border-color 0.13s ease;
    overflow: hidden;
  }

  .plant-card::before {
    content: '';
    position: absolute;
    inset: 0 auto 0 0;
    width: 4px;
    background: var(--green-400);
    opacity: 0.85;
  }

  .plant-card.flower::before {
    background: #f472b6;
  }

  .plant-card.vine::before {
    background: #a78bfa;
  }

  .plant-card:hover {
    transform: translateY(-2px);
    box-shadow: var(--shadow-sm);
    border-color: var(--green-300);
  }

  .plant-card:active {
    transform: scale(0.98);
  }

  .plant-card.selected {
    border-color: var(--gold-400);
    box-shadow:
      0 0 0 2px rgba(250, 204, 21, 0.35),
      var(--shadow-sm);
    background: linear-gradient(170deg, #fffdf0, #fef9c3);
  }

  .plant-card.locked {
    background: #f4f5f0;
    border-style: dashed;
  }

  .plant-card.poor .price-row .buy {
    color: #ef4444;
    opacity: 0.75;
  }

  .card-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 4px;
  }

  .plant-icon {
    flex-shrink: 0;
    font-size: 1.6rem;
    line-height: 1;
    filter: drop-shadow(1px 2px 2px rgba(0, 0, 0, 0.16));
  }

  .card-status {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 3px;
  }

  .trend {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    font-size: 0.62rem;
    font-weight: 700;
    padding: 1px 5px;
    border-radius: 999px;
    background: var(--surface-3);
    color: var(--muted);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .trend.up {
    background: #dcfce7;
    color: #15803d;
  }

  .trend.down {
    background: #fee2e2;
    color: #b91c1c;
  }

  .trend-label {
    font-size: 0.58rem;
  }

  .name-row {
    display: flex;
    align-items: center;
    gap: 4px;
    min-width: 0;
  }

  .plant-name {
    font-size: 0.82rem;
    font-weight: 700;
    color: var(--ink);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .rarity-dot {
    width: 7px;
    height: 7px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--green-500);
  }

  .rarity-dot.uncommon {
    background: #38bdf8;
  }

  .rarity-dot.rare {
    background: #a855f7;
  }

  .rarity-dot.epic {
    background: #f59e0b;
    box-shadow: 0 0 5px rgba(245, 158, 11, 0.8);
  }

  .plant-meta {
    display: flex;
    align-items: center;
    gap: 7px;
    font-size: 0.66rem;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .price-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 4px;
    padding-top: 4px;
    border-top: 1px dashed var(--line);
    font-size: 0.72rem;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }

  .price-row .buy {
    color: #dc2626;
  }

  .price-row .sell {
    color: #15803d;
  }

  .lock-pill {
    padding: 1px 5px;
    border-radius: 999px;
    background: #fff;
    border: 1px solid var(--line);
    font-size: 0.62rem;
    font-weight: 700;
    color: #475569;
    white-space: nowrap;
  }

  .selected-bar {
    position: sticky;
    bottom: -12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 7px 10px;
    border-radius: 12px;
    background: linear-gradient(160deg, #ecfccb, #d9f99d);
    border: 1.5px solid #bef264;
    box-shadow: var(--shadow-sm);
    font-size: 0.73rem;
    color: #3f6212;
  }

  @media (max-width: 380px) {
    .plant-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
