<script lang="ts">
  import { game } from '../game.svelte'
  import { formatNumber, percent } from '../format'
  import type { QuestKind } from '../types'

  const state = $derived(game.state)

  const icons: Record<QuestKind, string> = {
    harvest: '🌾',
    earn: '💰',
    orders: '📦',
    plant: '🌱',
  }

  const stats = $derived(
    state
      ? [
          { icon: '🌾', label: 'เก็บเกี่ยว', value: state.stats.harvested },
          { icon: '🌱', label: 'ปลูกแล้ว', value: state.stats.planted },
          { icon: '📦', label: 'ส่งออเดอร์', value: state.stats.ordersDone },
          { icon: '💰', label: 'เหรียญที่หาได้', value: state.stats.coinsEarned },
          { icon: '✨', label: 'กลายพันธุ์', value: state.stats.mutations },
          { icon: '🏅', label: 'ขายได้สูงสุด', value: state.stats.bestSale },
        ]
      : [],
  )
</script>

{#if state}
  <div class="panel-toolbar">
    <div class="section-title">
      🏆 ภารกิจ
      <span class="section-hint">
        {state.quests.filter((q) => q.ready).length} รางวัลรอรับ
      </span>
    </div>
    <div class="hint-box">💡 ทำภารกิจให้ครบแล้วกดรับรางวัล เพื่อรับเหรียญและค่าประสบการณ์</div>
  </div>

  <div class="quest-list">
    {#each state.quests as quest (quest.id)}
      <div class="quest-card" class:ready={quest.ready}>
        <div class="quest-icon">{icons[quest.kind] ?? '🎯'}</div>
        <div class="quest-main">
          <div class="quest-title">{quest.title}</div>
          <div class="quest-progress">
            <div class="progress thin" class:gold={quest.ready}>
              <i style={`width:${percent(quest.progress, quest.target)}%`}></i>
            </div>
            <span class="quest-count">{quest.progress}/{quest.target}</span>
          </div>
          <div class="quest-reward">
            <span>+{formatNumber(quest.rewardCoins)} 💰</span>
            <span>+{quest.rewardXp} ค่าประสบการณ์</span>
          </div>
        </div>
        <button
          type="button"
          class="btn btn-sm"
          class:btn-gold={quest.ready}
          disabled={!quest.ready || game.pending > 0}
          onclick={() => void game.act({ type: 'claim_quest', questId: quest.id })}
        >
          {quest.ready ? 'รับรางวัล' : 'กำลังทำ'}
        </button>
      </div>
    {/each}
  </div>

  <div class="stats-card">
    <div class="effects-title">📊 สถิติสวนของคุณ</div>
    <div class="stats-grid">
      {#each stats as stat (stat.label)}
        <div class="stat">
          <span class="stat-icon">{stat.icon}</span>
          <span class="stat-value">{formatNumber(stat.value)}</span>
          <span class="stat-label">{stat.label}</span>
        </div>
      {/each}
    </div>
  </div>
{/if}

<style>
  .quest-list {
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .quest-card {
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 9px;
    border-radius: 14px;
    background: #fff;
    border: 1.5px solid var(--line);
    box-shadow: var(--shadow-xs);
    transition:
      border-color 0.15s,
      background 0.15s;
  }

  .quest-card.ready {
    border-color: var(--gold-400);
    background: linear-gradient(160deg, #fffbeb, #fef3c7);
    box-shadow: 0 4px 14px rgba(245, 158, 11, 0.18);
  }

  .quest-icon {
    display: grid;
    place-items: center;
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    font-size: 1.25rem;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1.5px solid var(--line);
  }

  .quest-main {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .quest-title {
    font-size: 0.78rem;
    font-weight: 700;
    color: var(--ink);
    line-height: 1.35;
  }

  .quest-progress {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .quest-progress .progress {
    flex: 1;
  }

  .quest-count {
    font-size: 0.64rem;
    font-weight: 700;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .quest-reward {
    display: flex;
    gap: 8px;
    font-size: 0.64rem;
    font-weight: 700;
    color: #b45309;
  }

  .quest-reward span:last-child {
    color: #0369a1;
  }

  .stats-card {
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

  .stats-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 6px;
  }

  .stat {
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

  .stat-icon {
    font-size: 0.85rem;
  }

  .stat-value {
    font-size: 0.82rem;
    font-weight: 700;
    color: var(--green-800);
    font-variant-numeric: tabular-nums;
  }

  .stat-label {
    font-size: 0.58rem;
    color: var(--muted);
    line-height: 1.2;
  }
</style>
