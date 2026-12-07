// การโต้ตอบกับแปลงผักในฉาก 3D
// - raycast จาก pointer ไปยัง mesh ฐานแปลง
// - แยก "คลิก" ออกจาก "ลากกล้อง" (ขยับน้อย + เวลาสั้น)
// - ต้องเดินเข้าไปใกล้แปลง ≤ 2.8 ม. จึงจะสั่งงานได้
// - คีย์ E = โต้ตอบแปลงใกล้สุด, มือถือใช้การแตะแปลง
// - เรียก action ผ่าน callback ของเกม (backend ยังเป็นเจ้าของ state)

import * as THREE from 'three'
import type { Action, EventKind, GameState, Plant, Sprinkler } from '../types'
import { formatNumber, formatWeight } from '../format'
import type { Farm } from './crops'
import { STATION_REACH, type NearestStation, type Stations } from './stations'
import type { StationId } from '../stationMeta'
import { stationInfo } from '../stationMeta'

/** ระยะเอื้อมจากตัวผู้เล่นถึงกลางแปลง (เมตร) */
export const PLOT_REACH = 2.8
/** ระยะเอื้อมเก็บสปริงเกอร์ที่วางแล้ว (เมตร) */
export const SPRINKLER_REACH = 2.2
/** ขยับ pointer เกินนี้ถือว่าลากกล้อง ไม่ใช่คลิก */
const CLICK_MAX_MOVE = 6
/** กดค้างนานเกินนี้ถือว่าลากกล้อง */
const CLICK_MAX_MS = 650
/** กันการยิง action ซ้ำรัว ๆ */
const ACTION_COOLDOWN_MS = 220

export type PromptKind = 'plot' | 'station' | 'sprinkler'

export interface ScenePrompt {
  kind: PromptKind
  icon: string
  plantId?: string
  title: string
  detail: string
  tone: 'action' | 'warn' | 'idle'
  /** true = แสดงป้ายคีย์ E (เดสก์ท็อป) */
  showKey: boolean
  /** true = prompt นี้สั่งงานได้จริงตอนนี้ */
  actionable: boolean
  /** มีเฉพาะ prompt ของแปลง */
  index?: number
  /** มีเฉพาะ prompt ของแผงร้าน */
  stationId?: StationId
  /** มีเฉพาะ prompt ของสปริงเกอร์ */
  sprinklerId?: string
}

/** prompt รองรับแผงร้าน/สปริงเกอร์ด้วย — ไม่ใช่แค่แปลง */
export type PlotPrompt = ScenePrompt

export interface InteractionOptions {
  camera: THREE.PerspectiveCamera
  domElement: HTMLElement
  farm: Farm
  stations: Stations
  getState(): GameState | null
  getPlants(): ReadonlyMap<string, Plant>
  getTool(): string
  getPlayerPosition(): { x: number; z: number }
  isPending(): boolean
  isPlacingSprinkler(): boolean
  hasEquipment(id: string): boolean
  act(action: Action): void
  toast(kind: EventKind, text: string, icon?: string): void
  onPrompt(prompt: ScenePrompt | null): void
  openStation(id: StationId): void
  pickupSprinkler(id: string): void
}


export interface Interaction {
  update(dt: number): void
  setEnabled(enabled: boolean): void
  isEnabled(): boolean
  /** DEV: สั่งโต้ตอบแปลงจาก QA โดยไม่ต้องคลิก (ยังตรวจระยะเอื้อมตามปกติ) */
  debugInteract(index: number): void
  /** DEV: เปิดแผงร้านจาก QA (ยังตรวจระยะเอื้อมตามปกติ) */
  debugOpenStation(id: StationId): void
  /** DEV: เก็บสปริงเกอร์จาก QA (ยังตรวจระยะเอื้อมตามปกติ) */
  debugPickupSprinkler(id: string): void
  /** DEV: ตรวจว่า mesh แผงร้านถูก raycast ที่พิกัดหน้าจอนี้หรือไม่ */
  debugHitStationAt(clientX: number, clientY: number): StationId | null
  dispose(): void
}

function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable
}

interface PlotInfo {
  index: number
  locked: boolean
  center: { x: number; z: number }
  distance: number
  plot: GameState['plots'][number] | undefined
}

interface SprinklerInfo {
  sprinkler: Sprinkler
  distance: number
}

export function createInteraction(options: InteractionOptions): Interaction {
  const { camera, domElement, farm } = options
  const raycaster = new THREE.Raycaster()
  const pointer = new THREE.Vector2()
  const coarsePointer = window.matchMedia('(pointer: coarse)').matches

  let enabled = true
  let pointerInside = false
  let pressed = false
  let pressedPointer = -1
  let downX = 0
  let downY = 0
  let downTime = 0
  let maxMove = 0
  let pointerX = 0
  let pointerY = 0
  let busyUntil = 0
  let lastPromptSignature = ''
  /** กัน compatibility click ที่ตามหลังการแตะ (อาจไปกดปุ่มใน modal ที่เพิ่งเปิด) */
  let suppressNextClick = false
  let suppressClickUntil = 0

  function setPointer(clientX: number, clientY: number): void {
    pointerX = clientX
    pointerY = clientY
  }

  function updatePointerNdc(): boolean {
    const rect = domElement.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return false
    pointer.set(
      ((pointerX - rect.left) / rect.width) * 2 - 1,
      -((pointerY - rect.top) / rect.height) * 2 + 1,
    )
    return true
  }

  function hitPlot(): number {
    if (!pointerInside || !updatePointerNdc()) return -1
    raycaster.setFromCamera(pointer, camera)
    const targets = farm.getPlotMeshes()
    if (targets.length === 0) return -1
    const hits = raycaster.intersectObjects(targets, false)
    for (const hit of hits) {
      if (!hit.object.visible) continue
      const index = hit.object.userData.plotIndex
      if (typeof index === 'number') return index
    }
    return -1
  }

  function hitStation(): StationId | null {
    if (!pointerInside || !updatePointerNdc()) return null
    raycaster.setFromCamera(pointer, camera)
    const targets = options.stations.getHitMeshes()
    if (targets.length === 0) return null
    const hits = raycaster.intersectObjects(targets, false)
    const player = options.getPlayerPosition()
    let best: StationId | null = null
    let bestDistance = Number.POSITIVE_INFINITY
    for (const hit of hits) {
      if (!hit.object.visible) continue
      const id = hit.object.userData.stationId
      if (typeof id !== 'string') continue
      const front = options.stations.frontPoint(id as StationId)
      if (!front) continue
      // กล่องโปร่งใสของแผงที่อยู่ไกลอาจบังแผงใกล้ในมุมกล้อง — เลือกแผงที่ผู้เล่นใกล้ที่สุด
      const distance = Math.hypot(front.x - player.x, front.z - player.z)
      if (distance < bestDistance) {
        bestDistance = distance
        best = id as StationId
      }
    }
    return best
  }

  function plotInfo(index: number): PlotInfo | null {
    const state = options.getState()
    if (!state) return null
    if (index < 0) return null
    const center = farm.plotCenter(index)
    const player = options.getPlayerPosition()
    const distance = Math.hypot(center.x - player.x, center.z - player.z)
    return {
      index,
      locked: index >= state.unlockedPlots,
      center,
      distance,
      plot: state.plots[index],
    }
  }

  function nearestReachable(): PlotInfo | null {
    const state = options.getState()
    if (!state) return null
    const player = options.getPlayerPosition()
    const total = farm.getPlotMeshes().length
    let best: PlotInfo | null = null
    for (let i = 0; i < total; i += 1) {
      const center = farm.plotCenter(i)
      const distance = Math.hypot(center.x - player.x, center.z - player.z)
      if (distance > PLOT_REACH) continue
      if (!best || distance < best.distance) {
        best = {
          index: i,
          locked: i >= state.unlockedPlots,
          center,
          distance,
          plot: state.plots[i],
        }
      }
    }
    return best
  }

  function nearestStation(): NearestStation | null {
    return options.stations.nearest(options.getPlayerPosition(), STATION_REACH)
  }

  function nearestSprinkler(): SprinklerInfo | null {
    const state = options.getState()
    if (!state) return null
    const player = options.getPlayerPosition()
    let best: SprinklerInfo | null = null
    for (const sprinkler of state.sprinklers) {
      const distance = Math.hypot(sprinkler.x - player.x, sprinkler.z - player.z)
      if (distance > SPRINKLER_REACH) continue
      if (!best || distance < best.distance) best = { sprinkler, distance }
    }
    return best
  }

  function stationPrompt(nearest: NearestStation): ScenePrompt {
    const info = stationInfo(nearest.spec.id)
    return {
      kind: 'station',
      stationId: nearest.spec.id,
      icon: info.icon,
      title: `เปิด${info.label}`,
      detail: coarsePointer ? 'แตะแผงเพื่อเปิดร้าน' : 'กด E เพื่อเปิดร้าน',
      tone: 'action',
      showKey: !coarsePointer,
      actionable: true,
    }
  }

  function sprinklerPrompt(info: SprinklerInfo): ScenePrompt {
    return {
      kind: 'sprinkler',
      sprinklerId: info.sprinkler.id,
      icon: '💦',
      title: 'เก็บสปริงเกอร์คืน',
      detail: coarsePointer ? 'แตะเพื่อเก็บสปริงเกอร์' : 'กด E เพื่อเก็บสปริงเกอร์คืน',
      tone: 'action',
      showKey: !coarsePointer,
      actionable: true,
    }
  }

  function promptFor(info: PlotInfo, reachable: boolean): ScenePrompt {
    const state = options.getState()
    if (!state) {
      return {
kind: 'plot',
index: info.index,
        icon: '🌱',
        title: 'กำลังโหลดสวน...',
        detail: '',
        tone: 'idle',
        showKey: false,
        actionable: false,
      }
    }

    if (!reachable) {
      return {
kind: 'plot',
index: info.index,
        icon: '🚶',
        title: 'เดินเข้าไปใกล้แปลงก่อนนะ',
        detail: `แปลงที่ ${info.index + 1} · อีก ${info.distance.toFixed(1)} ม.`,
        tone: 'warn',
        showKey: false,
        actionable: false,
      }
    }

    if (info.locked) {
      const isNext = info.index === state.unlockedPlots
      return {
kind: 'plot',
index: info.index,
        icon: '🟫',
        title: isNext
          ? `ปลดล็อกแปลง ${formatNumber(state.plotCost)} 💰`
          : 'แปลงนี้ยังไม่ถึงคิว',
        detail: isNext
          ? `แปลงที่ ${info.index + 1} · ยังไม่ได้เปิด`
          : `แปลงถัดไปคือแปลงที่ ${state.unlockedPlots + 1}`,
        tone: isNext ? 'action' : 'warn',
        showKey: isNext && !coarsePointer,
        actionable: isNext,
      }
    }

    const plot = info.plot
    const plant = plot && plot.plantId ? options.getPlants().get(plot.plantId) : undefined
    const tool = options.getTool()

    if (tool === 'water') {
      if (!options.hasEquipment('watering_can')) {
        return {
kind: 'plot',
index: info.index,
          icon: '🚿',
          title: 'ไม่พบบัวรดน้ำในกระเป๋า',
          detail: 'ลองรีเฟรชหน้าเพื่อซิงก์ข้อมูลใหม่',
          tone: 'warn',
          showKey: false,
          actionable: false,
        }
      }
      if (!plant) {
        return {
kind: 'plot',
index: info.index,
          icon: '🕳️',
          title: 'แปลงว่าง',
          detail: 'เลือกเมล็ดพันธุ์เพื่อปลูกก่อน',
          tone: 'idle',
          showKey: false,
          actionable: false,
        }
      }
      if (plot && plot.stage >= 3) {
        return {
kind: 'plot',
index: info.index,
          icon: '🧺',
          title: `${plant.name} พร้อมเก็บ · ${formatWeight(plot.weightGrams)}`,
          detail: 'เปลี่ยนเป็นเครื่องมือเก็บเกี่ยว',
          tone: 'idle',
          showKey: false,
          actionable: false,
        }
      }
      if (plot?.watered) {
        return {
kind: 'plot',
index: info.index,
          icon: '💧',
          title: `${plant.name} รดน้ำแล้ว`,
          detail: plot.regrowing ? 'รอผลผลิตรอบใหม่' : 'รอให้โตขึ้นแล้วรดอีกครั้ง',
          tone: 'idle',
          showKey: false,
          actionable: false,
        }
      }
      return {
kind: 'plot',
index: info.index,
        icon: '💧',
        title: `รดน้ำ ${plant.name}`,
        detail: coarsePointer ? 'แตะแปลงเพื่อรดน้ำ' : 'กด E เพื่อรดน้ำแปลงนี้',
        tone: 'action',
        showKey: !coarsePointer,
        actionable: true,
      }
    }

    if (tool === 'harvest') {
      if (!plot || !plant) {
        return {
kind: 'plot',
index: info.index,
          icon: '🕳️',
          title: 'แปลงว่าง',
          detail: 'ไม่มีอะไรให้เก็บเกี่ยว',
          tone: 'idle',
          showKey: false,
          actionable: false,
        }
      }
      if (plot.stage < 3) {
        return {
kind: 'plot',
index: info.index,
          icon: '⏳',
          title: plot.regrowing ? `${plant.name} กำลังโตอีกรอบ` : `${plant.name} ยังโตไม่เต็มที่`,
          detail: plot.regrowing && !plot.watered ? 'รดน้ำให้ผลผลิตรอบใหม่โต' : 'รอให้โตเต็มที่ก่อนเก็บเกี่ยว',
          tone: 'idle',
          showKey: false,
          actionable: false,
        }
      }
      return {
kind: 'plot',
index: info.index,
        icon: '🧺',
        title: `เก็บเกี่ยว ${plant.name} · ${formatWeight(plot.weightGrams)}`,
        detail: coarsePointer ? 'แตะแปลงเพื่อเก็บเกี่ยว' : 'กด E เพื่อเก็บเกี่ยว',
        tone: 'action',
        showKey: !coarsePointer,
        actionable: true,
      }
    }

    if (tool === 'clear') {
      if (!plant) {
        return {
kind: 'plot',
index: info.index,
          icon: '🕳️',
          title: 'แปลงว่างอยู่แล้ว',
          detail: 'ไม่มีอะไรให้ขุด',
          tone: 'idle',
          showKey: false,
          actionable: false,
        }
      }
      return {
kind: 'plot',
index: info.index,
        icon: '⛏️',
        title: `ขุด ${plant.name} ทิ้ง`,
        detail: coarsePointer ? 'แตะแปลงเพื่อขุด' : 'กด E เพื่อขุดแปลงนี้',
        tone: 'action',
        showKey: !coarsePointer,
        actionable: true,
      }
    }

    const seed = options.getPlants().get(tool)
    if (!seed) {
      return {
kind: 'plot',
index: info.index,
        icon: '🧰',
        title: 'เลือกเมล็ดหรือเครื่องมือก่อน',
        detail: 'เปิดแผงเพื่อเลือกสิ่งที่จะทำ',
        tone: 'idle',
        showKey: false,
        actionable: false,
      }
    }
    if (plot && plot.plantId) {
      return {
kind: 'plot',
index: info.index,
        icon: '🌱',
        title: 'มีพืชปลูกอยู่แล้วนะ!',
        detail: plot.stage === 3 && plant
          ? `${plant.name} พร้อมเก็บ · ${formatWeight(plot.weightGrams)}`
          : `${plant?.name ?? 'พืช'} กำลังโตอยู่`,
        tone: 'warn',
        showKey: false,
        actionable: false,
      }
    }
    return {
kind: 'plot',
index: info.index,
      icon: '🌱',
      plantId: seed.id,
      title: `ปลูก ${seed.name}`,
      detail: coarsePointer ? 'แตะแปลงเพื่อปลูก' : 'กด E เพื่อปลูกในแปลงนี้',
      tone: 'action',
      showKey: !coarsePointer,
      actionable: true,
    }
  }

  function emitPrompt(next: ScenePrompt | null): void {
    const signature = next
      ? `${next.kind}|${next.index ?? ''}|${next.stationId ?? ''}|${next.sprinklerId ?? ''}|${next.plantId ?? ''}|${next.title}|${next.detail}|${next.tone}|${next.showKey}|${next.actionable}`
      : ''
    if (signature === lastPromptSignature) return
    lastPromptSignature = signature
    options.onPrompt(next)
  }

  function beginAction(): boolean {
    if (!enabled || options.isPlacingSprinkler()) return false
    const now = Date.now()
    if (options.isPending() || now < busyUntil) return false
    busyUntil = now + ACTION_COOLDOWN_MS
    return true
  }

  function execute(index: number): void {
    if (!enabled || options.isPlacingSprinkler()) return
    const state = options.getState()
    if (!state) return
    const info = plotInfo(index)
    if (!info) return
    if (info.distance > PLOT_REACH) {
      options.toast('info', 'เดินเข้าไปใกล้แปลงก่อนนะ', '🚶')
      return
    }

    if (info.locked) {
      if (info.index !== state.unlockedPlots) {
        options.toast(
          'info',
          `แปลงนี้ยังไม่ถึงคิว — เปิดแปลงที่ ${state.unlockedPlots + 1} ก่อนนะ`,
          '🔒',
        )
        return
      }
      if (!beginAction()) return
      // backend อนุญาตให้เปิดได้เฉพาะแปลงถัดไปตามลำดับ
      options.act({ type: 'unlock_plot', plot: state.unlockedPlots })
      return
    }

    if (!beginAction()) return

    const plot = info.plot
    const tool = options.getTool()

    if (tool === 'water') {
      if (!options.hasEquipment('watering_can')) {
        options.toast('info', 'ไม่พบบัวรดน้ำ — ลองรีเฟรชหน้า', '🚿')
        return
      }
      if (!plot || !plot.plantId) {
        options.toast('info', 'แปลงว่าง ปลูกเมล็ดพันธุ์ก่อนนะ', '🕳️')
        return
      }
      options.act({ type: 'water', plot: index })
      return
    }

    if (tool === 'harvest') {
      if (!plot || !plot.plantId) {
        options.toast('info', 'แปลงว่าง ไม่มีอะไรให้เก็บเกี่ยว', '🕳️')
        return
      }
      options.act({ type: 'harvest', plot: index })
      return
    }

    if (tool === 'clear') {
      if (!plot || !plot.plantId) {
        options.toast('info', 'แปลงนี้ว่างอยู่แล้ว', '🕳️')
        return
      }
      options.act({ type: 'clear', plot: index })
      return
    }

    const seed = options.getPlants().get(tool)
    if (!seed) {
      options.toast('info', 'เลือกเครื่องมือหรือเมล็ดพันธุ์ก่อนนะ', '🌱')
      return
    }
    if (plot && plot.plantId) {
      options.toast('info', 'มีพืชปลูกอยู่แล้วนะ!', '🌱')
      return
    }
    options.act({ type: 'plant', plot: index, plantId: seed.id })
  }

  function executeStation(id: StationId, fromClick: boolean): void {
    if (!enabled || options.isPlacingSprinkler()) return
    const front = options.stations.frontPoint(id)
    if (!front) return
    const player = options.getPlayerPosition()
    const distance = Math.hypot(front.x - player.x, front.z - player.z)
    if (distance > STATION_REACH) {
      options.toast('info', 'เดินเข้าไปใกล้แผงก่อนนะ', '🚶')
      return
    }
    if (!fromClick) {
      if (!beginAction()) return
    }
    options.openStation(id)
  }

  function executeSprinkler(id: string, fromClick: boolean): void {
    if (!enabled || options.isPlacingSprinkler()) return
    const state = options.getState()
    if (!state) return
    const sprinkler = state.sprinklers.find((item) => item.id === id)
    if (!sprinkler) return
    const player = options.getPlayerPosition()
    const distance = Math.hypot(sprinkler.x - player.x, sprinkler.z - player.z)
    if (distance > SPRINKLER_REACH) {
      options.toast('info', 'เดินเข้าไปใกล้สปริงเกอร์ก่อนนะ', '🚶')
      return
    }
    if (!fromClick && !beginAction()) return
    options.pickupSprinkler(id)
  }

  function onPointerDown(event: PointerEvent): void {
    if (!enabled) return
    if (event.pointerType === 'mouse' && event.button !== 0) return
    // กัน compatibility mouse events/click ที่ตามมาหลังแตะ (จะไปกดปุ่มใน modal ที่เพิ่งเปิด)
    if (event.pointerType !== 'mouse') event.preventDefault()
    pressed = true
    pressedPointer = event.pointerId
    downX = event.clientX
    downY = event.clientY
    downTime = event.timeStamp
    maxMove = 0
    pointerInside = true
    setPointer(event.clientX, event.clientY)
  }

  function onPointerMove(event: PointerEvent): void {
    pointerInside = true
    setPointer(event.clientX, event.clientY)
    if (pressed && event.pointerId === pressedPointer) {
      const distance = Math.hypot(event.clientX - downX, event.clientY - downY)
      if (distance > maxMove) maxMove = distance
    }
  }

  function onPointerUp(event: PointerEvent): void {
    if (!pressed || event.pointerId !== pressedPointer) return
    pressed = false
    pressedPointer = -1
    const distance = Math.hypot(event.clientX - downX, event.clientY - downY)
    const moved = Math.max(maxMove, distance)
    const duration = event.timeStamp - downTime
    setPointer(event.clientX, event.clientY)
    if (!enabled) return
    const maxMs = event.pointerType === 'mouse' ? CLICK_MAX_MS : 1000
    if (moved > CLICK_MAX_MOVE || duration > maxMs) return
    updatePointerNdc()
    const stationId = hitStation()
    if (stationId) {
      if (event.pointerType !== 'mouse') {
        // Chrome สร้าง click ตามหลังการแตะช้ากว่าปกติ — กลืน click แรกหลังเปิด modal
        suppressNextClick = true
        suppressClickUntil = performance.now() + 3000
      }
      executeStation(stationId, true)
      return
    }
    const index = hitPlot()
    if (index >= 0) execute(index)
  }

  function onPointerCancel(): void {
    pressed = false
    pressedPointer = -1
  }

  function onWindowClick(event: MouseEvent): void {
    if (!suppressNextClick) return
    if (performance.now() > suppressClickUntil) {
      suppressNextClick = false
      return
    }
    suppressNextClick = false
    event.preventDefault()
    event.stopPropagation()
  }

  function onPointerEnter(event: PointerEvent): void {
    pointerInside = true
    setPointer(event.clientX, event.clientY)
  }

  function onPointerLeave(): void {
    if (pressed) return
    pointerInside = false
  }

  function onKeyDown(event: KeyboardEvent): void {
    if (!enabled) return
    if (event.code !== 'KeyE' || event.repeat) return
    if (event.metaKey || event.ctrlKey || event.altKey) return
    if (isTypingTarget(event.target)) return

    const station = nearestStation()
    if (station) {
      event.preventDefault()
      executeStation(station.spec.id, false)
      return
    }

    const sprinkler = nearestSprinkler()
    if (sprinkler) {
      event.preventDefault()
      executeSprinkler(sprinkler.sprinkler.id, false)
      return
    }

    const nearest = nearestReachable()
    if (!nearest) {
      options.toast('info', 'ไม่มีอะไรอยู่ใกล้ตัว ลองเดินเข้าไปใกล้แปลงหรือแผงร้านก่อนนะ', '🚶')
      return
    }
    event.preventDefault()
    execute(nearest.index)
  }

  domElement.addEventListener('pointerdown', onPointerDown)
  domElement.addEventListener('pointermove', onPointerMove)
  domElement.addEventListener('pointerup', onPointerUp)
  domElement.addEventListener('pointercancel', onPointerCancel)
  domElement.addEventListener('pointerenter', onPointerEnter)
  domElement.addEventListener('pointerleave', onPointerLeave)
  window.addEventListener('keydown', onKeyDown)
  window.addEventListener('click', onWindowClick, true)

  return {
    update() {
      if (!enabled || options.isPlacingSprinkler()) {
        farm.clearHighlight()
        options.stations.setHighlight(null)
        emitPrompt(null)
        return
      }

      const station = nearestStation()
      if (station) {
        options.stations.setHighlight(station.spec.id)
        farm.clearHighlight()
        emitPrompt(stationPrompt(station))
        return
      }
      options.stations.setHighlight(null)

      const sprinkler = nearestSprinkler()
      if (sprinkler) {
        farm.clearHighlight()
        emitPrompt(sprinklerPrompt(sprinkler))
        return
      }

      const hovered = hitPlot()
      if (hovered >= 0) {
        const info = plotInfo(hovered)
        if (info) {
          const reachable = info.distance <= PLOT_REACH
          farm.setHighlight(hovered, reachable)
          emitPrompt(promptFor(info, reachable))
          return
        }
      }

      const nearest = nearestReachable()
      if (nearest) {
        farm.setHighlight(nearest.index, true)
        emitPrompt(promptFor(nearest, true))
        return
      }

      farm.clearHighlight()
      emitPrompt(null)
    },

    setEnabled(value) {
      if (enabled === value) return
      enabled = value
      if (!enabled) {
        pressed = false
        pressedPointer = -1
        farm.clearHighlight()
        options.stations.setHighlight(null)
        emitPrompt(null)
      }
    },

    isEnabled() {
      return enabled
    },

    debugInteract(index) {
      execute(index)
    },

    debugOpenStation(id) {
      executeStation(id, false)
    },

    debugPickupSprinkler(id) {
      executeSprinkler(id, false)
    },

    debugHitStationAt(clientX, clientY) {
      pointerInside = true
      setPointer(clientX, clientY)
      return hitStation()
    },

    dispose() {
      enabled = false
      pressed = false
      farm.clearHighlight()
      options.stations.setHighlight(null)
      domElement.removeEventListener('pointerdown', onPointerDown)
      domElement.removeEventListener('pointermove', onPointerMove)
      domElement.removeEventListener('pointerup', onPointerUp)
      domElement.removeEventListener('pointercancel', onPointerCancel)
      domElement.removeEventListener('pointerenter', onPointerEnter)
      domElement.removeEventListener('pointerleave', onPointerLeave)
      window.removeEventListener('keydown', onKeyDown)
      window.removeEventListener('click', onWindowClick, true)
      options.onPrompt(null)
    },
  }
}
