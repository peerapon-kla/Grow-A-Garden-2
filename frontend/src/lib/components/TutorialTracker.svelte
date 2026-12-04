<script lang="ts">
  import { game } from '../game.svelte'

  const steps = [
    { title: 'ไปเลือกเมล็ดที่ร้านเมล็ดพันธุ์ในตลาด 🌱', icon: '🛒' },
    { title: 'เดินกลับมาแตะแปลงว่างเพื่อปลูกเมล็ด 🌱', icon: '🌱' },
    { title: 'รดน้ำให้โต แล้วเก็บเกี่ยวผลผลิต 🧺', icon: '🧺' },
    { title: 'ขายผลผลิตที่แผงขายผลผลิต ⚖️', icon: '⚖️' },
  ] as const

  let hidden = $state(false)
  let fading = $state(false)

  const done = $derived.by(() => {
    const state = game.state
    const hasPlanted = (state?.stats.planted ?? 0) > 0
    return [
      hasPlanted || !!game.selectedSeed,
      hasPlanted,
      (state?.stats.harvested ?? 0) > 0,
      (state?.stats.coinsEarned ?? 0) > 0,
    ]
  })

  const completedCount = $derived(done.filter(Boolean).length)
  const currentIndex = $derived(done.findIndex((value) => !value))
  const current = $derived(currentIndex >= 0 ? steps[currentIndex] : null)
  const allDone = $derived(currentIndex < 0)
  const stepNumber = $derived(allDone ? 4 : currentIndex + 1)

  // ครบ 4 ขั้นแล้วโชว์ข้อความสั้น ๆ แล้วจางหายเอง (ไม่บัง prompt ด้านล่าง)
  $effect(() => {
    if (!allDone) {
      fading = false
      hidden = false
      return
    }
    const fadeTimer = window.setTimeout(() => (fading = true), 2400)
    const hideTimer = window.setTimeout(() => (hidden = true), 3200)
    return () => {
      window.clearTimeout(fadeTimer)
      window.clearTimeout(hideTimer)
    }
  })
</script>

{#if !hidden && game.state}
  <aside class="tutorial" class:fading aria-label="คู่มือเริ่มต้น" role="status">
    <div class="tutorial-head">
      <span class="tutorial-kicker">
        {#if allDone}
          🎉 เริ่มต้นครบแล้ว
        {:else}
          📖 คู่มือเริ่มต้น
        {/if}
      </span>
      <button
        type="button"
        class="tutorial-hide"
        aria-label="ซ่อนคู่มือเริ่มต้น"
        title="ซ่อนคู่มือ"
        onclick={() => (hidden = true)}
      >
        ✕
      </button>
    </div>

    <div class="tutorial-step">
      <span class="tutorial-emoji" aria-hidden="true">{allDone ? '🌱' : current?.icon}</span>
      <span class="tutorial-text">
        {#if allDone}
          สวนพร้อมแล้ว! ทำภารกิจและออเดอร์ต่อได้เลย
        {:else}
          {current?.title}
        {/if}
      </span>
    </div>

    <div class="tutorial-foot">
      <div class="progress thin">
        <i style={`width:${(completedCount / steps.length) * 100}%`}></i>
      </div>
      <span class="tutorial-count">ขั้น {stepNumber}/4</span>
    </div>
  </aside>
{/if}

<style>
  .tutorial {
    position: absolute;
    top: calc(var(--header-h) + 8px);
    left: max(12px, env(safe-area-inset-left));
    z-index: 28;
    width: min(266px, calc(100vw - 24px));
    display: flex;
    flex-direction: column;
    gap: 5px;
    padding: 8px 10px 9px;
    border-radius: 14px;
    background: rgba(255, 253, 244, 0.95);
    border: 2px solid rgba(255, 255, 255, 0.9);
    box-shadow: var(--shadow-md);
    animation: tutorial-in 0.24s ease;
  }

  .tutorial.fading {
    opacity: 0;
    transform: translateY(-8px);
    transition:
      opacity 0.7s ease,
      transform 0.7s ease;
    pointer-events: none;
  }

  .tutorial-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  .tutorial-kicker {
    font-size: 0.66rem;
    font-weight: 700;
    letter-spacing: 0.02em;
    color: var(--green-700);
  }

  .tutorial-hide {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--surface-2);
    border: 1px solid var(--line);
    color: var(--muted);
    font-size: 0.62rem;
  }

  .tutorial-hide:hover {
    background: var(--danger-soft);
    color: var(--danger);
  }

  .tutorial-step {
    display: flex;
    align-items: flex-start;
    gap: 6px;
    min-width: 0;
  }

  .tutorial-emoji {
    font-size: 1.05rem;
    line-height: 1.2;
    flex-shrink: 0;
  }

  .tutorial-text {
    font-size: 0.75rem;
    font-weight: 700;
    line-height: 1.4;
    color: var(--ink);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .tutorial-foot {
    display: flex;
    align-items: center;
    gap: 7px;
  }

  .tutorial-foot .progress {
    flex: 1;
    min-width: 0;
  }

  .tutorial-count {
    font-size: 0.62rem;
    font-weight: 700;
    color: var(--green-700);
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }

  @keyframes tutorial-in {
    from {
      opacity: 0;
      transform: translateY(-6px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  @media (max-width: 640px) {
    .tutorial {
      top: calc(var(--header-h) + 4px);
      left: max(8px, env(safe-area-inset-left));
      width: min(206px, calc(100vw - 92px));
      padding: 6px 8px 7px;
      gap: 4px;
      border-radius: 12px;
    }

    .tutorial-kicker {
      font-size: 0.6rem;
    }

    .tutorial-text {
      font-size: 0.68rem;
      -webkit-line-clamp: 2;
      line-clamp: 2;
    }

    .tutorial-emoji {
      font-size: 0.94rem;
    }

    .tutorial-count {
      font-size: 0.58rem;
    }
  }
</style>
