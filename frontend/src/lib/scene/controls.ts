// จัดการ input + กล้อง third-person แบบ orbit รอบตัวละคร
// - WASD / ลูกศร เดินสัมพัทธ์กับกล้อง
// - แป้นเว้นวรรคหรือปุ่มบนจอสำหรับกระโดด
// - ลากเมาส์/นิ้วเพื่อหมุนกล้อง, wheel เพื่อซูม
// - joystick มือถือ (pointer/touch) สำหรับเดิน

import * as THREE from 'three'
import { resolveMovement, type AABB, type WorldBounds } from './collision'
import { PLAYER_RADIUS, PLAYER_SPEED, SPAWN_POINT, WORLD_BOUNDS } from './layout'
import type { PlayerAvatar } from './player'

export interface ControlsOptions {
  camera: THREE.PerspectiveCamera
  domElement: HTMLElement
  avatar: PlayerAvatar
  colliders: readonly AABB[]
  bounds?: WorldBounds
  joystickElement?: HTMLElement | null
  joystickKnob?: HTMLElement | null
}

export interface Controls {
  update(dt: number): void
  jump(): void
  setEnabled(enabled: boolean): void
  isEnabled(): boolean
  /** ทิศทางเดินล่าสุดในพิกัดโลก (เช่น ใช้ตอนเลือกเครื่องมือ/แสดงท่าทาง) */
  getMoveDirection(): { x: number; z: number }
  dispose(): void
}

const MOVE_CODES = new Set([
  'KeyW',
  'KeyA',
  'KeyS',
  'KeyD',
  'ArrowUp',
  'ArrowLeft',
  'ArrowDown',
  'ArrowRight',
])

const MIN_PITCH = 0.1
const MAX_PITCH = 1.25
const MIN_DISTANCE = 4.2
const MAX_DISTANCE = 15
const LOOK_SPEED = 0.005
const ZOOM_SPEED = 0.0014
const JOYSTICK_RADIUS = 36
const JUMP_SPEED = 4.4
const GRAVITY = 16

function clamp(value: number, min: number, max: number): number {
  return value < min ? min : value > max ? max : value
}

function shortestAngle(from: number, to: number): number {
  let delta = (to - from) % (Math.PI * 2)
  if (delta > Math.PI) delta -= Math.PI * 2
  if (delta < -Math.PI) delta += Math.PI * 2
  return delta
}

function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable
}

export function createControls(options: ControlsOptions): Controls {
  const { camera, domElement, avatar } = options
  const colliders = options.colliders
  const bounds = options.bounds ?? WORLD_BOUNDS
  const joystickElement = options.joystickElement ?? null
  const joystickKnob = options.joystickKnob ?? null

  let enabled = true
  let yaw = 0
  let pitch = 0.29
  let distance = 8.6
  let targetHeading = avatar.group.rotation.y
  let dragPointer = -1
  let joyPointer = -1
  let joyX = 0
  let joyZ = 0
  let joyCenterX = 0
  let joyCenterY = 0
  let lastPointerX = 0
  let lastPointerY = 0
  let moveX = 0
  let moveZ = 0
  let verticalSpeed = 0
  let pointerNavigation = false

  const keys = new Set<string>()
  const cameraTarget = new THREE.Vector3(
    avatar.group.position.x,
    1.3,
    avatar.group.position.z,
  )
  const desiredTarget = new THREE.Vector3()
  const offset = new THREE.Vector3()
  const forward = new THREE.Vector2()
  const right = new THREE.Vector2()

  avatar.group.rotation.y = SPAWN_POINT.heading
  targetHeading = SPAWN_POINT.heading

  function applyCamera(): void {
    const cosPitch = Math.cos(pitch)
    offset.set(
      Math.sin(yaw) * cosPitch * distance,
      Math.sin(pitch) * distance,
      Math.cos(yaw) * cosPitch * distance,
    )
    camera.position.copy(cameraTarget).add(offset)
    if (camera.position.y < 0.7) camera.position.y = 0.7
    camera.lookAt(cameraTarget)
  }

  // ตั้งกล้องครั้งแรกให้อยู่หลังผู้เล่นทันที (ไม่ต้องรอ lerp)
  applyCamera()

  function clearInputs(): void {
    keys.clear()
    joyX = 0
    joyZ = 0
    moveX = 0
    moveZ = 0
    if (joystickKnob) joystickKnob.style.transform = ''
    if (joystickElement && joyPointer !== -1) {
      try {
        joystickElement.releasePointerCapture(joyPointer)
      } catch {
        // pointer อาจถูกปล่อยไปแล้ว
      }
    }
    joyPointer = -1
    if (dragPointer !== -1) {
      try {
        domElement.releasePointerCapture(dragPointer)
      } catch {
        // pointer อาจถูกปล่อยไปแล้ว
      }
    }
    dragPointer = -1
  }

  function jump(): void {
    if (enabled && verticalSpeed === 0 && avatar.group.position.y === 0) {
      verticalSpeed = JUMP_SPEED
    }
  }

  function onWindowPointerDown(): void {
    pointerNavigation = true
  }

  function onKeyDown(event: KeyboardEvent): void {
    if (event.code === 'Tab') pointerNavigation = false
    if (!enabled) return
    if (event.metaKey || event.ctrlKey || event.altKey) return
    if (isTypingTarget(event.target)) return
    if (event.code === 'Space') {
      const target = event.target
      // ให้แป้นเว้นวรรคกดปุ่มที่กำลังเลือกด้วยคีย์บอร์ดได้ตามปกติ
      if (!pointerNavigation && target instanceof HTMLElement && target.matches(':focus-visible')) return
      event.preventDefault()
      if (!event.repeat) jump()
      return
    }
    if (!MOVE_CODES.has(event.code)) return
    keys.add(event.code)
    event.preventDefault()
  }

  function onKeyUp(event: KeyboardEvent): void {
    if (MOVE_CODES.has(event.code)) {
      keys.delete(event.code)
      if (enabled) event.preventDefault()
    }
  }

  function onWindowBlur(): void {
    keys.clear()
  }

  function onPointerDown(event: PointerEvent): void {
    if (!enabled) return
    if (event.pointerType === 'mouse' && event.button !== 0) return
    if (dragPointer !== -1) return
    dragPointer = event.pointerId
    lastPointerX = event.clientX
    lastPointerY = event.clientY
    try {
      domElement.setPointerCapture(event.pointerId)
    } catch {
      // บางเบราว์เซอร์ไม่อนุญาตให้ capture — ยังลากได้ปกติ
    }
  }

  function onPointerMove(event: PointerEvent): void {
    if (event.pointerId !== dragPointer) return
    const dx = event.clientX - lastPointerX
    const dy = event.clientY - lastPointerY
    lastPointerX = event.clientX
    lastPointerY = event.clientY
    yaw -= dx * LOOK_SPEED
    pitch = clamp(pitch + dy * LOOK_SPEED * 0.8, MIN_PITCH, MAX_PITCH)
  }

  function endDrag(event: PointerEvent): void {
    if (event.pointerId !== dragPointer) return
    try {
      domElement.releasePointerCapture(event.pointerId)
    } catch {
      // ไม่เป็นไรถ้า pointer ถูกปล่อยไปแล้ว
    }
    dragPointer = -1
  }

  function onWheel(event: WheelEvent): void {
    if (!enabled) return
    event.preventDefault()
    distance = clamp(distance * Math.exp(event.deltaY * ZOOM_SPEED), MIN_DISTANCE, MAX_DISTANCE)
  }

  // ---------- joystick มือถือ ----------
  function updateJoystick(clientX: number, clientY: number): void {
    let dx = clientX - joyCenterX
    let dy = clientY - joyCenterY
    const length = Math.hypot(dx, dy)
    if (length > JOYSTICK_RADIUS) {
      dx = (dx / length) * JOYSTICK_RADIUS
      dy = (dy / length) * JOYSTICK_RADIUS
    }
    joyX = dx / JOYSTICK_RADIUS
    joyZ = -dy / JOYSTICK_RADIUS
    if (joystickKnob) {
      joystickKnob.style.transform = `translate(${dx.toFixed(1)}px, ${dy.toFixed(1)}px)`
    }
  }

  function onJoyDown(event: PointerEvent): void {
    if (!enabled || joyPointer !== -1) return
    event.preventDefault()
    event.stopPropagation()
    if (!joystickElement) return
    const rect = joystickElement.getBoundingClientRect()
    joyCenterX = rect.left + rect.width / 2
    joyCenterY = rect.top + rect.height / 2
    joyPointer = event.pointerId
    try {
      joystickElement.setPointerCapture(event.pointerId)
    } catch {
      // ยังลากได้แม้ capture ไม่สำเร็จ
    }
    updateJoystick(event.clientX, event.clientY)
  }

  function onJoyMove(event: PointerEvent): void {
    if (event.pointerId !== joyPointer) return
    event.preventDefault()
    updateJoystick(event.clientX, event.clientY)
  }

  function onJoyEnd(event: PointerEvent): void {
    if (event.pointerId !== joyPointer) return
    try {
      joystickElement?.releasePointerCapture(event.pointerId)
    } catch {
      // ไม่เป็นไรถ้า pointer ถูกปล่อยไปแล้ว
    }
    joyPointer = -1
    joyX = 0
    joyZ = 0
    if (joystickKnob) joystickKnob.style.transform = ''
  }

  window.addEventListener('keydown', onKeyDown)
  window.addEventListener('keyup', onKeyUp)
  window.addEventListener('blur', onWindowBlur)
  window.addEventListener('pointerdown', onWindowPointerDown, true)
  domElement.addEventListener('pointerdown', onPointerDown)
  domElement.addEventListener('pointermove', onPointerMove)
  domElement.addEventListener('pointerup', endDrag)
  domElement.addEventListener('pointercancel', endDrag)
  domElement.addEventListener('lostpointercapture', endDrag)
  domElement.addEventListener('wheel', onWheel, { passive: false })
  if (joystickElement) {
    joystickElement.addEventListener('pointerdown', onJoyDown)
    joystickElement.addEventListener('pointermove', onJoyMove)
    joystickElement.addEventListener('pointerup', onJoyEnd)
    joystickElement.addEventListener('pointercancel', onJoyEnd)
    joystickElement.addEventListener('lostpointercapture', onJoyEnd)
  }

  function readMove(): number {
    let inputX = 0
    let inputZ = 0
    if (!enabled) {
      moveX = 0
      moveZ = 0
      return 0
    }

    if (keys.has('KeyD') || keys.has('ArrowRight')) inputX += 1
    if (keys.has('KeyA') || keys.has('ArrowLeft')) inputX -= 1
    if (keys.has('KeyW') || keys.has('ArrowUp')) inputZ += 1
    if (keys.has('KeyS') || keys.has('ArrowDown')) inputZ -= 1

    inputX += joyX
    inputZ += joyZ

    const magnitude = Math.hypot(inputX, inputZ)
    if (magnitude < 0.05) {
      moveX = 0
      moveZ = 0
      return 0
    }

    const normalizedX = inputX / Math.max(1, magnitude)
    const normalizedZ = inputZ / Math.max(1, magnitude)

    // แปลง input (หน้า/ขวา) เป็นทิศทางบนโลกตามมุมกล้อง
    forward.set(-Math.sin(yaw), -Math.cos(yaw))
    right.set(Math.cos(yaw), -Math.sin(yaw))
    moveX = right.x * normalizedX + forward.x * normalizedZ
    moveZ = right.y * normalizedX + forward.y * normalizedZ

    const worldMagnitude = Math.hypot(moveX, moveZ)
    if (worldMagnitude > 0) {
      moveX /= worldMagnitude
      moveZ /= worldMagnitude
    }
    return Math.min(1, magnitude)
  }

  return {
    update(dt) {
      const magnitude = readMove()
      const avatarPosition = avatar.group.position

      if (enabled && magnitude > 0) {
        const step = PLAYER_SPEED * magnitude * dt
        const next = resolveMovement(
          avatarPosition.x,
          avatarPosition.z,
          moveX * step,
          moveZ * step,
          PLAYER_RADIUS,
          colliders,
          bounds,
        )
        avatarPosition.x = next.x
        avatarPosition.z = next.z
        targetHeading = Math.atan2(moveX, moveZ)
      }

      if (verticalSpeed !== 0 || avatarPosition.y > 0) {
        avatarPosition.y = Math.max(0, avatarPosition.y + (verticalSpeed - 0.5 * GRAVITY * dt) * dt)
        verticalSpeed = avatarPosition.y > 0 ? verticalSpeed - GRAVITY * dt : 0
      }

      // หันตัวละครไปทางเดินแบบนุ่มนวล
      const turn = shortestAngle(avatar.group.rotation.y, targetHeading)
      avatar.group.rotation.y += turn * (1 - Math.exp(-dt * 14))

      avatar.update(dt, enabled ? magnitude * PLAYER_SPEED : 0)

      desiredTarget.set(avatarPosition.x, 1.3 + avatarPosition.y * 0.5, avatarPosition.z)
      cameraTarget.lerp(desiredTarget, 1 - Math.exp(-dt * 10))
      applyCamera()
    },

    jump,

    setEnabled(value) {
      if (enabled === value) return
      enabled = value
      clearInputs()
    },

    isEnabled() {
      return enabled
    },

    getMoveDirection() {
      return { x: moveX, z: moveZ }
    },

    dispose() {
      enabled = false
      clearInputs()
      window.removeEventListener('keydown', onKeyDown)
      window.removeEventListener('keyup', onKeyUp)
      window.removeEventListener('blur', onWindowBlur)
      window.removeEventListener('pointerdown', onWindowPointerDown, true)
      domElement.removeEventListener('pointerdown', onPointerDown)
      domElement.removeEventListener('pointermove', onPointerMove)
      domElement.removeEventListener('pointerup', endDrag)
      domElement.removeEventListener('pointercancel', endDrag)
      domElement.removeEventListener('lostpointercapture', endDrag)
      domElement.removeEventListener('wheel', onWheel)
      if (joystickElement) {
        joystickElement.removeEventListener('pointerdown', onJoyDown)
        joystickElement.removeEventListener('pointermove', onJoyMove)
        joystickElement.removeEventListener('pointerup', onJoyEnd)
        joystickElement.removeEventListener('pointercancel', onJoyEnd)
        joystickElement.removeEventListener('lostpointercapture', onJoyEnd)
      }
    },
  }
}
