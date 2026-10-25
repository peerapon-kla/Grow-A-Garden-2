<script lang="ts">
  import { game } from '../game.svelte'
  import { formatNumber, percent } from '../format'

  const state = $derived(game.state)
  const xpPercent = $derived(state ? percent(state.xp, state.xpToNext) : 0)
  const maxed = $derived(state ? state.level >= state.levelCap : false)
</script>

{#if state}
  <header class="topbar">
    <div class="brand">
      <div class="brand-logo">🌻</div>
      <div class="brand-text">
        <h1 class="brand-title">Grow A Garden 2</h1>
        <p class="brand-sub">
          ฟาร์มผัก ดอกไม้ ไม้เลื้อย • ตลาดราคาเปลี่ยนทุกวินาที
          <span class="status-dot" class:offline={!game.online}></span>
        </p>
      </div>
    </div>

    <div class="topbar-stats">
      <div class="hud-pill" title="เลเวลและค่าประสบการณ์">
        <span class="level-badge">{state.level}</span>
        <div class="hud-level">
          <div class="hud-label">ค่าประสบการณ์</div>
          <div class="hud-value hud-xp">
            {#if maxed}
              สูงสุด
            {:else}
              {state.xp}/{state.xpToNext}
            {/if}
          </div>
          <div class="xp-track"><i style={`width:${maxed ? 100 : xpPercent}%`}></i></div>
        </div>
      </div>

      <div class="hud-pill hud-coins" title="เหรียญของคุณ">
        <span class="coin-icon">💰</span>
        <div>
          <div class="hud-label">เหรียญ</div>
          {#key state.coins}
            <div class="hud-value coin-value">{formatNumber(state.coins)}</div>
          {/key}
        </div>
      </div>

      <button class="icon-button" title="วิธีเล่น" aria-label="วิธีเล่น" onclick={() => (game.showHelp = true)}>
        ❓
      </button>
    </div>
  </header>
{/if}

<style>
  .brand-text {
    min-width: 0;
  }

  .coin-icon {
    font-size: 1.15rem;
  }

  .coin-value {
    animation: coin-pop 0.35s ease;
  }

  .status-dot {
    display: inline-block;
    width: 7px;
    height: 7px;
    margin-left: 5px;
    border-radius: 50%;
    background: #4ade80;
    box-shadow: 0 0 6px rgba(74, 222, 128, 0.9);
    vertical-align: middle;
  }

  .status-dot.offline {
    background: #f87171;
    box-shadow: 0 0 6px rgba(248, 113, 113, 0.9);
    animation: blink 1s ease-in-out infinite;
  }

  @keyframes coin-pop {
    0% {
      transform: scale(1);
    }
    40% {
      transform: scale(1.16);
      color: #fff7c2;
    }
    100% {
      transform: scale(1);
    }
  }

  @keyframes blink {
    50% {
      opacity: 0.35;
    }
  }

  @media (max-width: 520px) {
    .hud-xp {
      font-size: 0.72rem;
    }
  }
</style>
