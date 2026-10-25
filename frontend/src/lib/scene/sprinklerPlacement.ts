// โหมดวางสปริงเกอร์: ghost โปร่งแสง + วงแหวนรัศมีบนพื้น
// - raycast ลงระนาบพื้นตาม pointer, snap 0.1 ม.
// - ตรวจกฎเดียวกับ backend (bounds / ห่างแปลง / ห่างสปริงเกอร์)
// - คลิก/แตะพื้น = วาง (ออปติมิสติก) แล้วออกจากโหมด, Esc/คลิกขวา/ปุ่ม HUD = ยกเลิก
// - ระหว่างโหมดนี้ interaction แปลง/ร้านถูกปิด แต่กล้องยังหมุน/ซูมได้

import * as THREE from 'three'
import type { Action, EventKind, FarmLayout, GameState } from '../types'

/** ขอบเขตวางสปริงเกอร์ — ต้องตรงกับ backend/internal/game/equipment.go */
const BOUNDS = { minX: -9.1, maxX: 9.1, minZ: -7.7, maxZ: 7.7 }
/** ระยะห่างขั้นต่ำจากกลางแปลง = ครึ่งขนาดแปลง + 0.2 (ตรงกับ backend) */
const PLOT_GAP = 0.2
/** ระยะห่างขั้นต่ำระหว่างสปริงเกอร์สองตัว */
const SPRINKLER_GAP = 1.6
/** ขยับ pointer เกินนี้ถือว่าลากกล้อง ไม่ใช่คลิกวาง */
const CLICK_MAX_MOVE = 6
const CLICK_MAX_MS = 650

export interface PlacementHint {
  valid: boolean
  reason: string
}

export interface SprinklerPlacementOptions {
  scene: THREE.Scene
  camera: THREE.PerspectiveCamera
  domElement: HTMLElement
  getLayout(): FarmLayout | null
  getState(): GameState | null
  isPlacing(): boolean
  isPending(): boolean
  act(action: Action): void
  toast(kind: EventKind, text: string, icon?: string): void
  onCancel(): void
  onHint(hint: PlacementHint | null): void
}

export interface SprinklerPlacement {
  update(dt: number): void
  dispose(): void
}

interface RuleResult {
  valid: boolean
  reason: string
}

export function createSprinklerPlacement(
  options: SprinklerPlacementOptions,
): SprinklerPlacement {
  const { camera, domElement } = options
  const coarsePointer = window.matchMedia('(pointer: coarse)').matches
  const group = new THREE.Group()
  group.name = 'sprinkler-placement'
  group.visible = false
  options.scene.add(group)

  const raycaster = new THREE.Raycaster()
  const pointer = new THREE.Vector2()
  const groundPlane = new THREE.Plane(new THREE.Vector3(0, 1, 0), 0)
  const hitPoint = new THREE.Vector3()

  const ghostMaterial = new THREE.MeshStandardMaterial({
    color: 0x4ade80,
    emissive: 0x16a34a,
    emissiveIntensity: 0.5,
    transparent: true,
    opacity: 0.55,
    depthWrite: false,
  })
  const discMaterial = new THREE.MeshBasicMaterial({
    color: 0x4ade80,
    transparent: true,
    opacity: 0.16,
    depthWrite: false,
    side: THREE.DoubleSide,
  })
  const ringMaterial = new THREE.MeshBasicMaterial({
    color: 0x4ade80,
    transparent: true,
    opacity: 0.85,
    depthWrite: false,
    side: THREE.DoubleSide,
  })

  const baseGeometry = new THREE.CylinderGeometry(0.18, 0.22, 0.12, 10)
  const poleGeometry = new THREE.CylinderGeometry(0.035, 0.045, 0.78, 6)
  const headGeometry = new THREE.SphereGeometry(0.1, 10, 8)
  const armGeometry = new THREE.BoxGeometry(0.5, 0.045, 0.045)
  const discGeometry = new THREE.CircleGeometry(1, 48)
  const ringGeometry = new THREE.RingGeometry(0.985, 1, 56)

  const base = new THREE.Mesh(baseGeometry, ghostMaterial)
  base.position.y = 0.06
  const pole = new THREE.Mesh(poleGeometry, ghostMaterial)
  pole.position.y = 0.45
  const head = new THREE.Mesh(headGeometry, ghostMaterial)
  head.position.y = 0.88
  const armA = new THREE.Mesh(armGeometry, ghostMaterial)
  armA.position.y = 0.88
  const armB = new THREE.Mesh(armGeometry, ghostMaterial)
  armB.position.y = 0.88
  armB.rotation.y = Math.PI / 2
  const disc = new THREE.Mesh(discGeometry, discMaterial)
  disc.rotation.x = -Math.PI / 2
  disc.position.y = 0.028
  const ring = new THREE.Mesh(ringGeometry, ringMaterial)
  ring.rotation.x = -Math.PI / 2
  ring.position.y = 0.034

  group.add(base, pole, head, armA, armB, disc, ring)

  let enabled = false
  let pointerInside = false
  let pointerX = 0
  let pointerY = 0
  let pressed = false
  let pressedPointer = -1
  let downX = 0
  let downY = 0
  let downTime = 0
  let maxMove = 0
  let hasPoint = false
  let pointX = 0
  let pointZ = 0
  let radius = 4.2
  let lastHintKey = ''
  let elapsed = 0

  function setPointer(clientX: number, clientY: number): void {
    pointerX = clientX
    pointerY = clientY
  }

  function snap(value: number): number {
    return Math.round(value * 10) / 10
  }

  function evaluate(x: number, z: number, state: GameState | null, layout: FarmLayout): RuleResult {
    if (x < BOUNDS.minX || x > BOUNDS.maxX || z < BOUNDS.minZ || z > BOUNDS.maxZ) {
      return { valid: false, reason: 'วางได้เฉพาะในเขตรั้วสวน' }
    }

    const total = layout.cols * layout.rows
    const minPlotDistance = layout.plotSize / 2 + PLOT_GAP
    for (let i = 0; i < total; i += 1) {
      const col = i % layout.cols
      const row = Math.floor(i / layout.cols)
      const px = layout.originX + (col - (layout.cols - 1) / 2) * layout.spacing
      const pz = layout.originZ + (row - (layout.rows - 1) / 2) * layout.spacing
      if (Math.hypot(x - px, z - pz) < minPlotDistance) {
        return { valid: false, reason: 'ห้ามวางทับแปลงผัก' }
      }
    }

    if (state) {
      for (const sprinkler of state.sprinklers) {
        if (Math.hypot(x - sprinkler.x, z - sprinkler.z) < SPRINKLER_GAP) {
          return { valid: false, reason: 'ชิดสปริงเกอร์ตัวอื่นเกินไป' }
        }
      }
    }

    return { valid: true, reason: 'ตำแหน่งนี้วางได้ — คลิกหรือแตะเพื่อยืนยัน' }
  }

  function emitHint(hint: PlacementHint | null): void {
    const key = hint ? `${hint.valid}|${hint.reason}` : ''
    if (key === lastHintKey) return
    lastHintKey = key
    options.onHint(hint)
  }

  function updateFromPointer(): boolean {
    const layout = options.getLayout()
    if (!layout) {
      hasPoint = false
      group.visible = false
      emitHint(null)
      return false
    }
    const rect = domElement.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return false
    pointer.set(
      ((pointerX - rect.left) / rect.width) * 2 - 1,
      -((pointerY - rect.top) / rect.height) * 2 + 1,
    )
    raycaster.setFromCamera(pointer, camera)
    if (!raycaster.ray.intersectPlane(groundPlane, hitPoint)) {
      hasPoint = false
      group.visible = false
      emitHint({ valid: false, reason: 'ชี้ไปที่พื้นในสวนเพื่อเลือกตำแหน่ง' })
      return false
    }

    hasPoint = true
    pointX = snap(hitPoint.x)
    pointZ = snap(hitPoint.z)
    group.position.set(pointX, 0, pointZ)

    radius =
      Number.isFinite(layout.sprinklerRadius) && layout.sprinklerRadius > 0
        ? layout.sprinklerRadius
        : 4.2
    disc.scale.setScalar(radius)
    ring.scale.setScalar(radius)

    const result = evaluate(pointX, pointZ, options.getState(), layout)
    const color = result.valid ? 0x4ade80 : 0xf87171
    ghostMaterial.color.setHex(color)
    ghostMaterial.emissive.setHex(result.valid ? 0x16a34a : 0xb91c1c)
    discMaterial.color.setHex(color)
    ringMaterial.color.setHex(color)
    emitHint({ valid: result.valid, reason: result.reason })
    return true
  }

  function syncMode(): void {
    const placing = options.isPlacing()
    if (placing === enabled) return
    enabled = placing
    pressed = false
    pressedPointer = -1
    hasPoint = false
    lastHintKey = ''
    group.visible = false
    if (enabled) {
      emitHint({
        valid: false,
        reason: coarsePointer
          ? 'แตะพื้นในสวนเพื่อเลือกตำแหน่ง • กดยกเลิกเพื่อออก'
          : 'เลื่อนเมาส์หรือคลิกพื้นในสวนเพื่อเลือกตำแหน่ง',
      })
      if (pointerInside) updateFromPointer()
    } else {
      emitHint(null)
    }
  }

  function tryPlace(): void {
    if (!enabled || !hasPoint) return
    if (options.isPending()) return
    const layout = options.getLayout()
    const state = options.getState()
    if (!layout) return
    const result = evaluate(pointX, pointZ, state, layout)
    if (!result.valid) {
      options.toast('info', result.reason, '🚧')
      return
    }
    options.act({ type: 'place_sprinkler', x: pointX, z: pointZ })
    options.onCancel()
  }

  function onPointerDown(event: PointerEvent): void {
    if (!enabled) return
    if (event.pointerType === 'mouse' && event.button !== 0) {
      if (event.button === 2) options.onCancel()
      return
    }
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
    if (enabled) updateFromPointer()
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
    updateFromPointer()
    tryPlace()
  }

  function onPointerCancel(): void {
    pressed = false
    pressedPointer = -1
  }

  function onPointerEnter(event: PointerEvent): void {
    pointerInside = true
    setPointer(event.clientX, event.clientY)
  }

  function onPointerLeave(): void {
    if (pressed) return
    pointerInside = false
  }

  function onContextMenu(event: MouseEvent): void {
    if (!enabled) return
    event.preventDefault()
    options.onCancel()
  }

  function onKeyDown(event: KeyboardEvent): void {
    if (!enabled) return
    if (event.key === 'Escape') {
      event.preventDefault()
      options.onCancel()
    }
  }

  domElement.addEventListener('pointerdown', onPointerDown)
  domElement.addEventListener('pointermove', onPointerMove)
  domElement.addEventListener('pointerup', onPointerUp)
  domElement.addEventListener('pointercancel', onPointerCancel)
  domElement.addEventListener('pointerenter', onPointerEnter)
  domElement.addEventListener('pointerleave', onPointerLeave)
  domElement.addEventListener('contextmenu', onContextMenu)
  window.addEventListener('keydown', onKeyDown)

  return {
    update(dt) {
      elapsed += dt
      syncMode()
      if (!enabled) return
      if (pointerInside) updateFromPointer()
      group.visible = hasPoint
      if (hasPoint) {
        const pulse = 0.92 + Math.sin(elapsed * 4) * 0.06
        discMaterial.opacity = 0.12 + Math.sin(elapsed * 3.4) * 0.04
        ringMaterial.opacity = 0.7 + Math.sin(elapsed * 4.2) * 0.16
        ring.scale.setScalar(radius * pulse)
      }
    },

    dispose() {
      enabled = false
      group.visible = false
      options.onHint(null)
      group.removeFromParent()
      domElement.removeEventListener('pointerdown', onPointerDown)
      domElement.removeEventListener('pointermove', onPointerMove)
      domElement.removeEventListener('pointerup', onPointerUp)
      domElement.removeEventListener('pointercancel', onPointerCancel)
      domElement.removeEventListener('pointerenter', onPointerEnter)
      domElement.removeEventListener('pointerleave', onPointerLeave)
      domElement.removeEventListener('contextmenu', onContextMenu)
      window.removeEventListener('keydown', onKeyDown)
      baseGeometry.dispose()
      poleGeometry.dispose()
      headGeometry.dispose()
      armGeometry.dispose()
      discGeometry.dispose()
      ringGeometry.dispose()
      ghostMaterial.dispose()
      discMaterial.dispose()
      ringMaterial.dispose()
    },
  }
}
