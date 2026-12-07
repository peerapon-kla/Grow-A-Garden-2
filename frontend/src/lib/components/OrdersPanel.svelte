<script lang="ts">
  import { game } from '../game.svelte'
  import { formatDuration, formatNumber, percent } from '../format'
  import PlantIcon from './PlantIcon.svelte'

  const state = $derived(game.state)
  const ttl = $derived(game.config?.orderTTL ?? 180)
</script>

{#if state}
  <div class="panel-toolbar">
    <div class="section-title">
      📋 ออเดอร์ลูกค้า
      <span class="section-hint">{state.orders.length} ราย รออยู่</span>
    </div>
    <div class="hint-box">
      💡 ส่งของจากโกดังให้ลูกค้าเพื่อรับเหรียญโบนัสและค่าประสบการณ์ — ออเดอร์หมดอายุใน {Math.round(ttl / 60)}{ttl >= 60 ? ' นาที' : ' วินาที'} หรือกดปฏิเสธเพื่อรับรายใหม่
    </div>
  </div>

  {#if state.orders.length === 0}
    <div class="empty-state">
      <span class="empty-icon">🪑</span>
      <span>ยังไม่มีลูกค้าในตอนนี้</span>
      <span class="empty-sub">ลูกค้ารายใหม่จะมาอีกในไม่ช้า</span>
    </div>
  {:else}
    <div class="order-list">
      {#each state.orders as order (order.id)}
        {@const plant = game.plantOf(order.plantId)}
        {@const have = game.unitsOf(order.plantId)}
        {@const enough = have >= order.units}
        {@const remaining = game.remainingSeconds(order.expiresAt)}
        {@const urgent = remaining < 30}
        <div class="order-card" class:enough class:urgent>
          <div class="order-head">
            <span class="customer">{order.customerEmoji}</span>
            <div class="order-who">
              <span class="customer-name">{order.customerName}</span>
              <span class="want">
                ต้องการ {#if plant}<PlantIcon plantId={plant.id} size={18} /> <strong>{plant.name}</strong>{/if}
                × {order.units} หน่วย
              </span>
            </div>
            <div class="reward">
              <span class="reward-coins">+{formatNumber(order.rewardCoins)} 💰</span>
              <span class="reward-xp">+{order.rewardXp} ค่าประสบการณ์</span>
            </div>
          </div>

          <div class="stock-row">
            <div class="progress thin" class:green={enough}>
              <i style={`width:${percent(have, order.units)}%`}></i>
            </div>
            <span class="stock-label" class:ok={enough}>{Math.min(have, order.units)}/{order.units}</span>
          </div>

          <div class="order-foot">
            <span class="timeleft" class:urgent>⏳ {formatDuration(remaining)}</span>
            <div class="order-actions">
              <button
                type="button"
                class="btn btn-xs btn-ghost"
                disabled={game.pending > 0}
                onclick={() => void game.act({ type: 'decline_order', orderId: order.id })}
              >
                ปฏิเสธ
              </button>
              <button
                type="button"
                class="btn btn-xs btn-primary"
                disabled={!enough || game.pending > 0}
                onclick={() => void game.act({ type: 'fulfill_order', orderId: order.id })}
              >
                ส่งออเดอร์
              </button>
            </div>
          </div>

          <div class="timer-bar">
            <i class:urgent style={`width:${percent(remaining, ttl)}%`}></i>
          </div>
        </div>
      {/each}
    </div>
  {/if}
{/if}

<style>
  .order-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .order-card {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding: 10px;
    padding-bottom: 14px;
    border-radius: 14px;
    background: #fff;
    border: 1.5px solid var(--line);
    box-shadow: var(--shadow-xs);
    overflow: hidden;
    transition:
      border-color 0.15s,
      background 0.15s;
  }

  .order-card.enough {
    border-color: var(--green-300);
    background: linear-gradient(170deg, #fff, #f7fee7);
  }

  .order-card.urgent {
    border-color: #fecaca;
  }

  .order-head {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .customer {
    display: grid;
    place-items: center;
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    font-size: 1.4rem;
    border-radius: 50%;
    background: var(--surface-2);
    border: 1.5px solid var(--line);
  }

  .order-who {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .customer-name {
    font-size: 0.8rem;
    font-weight: 700;
    color: var(--ink);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .want {
    font-size: 0.7rem;
    color: var(--ink-soft);
  }

  .reward {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 1px;
    flex-shrink: 0;
  }

  .reward-coins {
    font-size: 0.8rem;
    font-weight: 700;
    color: #b45309;
    font-variant-numeric: tabular-nums;
  }

  .reward-xp {
    font-size: 0.62rem;
    font-weight: 600;
    color: #0369a1;
  }

  .stock-row {
    display: flex;
    align-items: center;
    gap: 7px;
  }

  .stock-row .progress {
    flex: 1;
  }

  .stock-label {
    font-size: 0.68rem;
    font-weight: 700;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .stock-label.ok {
    color: var(--green-700);
  }

  .order-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  .timeleft {
    font-size: 0.68rem;
    font-weight: 600;
    color: var(--ink-soft);
    font-variant-numeric: tabular-nums;
  }

  .timeleft.urgent {
    color: #b91c1c;
  }

  .order-actions {
    display: flex;
    gap: 4px;
  }

  .timer-bar {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    height: 3px;
    background: rgba(20, 37, 26, 0.08);
  }

  .timer-bar > i {
    display: block;
    height: 100%;
    background: linear-gradient(90deg, #4ade80, #22c55e);
    transition: width 0.5s linear;
  }

  .timer-bar > i.urgent {
    background: linear-gradient(90deg, #fb7185, #e11d48);
  }

  .empty-sub {
    font-size: 0.72rem;
    opacity: 0.8;
  }
</style>
