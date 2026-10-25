<script lang="ts">
  import { onMount } from 'svelte'
  import { game } from './lib/game.svelte'
  import ToastStack from './lib/components/ToastStack.svelte'
  import HelpModal from './lib/components/HelpModal.svelte'
  import TopBar from './lib/components/TopBar.svelte'
  import TutorialTracker from './lib/components/TutorialTracker.svelte'
  import Hotbar from './lib/components/Hotbar.svelte'
  import StationPanel from './lib/components/StationPanel.svelte'
  import Scene3D from './lib/components/Scene3D.svelte'

  let stop: (() => void) | null = null

  onMount(() => {
    void game.boot().then(() => {
      if (!game.state) return
      stop = game.start()
    })
    return () => stop?.()
  })

  const view = $derived(game.state)
  // ปิด input 3D ขณะเปิด modal/แผง — โหมดวางสปริงเกอร์ยังเดิน/หมุนกล้องได้
  const sceneActive = $derived(!game.showHelp && !game.station)

  function handleKeydown(event: KeyboardEvent) {
    if (event.key !== 'Escape') return
    // HelpModal จัดการ Esc ของตัวเอง
    if (game.showHelp) return
    if (game.station) {
      game.closeStation()
      return
    }
    if (game.placingSprinkler) game.cancelSprinklerPlacement()
  }

  async function retry() {
    await game.boot()
    if (game.state) stop = game.start()
  }
</script>

{#if game.loading && !view}
  <div class="splash">
    <div class="splash-card">
      <div class="splash-logo">🌻</div>
      <h1>Grow A Garden 2</h1>
      <p>กำลังเตรียมแปลงผักและตลาดสด...</p>
      <div class="splash-loader"><span class="spinner"></span></div>
    </div>
  </div>
{:else if game.error && !view}
  <div class="splash">
    <div class="splash-card">
      <div class="splash-logo">🥀</div>
      <h1>เชื่อมต่อเซิร์ฟเวอร์ไม่ได้</h1>
      <p>{game.error}</p>
      <p class="splash-hint">ตรวจสอบว่า backend ทำงานอยู่ที่พอร์ต 8080 (npm run dev:backend)</p>
      <button class="btn btn-primary" onclick={retry}>ลองอีกครั้ง</button>
    </div>
  </div>
{:else if view}
  <div class="scene-shell">
    <div class="scene-layer">
      <Scene3D active={sceneActive} />
    </div>

    <div class="top-layer">
      <TopBar />
    </div>

    <TutorialTracker />
    <Hotbar />

    {#if game.station}
      <StationPanel />
    {/if}

    <ToastStack />
    {#if game.showHelp}
      <HelpModal />
    {/if}
  </div>
{/if}

<svelte:window onkeydown={handleKeydown} />

<style>
  .splash {
    height: 100dvh;
    display: grid;
    place-items: center;
    padding: 20px;
  }

  .splash-card {
    width: min(420px, 100%);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    padding: 30px 24px;
    border-radius: var(--radius-xl);
    background: var(--surface);
    border: 3px solid #fff;
    box-shadow: var(--shadow-lg);
    text-align: center;
  }

  .splash-logo {
    display: grid;
    place-items: center;
    width: 76px;
    height: 76px;
    font-size: 2.4rem;
    border-radius: 24px;
    background: linear-gradient(160deg, #fde047, #f59e0b);
    border: 3px solid rgba(255, 255, 255, 0.7);
    box-shadow: 0 8px 20px rgba(120, 53, 15, 0.35);
    animation: float 2.6s ease-in-out infinite;
  }

  .splash-card h1 {
    font-size: 1.35rem;
    color: var(--green-800);
  }

  .splash-card p {
    font-size: 0.86rem;
    color: var(--muted);
    line-height: 1.6;
  }

  .splash-hint {
    font-size: 0.76rem !important;
    background: var(--surface-2);
    padding: 6px 10px;
    border-radius: 8px;
  }

  .splash-loader {
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    border-radius: 50%;
    background: var(--green-700);
  }

  @keyframes float {
    0%,
    100% {
      transform: translateY(0) rotate(-2deg);
    }
    50% {
      transform: translateY(-7px) rotate(2deg);
    }
  }
</style>
