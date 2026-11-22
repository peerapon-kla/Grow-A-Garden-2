<script lang="ts">
  import { game } from '../game.svelte'
  import { formatNumber, percent } from '../format'

  const state = $derived(game.state)
</script>

{#if state}
  <div class="panel-toolbar">
    <div class="section-title">🛠️ อัปเกรดถาวร</div>
    <div class="hint-box">💡 อัปเกรดมีผลตลอดไป เพิ่มกำไรและความเร็วในการทำสวน</div>
  </div>

  <div class="upgrade-card plot-card" class:maxed={state.unlockedPlots >= state.maxPlots}>
    <span class="list-emoji">🟫</span>
    <div class="list-main">
      <div class="list-title">
        ขยายแปลงปลูก
        <span class="badge badge-green">{state.unlockedPlots}/{state.maxPlots}</span>
      </div>
      <div class="list-sub">มีแปลงว่างให้ปลูกพร้อมกันมากขึ้น</div>
      <div class="progress thin green plot-progress">
        <i style={`width:${percent(state.unlockedPlots, state.maxPlots)}%`}></i>
      </div>
    </div>
    {#if state.unlockedPlots >= state.maxPlots}
      <span class="badge badge-gold">ครบแล้ว</span>
    {:else}
      <button
        type="button"
        class="btn btn-sm btn-gold"
        disabled={!game.canSpend(state.plotCost) || game.pending > 0}
        onclick={() => void game.act({ type: 'unlock_plot', plot: state.unlockedPlots })}
      >
        {formatNumber(state.plotCost)} 💰
      </button>
    {/if}
  </div>

  <div class="upgrade-list">
    {#each game.upgrades as def (def.id)}
      {@const level = state.upgrades[def.id] ?? 0}
      {@const cost = state.upgradeCosts[def.id] ?? 0}
      {@const maxed = level >= def.maxLevel}
      <div class="upgrade-card" class:maxed>
        <span class="list-emoji">{def.emoji}</span>
        <div class="list-main">
          <div class="list-title">
            {def.name}
            <span class="badge" class:badge-gold={maxed}>ระดับ {level}/{def.maxLevel}</span>
          </div>
          <div class="list-sub">{def.description}</div>
          <div class="pips">
            {#each Array(def.maxLevel) as _, index (index)}
              <span class="pip" class:on={index < level}></span>
            {/each}
          </div>
        </div>
        {#if maxed}
          <span class="badge badge-gold">เต็ม</span>
        {:else}
          <button
            type="button"
            class="btn btn-sm btn-gold"
            disabled={!game.canSpend(cost) || game.pending > 0}
            onclick={() => void game.act({ type: 'buy_upgrade', upgrade: def.id })}
          >
            {formatNumber(cost)} 💰
          </button>
        {/if}
      </div>
    {/each}
  </div>

  <div class="effects-card">
    <div class="effects-title">ผลของอัปเกรดตอนนี้</div>
    <div class="effects-grid">
      <div class="effect">
        <span class="effect-icon">⚡</span>
        <span class="effect-label">ความเร็วเติบโต</span>
        <strong>×{state.growthSpeed.toFixed(2)}</strong>
      </div>
      <div class="effect">
        <span class="effect-icon">💵</span>
        <span class="effect-label">ราคาขาย</span>
        <strong>+{Math.round((state.sellBonus - 1) * 100)}%</strong>
      </div>
      <div class="effect">
        <span class="effect-icon">🤝</span>
        <span class="effect-label">ส่วนลดเมล็ด</span>
        <strong>-{Math.round((1 - state.seedDiscount) * 100)}%</strong>
      </div>
    </div>
  </div>
{/if}

<style>
  .upgrade-list {
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .upgrade-card {
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 9px;
    border-radius: 14px;
    background: #fff;
    border: 1.5px solid var(--line);
    box-shadow: var(--shadow-xs);
  }

  .upgrade-card.maxed {
    background: linear-gradient(170deg, #fffbeb, #fef9c3);
    border-color: #fde68a;
  }

  .plot-card {
    border-color: var(--green-300);
    background: linear-gradient(170deg, #f0fdf4, #ecfccb);
  }

  .pips {
    display: flex;
    gap: 3px;
    flex-wrap: wrap;
    margin-top: 2px;
  }

  .plot-progress {
    margin-top: 4px;
    max-width: 220px;
  }

  .pip {
    width: 14px;
    height: 5px;
    border-radius: 999px;
    background: var(--surface-3);
    border: 1px solid var(--line);
  }

  .pip.on {
    background: linear-gradient(90deg, #4ade80, #16a34a);
    border-color: #15803d;
  }

  .effects-card {
    padding: 10px;
    border-radius: 14px;
    background: var(--surface-2);
    border: 1.5px dashed var(--line);
  }

  .effects-title {
    font-size: 0.74rem;
    font-weight: 700;
    color: var(--ink-soft);
    margin-bottom: 6px;
  }

  .effects-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 6px;
  }

  .effect {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 1px;
    padding: 6px 4px;
    border-radius: 10px;
    background: #fff;
    border: 1px solid var(--line);
    text-align: center;
  }

  .effect-icon {
    font-size: 0.95rem;
  }

  .effect-label {
    font-size: 0.6rem;
    color: var(--muted);
  }

  .effect strong {
    font-size: 0.78rem;
    color: var(--green-700);
    font-variant-numeric: tabular-nums;
  }

  @media (max-width: 380px) {
    .pips .pip {
      width: 9px;
    }
  }
</style>
