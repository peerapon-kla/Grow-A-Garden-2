// องค์ประกอบ 3D ของแผงร้านในตลาด
// - วงแหวนไฮไลต์บนพื้นหน้าแผง + โคมไฟที่สว่างขึ้นเมื่อผู้เล่นอยู่ใกล้
// - กล่องโปร่งใสสำหรับ raycast ให้คลิก/แตะแผงได้
// - ป้ายชื่อร้านเป็นข้อมูลให้ Scene3D ฉายเป็น DOM overlay (ไม่ใช้ sprite)

import * as THREE from 'three'
import { MARKET_STALLS, type StallSpec, type StallKind } from './layout'
import { STATION_INFO, type StationId } from '../stationMeta'

/** ระยะจากกลางแผงถึงจุดยืนหน้าแผง (เมตร) */
const FRONT_OFFSET = 1.95
/** ระยะเอื้อมจากจุดยืนหน้าแผงถึงผู้เล่น (เมตร) */
export const STATION_REACH = 3.6
/** ความสูงของป้ายชื่อร้านเหนือพื้น (เมตร) */
const LABEL_HEIGHT = 3.05

export interface StationLabel {
  id: StationId
  label: string
  icon: string
  x: number
  y: number
  z: number
}

export interface NearestStation {
  spec: StallSpec
  /** ระยะจากผู้เล่นถึงจุดยืนหน้าแผง */
  distance: number
  frontX: number
  frontZ: number
}

export interface Stations {
  labels: StationLabel[]
  /** แผงที่ผู้เล่นอยู่ใกล้ที่สุดภายใน reach (null = ไม่มี) */
  nearest(player: { x: number; z: number }, reach?: number): NearestStation | null
  /** เปิด/ปิดไฮไลต์ของแผง (null = ปิดทั้งหมด) */
  setHighlight(id: StationId | null): void
  /** mesh สำหรับ raycast ของ interaction */
  getHitMeshes(): THREE.Object3D[]
  /** จุดยืนหน้าแผง (ใช้ตรวจระยะ/QA) */
  frontPoint(id: StationId): { x: number; z: number } | null
  update(dt: number): void
  dispose(): void
}

interface StationRecord {
  spec: StallSpec
  frontX: number
  frontZ: number
  ring: THREE.Mesh
  ringMaterial: THREE.MeshBasicMaterial
  lanternGlow: THREE.MeshStandardMaterial
  lanternY: number
}

function isStationId(id: StallKind): id is StationId {
  return id in STATION_INFO
}

export function createStations(
  scene: THREE.Scene,
  stalls: StallSpec[] = MARKET_STALLS,
): Stations {
  const group = new THREE.Group()
  group.name = 'market-stations'
  scene.add(group)

  const records = new Map<StationId, StationRecord>()
  const hitMeshes: THREE.Object3D[] = []
  const labels: StationLabel[] = []
  const disposables: { dispose(): void }[] = []

  const ringGeometry = new THREE.RingGeometry(0.56, 0.82, 40)
  const poleGeometry = new THREE.CylinderGeometry(0.035, 0.045, 1.18, 6)
  const glowGeometry = new THREE.SphereGeometry(0.11, 10, 8)
  const hitGeometry = new THREE.BoxGeometry(4.4, 2.6, 2.4)
  disposables.push(ringGeometry, poleGeometry, glowGeometry, hitGeometry)

  const lanternMetal = new THREE.MeshStandardMaterial({
    color: 0x3f4a3a,
    roughness: 0.7,
    metalness: 0.25,
  })
  const hitMaterial = new THREE.MeshBasicMaterial({
    transparent: true,
    opacity: 0,
    depthWrite: false,
  })
  disposables.push(lanternMetal, hitMaterial)

  const highlightLight = new THREE.PointLight(0xffd166, 0, 8, 1.8)
  highlightLight.name = 'station-highlight-light'
  group.add(highlightLight)

  for (const spec of stalls) {
    if (!isStationId(spec.id)) continue
    const info = STATION_INFO[spec.id]
    const frontX = spec.x + Math.sin(spec.yaw) * FRONT_OFFSET
    const frontZ = spec.z + Math.cos(spec.yaw) * FRONT_OFFSET

    // วงแหวนบอกจุดยืนหน้าแผง
    const ringMaterial = new THREE.MeshBasicMaterial({
      color: 0xfde047,
      transparent: true,
      opacity: 0,
      depthWrite: false,
      side: THREE.DoubleSide,
    })
    disposables.push(ringMaterial)
    const ring = new THREE.Mesh(ringGeometry, ringMaterial)
    ring.name = `station-ring-${spec.id}`
    ring.rotation.x = -Math.PI / 2
    ring.position.set(frontX, 0.035, frontZ)
    ring.renderOrder = 3
    group.add(ring)

    // โคมไฟเล็กหน้าแผง — สว่างขึ้นเมื่อผู้เล่นอยู่ใกล้
    const lanternGroup = new THREE.Group()
    lanternGroup.position.set(frontX, 0, frontZ)
    const pole = new THREE.Mesh(poleGeometry, lanternMetal)
    pole.position.y = 0.59
    pole.castShadow = false
    pole.receiveShadow = false
    lanternGroup.add(pole)

    const lanternGlow = new THREE.MeshStandardMaterial({
      color: 0xffe08a,
      emissive: 0xffb703,
      emissiveIntensity: 0.35,
      roughness: 0.4,
    })
    const glow = new THREE.Mesh(glowGeometry, lanternGlow)
    glow.position.y = 1.24
    glow.castShadow = false
    glow.receiveShadow = false
    lanternGroup.add(glow)
    group.add(lanternGroup)
    disposables.push(lanternGlow)

    // กล่องโปร่งใสสำหรับ raycast (ไม่เรนเดอร์ แต่ยังชนกับ ray ได้)
    const hitMesh = new THREE.Mesh(hitGeometry, hitMaterial)
    hitMesh.name = `station-hit-${spec.id}`
    hitMesh.position.set(
      spec.x + Math.sin(spec.yaw) * 2.05,
      1.3,
      spec.z + Math.cos(spec.yaw) * 2.05,
    )
    hitMesh.rotation.y = spec.yaw
    hitMesh.userData.stationId = spec.id
    hitMesh.castShadow = false
    hitMesh.receiveShadow = false
    group.add(hitMesh)
    hitMeshes.push(hitMesh)

    labels.push({
      id: spec.id,
      label: info.label,
      icon: info.icon,
      x: spec.x,
      y: LABEL_HEIGHT,
      z: spec.z,
    })

    records.set(spec.id, {
      spec,
      frontX,
      frontZ,
      ring,
      ringMaterial,
      lanternGlow,
      lanternY: 1.24,
    })
  }

  let activeId: StationId | null = null
  let elapsed = 0

  const stations: Stations = {
    labels,

    nearest(player, reach = STATION_REACH) {
      let best: NearestStation | null = null
      for (const record of records.values()) {
        const distance = Math.hypot(record.frontX - player.x, record.frontZ - player.z)
        if (distance > reach) continue
        if (!best || distance < best.distance) {
          best = { spec: record.spec, distance, frontX: record.frontX, frontZ: record.frontZ }
        }
      }
      return best
    },

    setHighlight(id) {
      if (activeId === id) return
      activeId = id
      for (const [stationId, record] of records) {
        const active = stationId === id
        record.ringMaterial.color.setHex(active ? 0xfde047 : 0xffffff)
        record.ringMaterial.opacity = active ? 0.72 : 0
        record.ring.scale.setScalar(1)
        record.lanternGlow.emissiveIntensity = active ? 1.8 : 0.35
        if (active) {
          highlightLight.position.set(record.frontX, record.lanternY + 0.25, record.frontZ)
        }
      }
      highlightLight.intensity = id ? 1.15 : 0
    },

    getHitMeshes() {
      return hitMeshes
    },

    frontPoint(id) {
      const record = records.get(id)
      return record ? { x: record.frontX, z: record.frontZ } : null
    },

    update(dt) {
      elapsed += dt
      if (!activeId) return
      const record = records.get(activeId)
      if (!record) return
      const pulse = 1 + Math.sin(elapsed * 3.4) * 0.045
      record.ring.scale.setScalar(pulse)
      record.ringMaterial.opacity = 0.62 + Math.sin(elapsed * 4.2) * 0.14
      record.lanternGlow.emissiveIntensity = 1.55 + Math.sin(elapsed * 5) * 0.3
      highlightLight.intensity = 1.05 + Math.sin(elapsed * 4.2) * 0.18
    },

    dispose() {
      group.removeFromParent()
      for (const item of disposables) item.dispose()
      records.clear()
      hitMeshes.length = 0
      labels.length = 0
    },
  }

  return stations
}
