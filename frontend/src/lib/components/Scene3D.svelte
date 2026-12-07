<script lang="ts">
  import { onMount } from 'svelte'
  import * as THREE from 'three'
  import { createWorld, type World } from '../scene/world'
  import { createPlayer, type PlayerAvatar } from '../scene/player'
  import { createControls, type Controls } from '../scene/controls'
  import { createFarm, type Farm } from '../scene/crops'
  import {
    createInteraction,
    type Interaction,
    type ScenePrompt,
  } from '../scene/interaction'
  import {
    createStations,
    STATION_REACH,
    type StationLabel,
    type Stations,
  } from '../scene/stations'
  import {
    createSprinklerPlacement,
    type PlacementHint,
    type SprinklerPlacement,
  } from '../scene/sprinklerPlacement'
  import { SPAWN_POINT } from '../scene/layout'
  import type { StationId } from '../stationMeta'
  import { game } from '../game.svelte'
  import PlantIcon from './PlantIcon.svelte'

  interface Props {
    /** false = หยุดรับ input (เช่นตอนเปิด modal/แผงควบคุม) */
    active?: boolean
  }

  interface ScreenStationLabel extends StationLabel {
    screenX: number
    screenY: number
    near: boolean
  }

  let { active = true }: Props = $props()

  let host: HTMLDivElement | undefined
  let canvas: HTMLCanvasElement | undefined
  let joystickElement: HTMLDivElement | undefined
  let joystickKnob: HTMLDivElement | undefined
  let failed = $state(false)
  let errorMessage = $state('')
  let controlsReady = $state(false)
  let controlsRef: Controls | undefined
  let interactionRef: Interaction | undefined
  let farmRef = $state.raw<Farm | null>(null)
  let playerRef = $state.raw<PlayerAvatar | null>(null)
  let prompt = $state<ScenePrompt | null>(null)
  let stationLabels = $state<ScreenStationLabel[]>([])
  let placementHint = $state<PlacementHint | null>(null)

  $effect(() => {
    if (!controlsReady) return
    const placing = game.placingSprinkler
    controlsRef?.setEnabled(active)
    // โหมดวางสปริงเกอร์ยังเดิน/หมุนกล้องได้ แต่ห้าม interaction แปลง/ร้าน
    interactionRef?.setEnabled(active && !placing)
  })

  // อัปเดตแปลงผักจาก state ที่ backend ส่งมา (diff ภายใน farm)
  $effect(() => {
    const state = game.state
    const layout = game.farmLayout
    const farm = farmRef
    if (!farm || !state) return
    farm.update(state, game.plantMap, layout)
  })

  // ให้ตัวละครถือบัวรดน้ำเมื่อซื้อแล้ว
  $effect(() => {
    const holding = game.hasEquipment('watering_can')
    playerRef?.setHoldingCan(holding)
  })

  onMount(() => {
    if (!host || !canvas) return
    const hostElement = host
    const canvasElement = canvas

    let renderer: THREE.WebGLRenderer
    try {
      renderer = new THREE.WebGLRenderer({
        canvas: canvasElement,
        antialias: true,
        powerPreference: 'high-performance',
        alpha: false,
      })
    } catch (error) {
      failed = true
      errorMessage = error instanceof Error ? error.message : 'เบราว์เซอร์ไม่รองรับ WebGL'
      console.error('สร้าง WebGL renderer ไม่สำเร็จ:', error)
      return
    }

    let disposed = false
    let raf = 0
    let lastTime = performance.now()
    let displayWidth = 0
    let displayHeight = 0
    let resizeTimer = 0
    let lastLabelAt = 0

    const scene = new THREE.Scene()
    const camera = new THREE.PerspectiveCamera(55, 1, 0.1, 320)

    // เงาเฉพาะอุปกรณ์ที่ชี้ด้วยเมาส์ (ประหยัด GPU บนมือถือ)
    const finePointer = window.matchMedia('(pointer: fine)').matches
    renderer.shadowMap.enabled = finePointer
    renderer.shadowMap.type = THREE.PCFShadowMap
    // มือถือ/จอสัมผัสจำกัด pixel ratio ต่ำกว่าเล็กน้อยเพื่อให้เฟรมเรตนิ่ง
    const maxPixelRatio = finePointer ? 1.75 : 1.5
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, maxPixelRatio))

    const world: World = createWorld(scene, game.farmLayout)
    const stations: Stations = createStations(scene)

    const avatar: PlayerAvatar = createPlayer()
    avatar.group.position.set(SPAWN_POINT.x, 0, SPAWN_POINT.z)
    avatar.group.rotation.y = SPAWN_POINT.heading
    scene.add(avatar.group)

    const controls: Controls = createControls({
      camera,
      domElement: canvasElement,
      avatar,
      colliders: world.colliders,
      joystickElement: joystickElement ?? null,
      joystickKnob: joystickKnob ?? null,
    })
    controls.setEnabled(active)
    controlsRef = controls

    const farm: Farm = createFarm()
    scene.add(farm.group)
    farmRef = farm
    playerRef = avatar
    avatar.setHoldingCan(game.hasEquipment('watering_can'))

    const interaction: Interaction = createInteraction({
      camera,
      domElement: canvasElement,
      farm,
      stations,
      getState: () => game.state,
      getPlants: () => game.plantMap,
      getTool: () => game.tool,
      getPlayerPosition: () => avatar.group.position,
      isPending: () => game.pending > 0,
      isPlacingSprinkler: () => game.placingSprinkler,
      hasEquipment: (id) => game.hasEquipment(id),
      act: (action) => {
        void game.act(action)
      },
      toast: (kind, text, icon) => game.toast(kind, text, icon),
      onPrompt: (next) => {
        prompt = next
      },
      openStation: (id) => game.openStation(id),
      pickupSprinkler: (id) => {
        void game.act({ type: 'pickup_sprinkler', sprinklerId: id })
      },
    })
    interaction.setEnabled(active)
    interactionRef = interaction

    const sprinklerPlacement: SprinklerPlacement = createSprinklerPlacement({
      scene,
      camera,
      domElement: canvasElement,
      getLayout: () => game.farmLayout,
      getState: () => game.state,
      isPlacing: () => game.placingSprinkler,
      isPending: () => game.pending > 0,
      act: (action) => {
        void game.act(action)
      },
      toast: (kind, text, icon) => game.toast(kind, text, icon),
      onCancel: () => game.cancelSprinklerPlacement(),
      onHint: (hint) => {
        placementHint = hint
      },
    })
    controlsReady = true

    // ตะขอ debug สำหรับ dev/QA เท่านั้น (ไม่ถูก build เข้า production)
    const debugWindow = window as Window & { __gagScene3D?: unknown }
    if (import.meta.env.DEV) {
      debugWindow.__gagScene3D = {
        scene,
        camera,
        renderer,
        world,
        avatar,
        controls,
        farm,
        interaction,
        stations,
        sprinklerPlacement,
        debugPlots: () => farm.snapshot(),
        debugPlayer: () => ({
          x: avatar.group.position.x,
          z: avatar.group.position.z,
          heading: avatar.group.rotation.y,
          tool: game.tool,
          pending: game.pending,
          placingSprinkler: game.placingSprinkler,
        }),
        debugPrompt: () => (prompt ? JSON.parse(JSON.stringify(prompt)) : null),
        debugUi: () => ({
          station: game.station,
          placingSprinkler: game.placingSprinkler,
          showHelp: game.showHelp,
          tool: game.tool,
        }),
        debugPlacementHint: () =>
          placementHint ? JSON.parse(JSON.stringify(placementHint)) : null,
        debugNearestStation: () => {
          const info = stations.nearest(avatar.group.position, STATION_REACH)
          if (!info) return null
          return {
            id: info.spec.id,
            label: info.spec.label,
            distance: info.distance,
            frontX: info.frontX,
            frontZ: info.frontZ,
          }
        },
        debugState: () => {
          const state = game.state
          return state ? JSON.parse(JSON.stringify(state)) : null
        },
        debugSetTool: (tool: string) => game.setTool(tool),
        /** แปลง index → พิกัดหน้าจอ (สำหรับ QA/headless click) */
        projectPlot: (index: number) => {
          const center = farm.plotCenter(index)
          return projectWorld(center.x, 0.2, center.z)
        },
        /** จุดกึ่งกลางแผงหน้า → พิกัดหน้าจอ (สำหรับ QA/headless click) */
        projectStation: (id: StationId) => {
          const label = stations.labels.find((item) => item.id === id)
          if (!label) return null
          return projectWorld(label.x, 1.6, label.z)
        },
        /** พิกัดพื้น → พิกัดหน้าจอ (ใช้ทดสอบโหมดวางสปริงเกอร์) */
        projectGround: (x: number, z: number) => projectWorld(x, 0, z),
        teleport: (x: number, z: number) => {
          avatar.group.position.set(x, 0, z)
        },
        interactPlot: (index: number) => interaction.debugInteract(index),
        openStation: (id: StationId) => interaction.debugOpenStation(id),
        pickupSprinkler: (id: string) => interaction.debugPickupSprinkler(id),
        hitStationAt: (x: number, y: number) => interaction.debugHitStationAt(x, y),
        /** QA: เดินหนึ่งเฟรมด้วยมือ (headless/software renderer ช้า) */
        debugFrame: (dt = 0.05) => step(dt),
        debugFrames: (count: number, dt = 0.05) => {
          const total = Math.max(1, Math.min(1200, Math.round(count)))
          for (let i = 0; i < total; i += 1) simulate(dt)
        },
        debugRender: () => renderer.render(scene, camera),
      }
    }

    function projectWorld(x: number, y: number, z: number) {
      const point = new THREE.Vector3(x, y, z).project(camera)
      const rect = canvasElement.getBoundingClientRect()
      return {
        x: rect.left + (point.x * 0.5 + 0.5) * rect.width,
        y: rect.top + (-point.y * 0.5 + 0.5) * rect.height,
        visible: point.z < 1,
      }
    }

    function resize(): void {
      const width = hostElement.clientWidth || window.innerWidth
      const height = hostElement.clientHeight || window.innerHeight
      if (width === 0 || height === 0) return
      displayWidth = width
      displayHeight = height
      renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, maxPixelRatio))
      renderer.setSize(width, height, false)
      const aspect = width / height
      camera.aspect = aspect
      // จอตั้ง (มือถือ) ใช้ FOV กว้างขึ้นเพื่อไม่ให้ตัวละครบังกลางจอ
      camera.fov = aspect < 0.7 ? 70 : aspect < 0.95 ? 62 : 55
      camera.updateProjectionMatrix()
    }

    function scheduleResize(): void {
      // รอให้ layout นิ่งก่อน 1 จังหวะ (event resize บางครั้งมาถึงก่อน layout เปลี่ยน)
      if (resizeTimer !== 0) return
      resizeTimer = window.setTimeout(() => {
        resizeTimer = 0
        resize()
      }, 100)
    }

    resize()

    const resizeObserver = new ResizeObserver(() => resize())
    resizeObserver.observe(hostElement)
    // fallback สำหรับเบราว์เซอร์ที่ ResizeObserver ไม่ส่ง event ตอน emulation/หมุนจอ
    window.addEventListener('resize', scheduleResize)
    window.visualViewport?.addEventListener('resize', scheduleResize)

    function frame(now: number): void {
      if (disposed) return
      if (document.hidden) {
        raf = 0
        return
      }
      const dt = Math.min((now - lastTime) / 1000, 0.05)
      lastTime = now

      // กันกรณี event resize/ResizeObserver ถูกกลืน — เช็คขนาดจริงทุกเฟรม
      if (hostElement.clientWidth !== displayWidth || hostElement.clientHeight !== displayHeight) {
        resize()
      }

      step(dt)
      updateStationLabels(now)
      raf = requestAnimationFrame(frame)
    }

    const labelPoint = new THREE.Vector3()
    const labelDirection = new THREE.Vector3()
    const cameraForward = new THREE.Vector3()

    /** ฉายป้ายชื่อร้านเป็น DOM overlay ~10 ครั้ง/วินาที (ไม่ต้องทุกเฟรม) */
    function updateStationLabels(now: number): void {
      if (now - lastLabelAt < 100) return
      lastLabelAt = now
      if (displayWidth <= 0 || displayHeight <= 0) return

      const near = stations.nearest(avatar.group.position, STATION_REACH)
      camera.getWorldDirection(cameraForward)
      const candidates: Array<ScreenStationLabel & { distance: number; width: number }> = []
      for (const label of stations.labels) {
        labelPoint.set(label.x, label.y, label.z)
        labelDirection.copy(labelPoint).sub(camera.position)
        // ซ่อนเมื่ออยู่ไกลหรืออยู่หลังกล้อง
        const distance = labelDirection.length()
        if (distance > 21) continue
        if (labelDirection.dot(cameraForward) <= 0) continue
        labelPoint.project(camera)
        if (labelPoint.z < -1 || labelPoint.z > 1) continue
        const screenX = (labelPoint.x * 0.5 + 0.5) * displayWidth
        const screenY = (-labelPoint.y * 0.5 + 0.5) * displayHeight
        if (screenX < -70 || screenX > displayWidth + 70) continue
        if (screenY < -40 || screenY > displayHeight + 60) continue
        const isNear = near?.spec.id === label.id
        // ไม่ให้ป้ายทั่วไปบังกลางจอ (ป้ายร้านที่ยืนอยู่ใกล้ยังแสดงได้)
        const centerX = displayWidth / 2
        const centerY = displayHeight / 2
        if (!isNear && Math.abs(screenX - centerX) < 96 && Math.abs(screenY - centerY) < 80) {
          continue
        }
        const width = Math.min(180, 34 + label.label.length * 10)
        candidates.push({
          ...label,
          screenX,
          screenY,
          near: isNear,
          distance,
          width,
        })
      }

      // จัดลำดับ: ร้านที่ใกล้ตัวก่อน แล้วค่อยตามระยะกล้อง — ป้ายที่ซ้อนกันถูกซ่อน
      candidates.sort((a, b) => {
        if (a.near !== b.near) return a.near ? -1 : 1
        return a.distance - b.distance
      })
      const keptRects: Array<{ left: number; right: number; top: number; bottom: number }> = []
      const next: ScreenStationLabel[] = []
      for (const candidate of candidates) {
        const halfWidth = candidate.width / 2
        const rect = {
          left: candidate.screenX - halfWidth,
          right: candidate.screenX + halfWidth,
          top: candidate.screenY - 24,
          bottom: candidate.screenY + 2,
        }
        const overlaps = keptRects.some(
          (other) =>
            rect.left < other.right + 4 &&
            rect.right > other.left - 4 &&
            rect.top < other.bottom + 4 &&
            rect.bottom > other.top - 4,
        )
        if (overlaps) continue
        keptRects.push(rect)
        next.push({
          id: candidate.id,
          label: candidate.label,
          icon: candidate.icon,
          x: candidate.x,
          y: candidate.y,
          z: candidate.z,
          screenX: candidate.screenX,
          screenY: candidate.screenY,
          near: candidate.near,
        })
      }

      const signature = next
        .map((item) => `${item.id}:${Math.round(item.screenX)}:${Math.round(item.screenY)}:${item.near}`)
        .join('|')
      const previous = stationLabels
        .map((item) => `${item.id}:${Math.round(item.screenX)}:${Math.round(item.screenY)}:${item.near}`)
        .join('|')
      if (signature !== previous) stationLabels = next
    }

    // อัปเดตหนึ่งเฟรม — ใช้ร่วมกับ loop ปกติและ debug hook ตอน QA
    function simulate(dt: number): void {
      world.update(dt)
      controls.update(dt)
      farm.tick(dt, avatar.group.position)
      interaction.update(dt)
      stations.update(dt)
      sprinklerPlacement.update(dt)
    }

    function step(dt: number): void {
      simulate(dt)
      renderer.render(scene, camera)
    }

    function start(): void {
      if (disposed || raf !== 0 || document.hidden) return
      lastTime = performance.now()
      raf = requestAnimationFrame(frame)
    }

    function stop(): void {
      if (raf !== 0) {
        cancelAnimationFrame(raf)
        raf = 0
      }
    }

    function onVisibilityChange(): void {
      if (document.hidden) stop()
      else start()
    }

    document.addEventListener('visibilitychange', onVisibilityChange)
    start()

    return () => {
      disposed = true
      controlsReady = false
      controlsRef = undefined
      interactionRef = undefined
      farmRef = null
      playerRef = null
      prompt = null
      stationLabels = []
      placementHint = null
      if (import.meta.env.DEV && debugWindow.__gagScene3D) delete debugWindow.__gagScene3D
      stop()
      document.removeEventListener('visibilitychange', onVisibilityChange)
      resizeObserver.disconnect()
      if (resizeTimer !== 0) window.clearTimeout(resizeTimer)
      window.removeEventListener('resize', scheduleResize)
      window.visualViewport?.removeEventListener('resize', scheduleResize)
      sprinklerPlacement.dispose()
      interaction.dispose()
      stations.dispose()
      controls.dispose()
      farm.dispose()
      world.dispose()
      avatar.dispose()
      renderer.dispose()
      renderer.forceContextLoss()
    }
  })
</script>

<div class="scene3d" class:placing={game.placingSprinkler} bind:this={host}>
  <canvas class="scene-canvas" bind:this={canvas} aria-label="ฉากสวน 3D ของคุณ"></canvas>

  {#if stationLabels.length > 0}
    <div class="station-labels" aria-hidden="true">
      {#each stationLabels as label (label.id)}
        <div
          class="station-label"
          class:near={label.near}
          style={`left:${label.screenX}px; top:${label.screenY}px`}
        >
          <span class="station-label-icon">{label.icon}</span>
          <span class="station-label-text">{label.label}</span>
        </div>
      {/each}
    </div>
  {/if}

  <div
    class="joystick"
    bind:this={joystickElement}
    role="presentation"
    title="ลากเพื่อเดิน"
  >
    <div class="joystick-ring"></div>
    <div class="joystick-knob" bind:this={joystickKnob}></div>
  </div>

  {#if controlsReady}
    <button
      type="button"
      class="jump-button"
      disabled={!active}
      onclick={() => controlsRef?.jump()}
    >กระโดด</button>
  {/if}

  {#if prompt}
    <div
      class="plot-prompt"
      class:plot-prompt-warn={prompt.tone === 'warn'}
      class:plot-prompt-idle={prompt.tone === 'idle'}
      role="status"
      aria-live="polite"
    >
      <span class="prompt-icon" aria-hidden="true">
        {#if prompt.plantId}
          <PlantIcon plantId={prompt.plantId} size={27} />
        {:else}
          {prompt.icon}
        {/if}
      </span>
      <span class="prompt-text">
        <strong class="prompt-title">{prompt.title}</strong>
        {#if prompt.detail}
          <span class="prompt-detail">{prompt.detail}</span>
        {/if}
      </span>
      {#if prompt.showKey && prompt.actionable}
        <kbd class="prompt-key">E</kbd>
      {/if}
    </div>
  {/if}

  {#if game.placingSprinkler}
    <div
      class="placement-bar"
      class:placement-bad={placementHint ? !placementHint.valid : false}
      role="status"
      aria-live="polite"
    >
      <span class="prompt-icon" aria-hidden="true">💦</span>
      <span class="prompt-text">
        <strong class="prompt-title">
          {placementHint?.valid ? 'วางสปริงเกอร์ตรงนี้ได้' : 'โหมดวางสปริงเกอร์'}
        </strong>
        <span class="prompt-detail">
          {placementHint?.reason ?? 'แตะพื้นในสวนเพื่อเลือกตำแหน่ง • กดยกเลิกเพื่อออก'}
        </span>
      </span>
    </div>
  {/if}

  {#if failed}
    <div class="scene-fallback" role="alert">
      <span class="fallback-icon">🌾</span>
      <strong>แสดงฉาก 3D ไม่ได้</strong>
      <p>{errorMessage || 'เบราว์เซอร์ของคุณอาจไม่รองรับ WebGL'}</p>
      <p class="fallback-hint">ลองเปิดด้วย Chrome, Safari หรือ Edge เวอร์ชันใหม่</p>
    </div>
  {/if}
</div>

<style>
  .scene3d {
    position: absolute;
    inset: 0;
    overflow: hidden;
    background: linear-gradient(180deg, #a6d8f2 0%, #dff1c9 68%, #b8d98f 100%);
  }

  .scene-canvas {
    display: block;
    width: 100%;
    height: 100%;
    touch-action: none;
    cursor: grab;
    outline: none;
  }

  .scene-canvas:active {
    cursor: grabbing;
  }

  .scene3d.placing .scene-canvas,
  .scene3d.placing .scene-canvas:active {
    cursor: crosshair;
  }

  /* ---------- ป้ายชื่อร้าน (DOM overlay) ---------- */

  .station-labels {
    position: absolute;
    inset: 0;
    z-index: 7;
    overflow: hidden;
    pointer-events: none;
  }

  .station-label {
    position: absolute;
    display: flex;
    align-items: center;
    gap: 4px;
    max-width: 180px;
    padding: 3px 8px;
    border-radius: 999px;
    background: rgba(6, 33, 15, 0.72);
    border: 1.5px solid rgba(255, 255, 255, 0.24);
    box-shadow: 0 3px 8px rgba(6, 25, 12, 0.2);
    color: #f0fdf4;
    font-size: 0.68rem;
    font-weight: 700;
    line-height: 1.3;
    white-space: nowrap;
    transform: translate(-50%, -100%);
    transition:
      background 0.15s ease,
      border-color 0.15s ease,
      color 0.15s ease;
  }

  .station-label.near {
    background: linear-gradient(160deg, #fde047, #f59e0b);
    border-color: #fff7d6;
    color: #422006;
    box-shadow:
      0 0 0 2px rgba(250, 204, 21, 0.28),
      0 4px 12px rgba(6, 25, 12, 0.28);
  }

  .station-label-icon {
    font-size: 0.78rem;
    line-height: 1;
  }

  .station-label-text {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .joystick {
    position: absolute;
    left: max(16px, env(safe-area-inset-left));
    bottom: max(18px, calc(env(safe-area-inset-bottom) + 12px));
    z-index: 6;
    display: none;
    width: 104px;
    height: 104px;
    border-radius: 50%;
    border: 2px solid rgba(255, 255, 255, 0.62);
    background: radial-gradient(circle at 40% 30%, rgba(255, 255, 255, 0.24), rgba(6, 33, 15, 0.24));
    box-shadow:
      inset 0 0 22px rgba(6, 33, 15, 0.2),
      0 6px 16px rgba(6, 25, 12, 0.22);
    touch-action: none;
    user-select: none;
    -webkit-user-select: none;
  }

  .joystick-ring {
    position: absolute;
    inset: 14px;
    border-radius: 50%;
    border: 1.5px dashed rgba(255, 255, 255, 0.45);
    pointer-events: none;
  }

  .jump-button {
    position: absolute;
    right: max(12px, env(safe-area-inset-right));
    bottom: max(116px, calc(env(safe-area-inset-bottom) + 110px));
    z-index: 8;
    display: none;
    min-height: 48px;
    padding: 0 14px;
    border: 2px solid rgba(255, 255, 255, 0.7);
    border-radius: 999px;
    background: var(--green-800);
    box-shadow: var(--shadow-sm);
    color: #fff;
    font: inherit;
    font-size: 0.82rem;
    font-weight: 800;
    touch-action: manipulation;
    user-select: none;
  }

  .jump-button:active {
    background: var(--green-700);
  }

  .joystick-knob {
    position: absolute;
    left: 50%;
    top: 50%;
    width: 46px;
    height: 46px;
    margin: -23px 0 0 -23px;
    border-radius: 50%;
    background: radial-gradient(circle at 35% 30%, #fef9c3, #facc15 55%, #d97706);
    border: 2px solid rgba(255, 255, 255, 0.85);
    box-shadow:
      inset 0 1px 2px rgba(255, 255, 255, 0.7),
      0 3px 8px rgba(0, 0, 0, 0.28);
    pointer-events: none;
    will-change: transform;
  }

  .scene-fallback {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    padding: 24px;
    text-align: center;
    color: var(--green-900);
    background: linear-gradient(180deg, #cfe9f8, #e6f4d4);
  }

  /* ---------- Prompt โต้ตอบแปลงผัก ---------- */

  .plot-prompt {
    position: absolute;
    left: 50%;
    bottom: calc(max(14px, env(safe-area-inset-bottom)) + 82px);
    z-index: 25;
    display: flex;
    align-items: center;
    gap: 9px;
    max-width: min(92vw, 480px);
    padding: 8px 14px;
    border-radius: 999px;
    background: rgba(6, 33, 15, 0.82);
    border: 1.5px solid rgba(255, 255, 255, 0.3);
    box-shadow: 0 6px 18px rgba(6, 25, 12, 0.28);
    color: #f0fdf4;
    transform: translateX(-50%);
    pointer-events: none;
    animation: prompt-in 0.16s ease-out;
  }

  .placement-bar {
    position: absolute;
    left: 50%;
    bottom: calc(max(14px, env(safe-area-inset-bottom)) + 82px);
    z-index: 26;
    display: flex;
    align-items: center;
    gap: 9px;
    max-width: min(92vw, 520px);
    padding: 8px 14px;
    border-radius: 999px;
    background: rgba(6, 33, 15, 0.86);
    border: 1.5px solid rgba(134, 239, 172, 0.6);
    box-shadow: 0 6px 18px rgba(6, 25, 12, 0.3);
    color: #f0fdf4;
    transform: translateX(-50%);
    pointer-events: none;
    animation: prompt-in 0.16s ease-out;
  }

  .placement-bar .prompt-detail {
    color: #bbf7d0;
    white-space: normal;
  }

  .placement-bar.placement-bad {
    background: rgba(74, 26, 12, 0.9);
    border-color: rgba(253, 186, 116, 0.6);
  }

  .placement-bar.placement-bad .prompt-detail {
    color: #fed7aa;
  }

  .plot-prompt-warn {
    background: rgba(74, 26, 12, 0.88);
    border-color: rgba(253, 186, 116, 0.55);
  }

  .plot-prompt-idle {
    background: rgba(15, 40, 25, 0.78);
    border-color: rgba(255, 255, 255, 0.18);
  }

  .prompt-icon {
    font-size: 1.15rem;
    line-height: 1;
    flex-shrink: 0;
  }

  .prompt-text {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-width: 0;
  }

  .prompt-title {
    font-size: 0.82rem;
    font-weight: 700;
    line-height: 1.35;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .prompt-detail {
    font-size: 0.66rem;
    font-weight: 500;
    color: #bbf7d0;
    line-height: 1.35;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .plot-prompt-warn .prompt-detail {
    color: #fed7aa;
  }

  .prompt-key {
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    flex-shrink: 0;
    border-radius: 8px;
    background: linear-gradient(160deg, #fef9c3, #facc15);
    color: #422006;
    font-family: inherit;
    font-size: 0.78rem;
    font-weight: 800;
    box-shadow:
      inset 0 1px 1px rgba(255, 255, 255, 0.8),
      0 2px 6px rgba(0, 0, 0, 0.28);
  }

  @keyframes prompt-in {
    from {
      opacity: 0;
      transform: translate(-50%, 6px);
    }
    to {
      opacity: 1;
      transform: translate(-50%, 0);
    }
  }

  @media (max-width: 1023px), (pointer: coarse) {
    .plot-prompt,
    .placement-bar {
      bottom: max(176px, calc(env(safe-area-inset-bottom) + 168px));
      max-width: calc(100vw - 24px);
      padding: 7px 12px;
    }

    .station-label {
      font-size: 0.62rem;
      padding: 2px 6px;
      max-width: 132px;
    }

    .station-label-icon {
      font-size: 0.7rem;
    }
  }

  @media (max-width: 430px) {
    .plot-prompt,
    .placement-bar {
      gap: 7px;
      padding: 7px 11px;
      border-radius: 16px;
      align-items: flex-start;
    }

    .prompt-title {
      font-size: 0.78rem;
    }

    .prompt-detail {
      font-size: 0.62rem;
      white-space: normal;
    }

    .prompt-icon {
      font-size: 1rem;
      margin-top: 1px;
    }
  }

  .scene-fallback .fallback-icon {
    font-size: 2.4rem;
  }

  .scene-fallback strong {
    font-size: 1rem;
  }

  .scene-fallback p {
    font-size: 0.8rem;
    color: var(--ink-soft);
    max-width: 340px;
    line-height: 1.55;
  }

  .scene-fallback .fallback-hint {
    font-size: 0.72rem;
    color: var(--muted);
  }

  @media (pointer: coarse), (max-width: 640px) {
    .joystick,
    .jump-button {
      display: block;
    }
  }
</style>
