// แปลงผัก 3D ทั้งลาน (6×5) + พืชตาม stage + สปริงเกอร์
// - ตำแหน่งแปลงใช้สูตรเดียวกับ backend (plotCenter)
// - อัปเดตแบบ diff: เก็บ map index -> plot object แล้วสลับ material/visibility
//   rebuilt เฉพาะก้อนพืชของแปลงที่ชนิด/stage/กลายพันธุ์เปลี่ยน
// - geometry/material/texture ทั้งหมดแชร์กันในฟาร์มและถูก dispose ตอน unmount

import * as THREE from 'three'
import type { FarmLayout, GameState, Plant, Plot } from '../types'
import {
  PLOT_COLS,
  PLOT_ORIGIN_X,
  PLOT_ORIGIN_Z,
  PLOT_ROWS,
  PLOT_SIZE,
  PLOT_SPACING,
  SPRINKLER_RADIUS,
} from './layout'

export interface PlotSnapshot {
  index: number
  x: number
  z: number
  locked: boolean
  plantId: string
  stage: number
  watered: boolean
  mutation: string
  hasCrop: boolean
}

export interface Farm {
  group: THREE.Group
  /** อัปเดตจาก state ล่าสุด (เรียกทุกครั้งที่ poll ได้) */
  update(state: GameState, plants: ReadonlyMap<string, Plant>, layout: FarmLayout | null): void
  /** อนิเมชันรายเฟรม (ใบแกว่ง/น้ำพุ่ง/วงไฮไลต์) + ซ่อน sprite ที่อยู่ไกล */
  tick(dt: number, viewer?: { x: number; z: number }): void
  /** mesh ฐานแปลงทั้งหมดสำหรับ raycast */
  getPlotMeshes(): THREE.Object3D[]
  setHighlight(index: number, reachable: boolean): void
  clearHighlight(): void
  plotCenter(index: number): { x: number; z: number }
  snapshot(): PlotSnapshot[]
  dispose(): void
}

/** ผังสำรองกรณี bootstrap ยังไม่มา — ต้องตรงกับ backend */
export const DEFAULT_FARM_LAYOUT: FarmLayout = {
  cols: PLOT_COLS,
  rows: PLOT_ROWS,
  spacing: PLOT_SPACING,
  plotSize: PLOT_SIZE,
  originX: PLOT_ORIGIN_X,
  originZ: PLOT_ORIGIN_Z,
  sprinklerRadius: SPRINKLER_RADIUS,
}

function isFiniteNumber(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

/** ตรวจ/เติมผังให้ปลอดภัยก่อนใช้คำนวณ */
export function resolveFarmLayout(layout: FarmLayout | null | undefined): FarmLayout {
  if (!layout) return DEFAULT_FARM_LAYOUT
  if (
    !Number.isInteger(layout.cols) ||
    !Number.isInteger(layout.rows) ||
    layout.cols < 1 ||
    layout.rows < 1 ||
    !isFiniteNumber(layout.spacing) ||
    layout.spacing <= 0 ||
    !isFiniteNumber(layout.plotSize) ||
    layout.plotSize <= 0
  ) {
    return DEFAULT_FARM_LAYOUT
  }
  return {
    cols: layout.cols,
    rows: layout.rows,
    spacing: layout.spacing,
    plotSize: layout.plotSize,
    originX: isFiniteNumber(layout.originX) ? layout.originX : 0,
    originZ: isFiniteNumber(layout.originZ) ? layout.originZ : 0,
    sprinklerRadius: isFiniteNumber(layout.sprinklerRadius) && layout.sprinklerRadius > 0
      ? layout.sprinklerRadius
      : SPRINKLER_RADIUS,
  }
}

/** ตำแหน่งกลางแปลง index (สูตรเดียวกับ backend plotCenter) */
export function farmPlotCenter(index: number, layout: FarmLayout): { x: number; z: number } {
  const col = index % layout.cols
  const row = Math.floor(index / layout.cols)
  return {
    x: layout.originX + (col - (layout.cols - 1) / 2) * layout.spacing,
    z: layout.originZ + (row - (layout.rows - 1) / 2) * layout.spacing,
  }
}

// ---------- สีประจำพืช (deterministic จาก id) ----------

const LEAF_GREENS = [0x4caf50, 0x66bb6a, 0x43a047, 0x7cb342, 0x2e7d32, 0x5fae4a]
const STEM_GREENS = [0x3f8f3a, 0x4f9e3f, 0x357a32]
const FRUIT_COLORS = [0xe74c3c, 0xf39c12, 0x9b59b6, 0xe91e63, 0xf1c40f, 0xef7d22]
const ROOT_COLORS = [0xff8a65, 0xfdd835, 0xd7a86e, 0xef6c00, 0xf5b7a0]
const FLOWER_COLORS = [0xf06292, 0xffb74d, 0xba68c8, 0xffd54f, 0xf44336, 0x81d4fa, 0xffffff]
const GOLD = 0xf6c453
const SOIL_DRY = 0x8a5a2b
const SOIL_WET = 0x57371b
const SOIL_MOUND = 0x6b4423
const GRASS_LOCKED = 0x6faa44
const WOOD = 0x9a6735
const WOOD_LIGHT = 0xc79a5d

function hashString(value: string): number {
  let hash = 2166136261
  for (let i = 0; i < value.length; i += 1) {
    hash ^= value.charCodeAt(i)
    hash = Math.imul(hash, 16777619)
  }
  return hash >>> 0
}

function pickColor(palette: readonly number[], seed: number, offset = 0): number {
  return palette[(seed + offset) % palette.length]
}

type CropKind = 'leaf' | 'fruit' | 'root' | 'flower' | 'vine'

function cropKindOf(plant: Plant): CropKind {
  if (plant.type === 'flower' || plant.group === 'ไม้ดอก') return 'flower'
  if (plant.type === 'vine' || plant.group === 'ไม้เลื้อย') return 'vine'
  if (plant.group === 'ผักหัว') return 'root'
  if (plant.group === 'ผักผล') return 'fruit'
  return 'leaf'
}

interface SwayItem {
  object: THREE.Object3D
  baseY: number
  baseRotZ: number
  phase: number
  amount: number
}

interface SparkleItem {
  object: THREE.Object3D
  baseY: number
  phase: number
}

interface CropBuild {
  sway: SwayItem[]
  sparkles: SparkleItem[]
}

interface PlotRecord {
  index: number
  root: THREE.Group
  base: THREE.Mesh
  crop: THREE.Group
  cropKey: string
  marker: THREE.Sprite | null
  markerEmoji: string
  /** true = ควรแสดง sprite (ยังต้องผ่านการตัดระยะไกลอีกชั้น) */
  markerWanted: boolean
  droplets: THREE.Group
  sway: SwayItem[]
  sparkles: SparkleItem[]
  locked: boolean
  watered: boolean
}

interface SignPart {
  mesh: THREE.InstancedMesh
  x: number
  y: number
  z: number
  sx: number
  sy: number
  sz: number
  rx: number
}

interface SprinklerRecord {
  id: string
  root: THREE.Group
  head: THREE.Group
  spray: THREE.Group
  active: boolean
}

interface AddOptions {
  x?: number
  y?: number
  z?: number
  sx?: number
  sy?: number
  sz?: number
  rx?: number
  ry?: number
  rz?: number
  cast?: boolean
  receive?: boolean
}

function makeEmojiTexture(emoji: string): THREE.CanvasTexture {
  const size = 128
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const context = canvas.getContext('2d')
  if (context) {
    context.clearRect(0, 0, size, size)
    context.textAlign = 'center'
    context.textBaseline = 'middle'
    context.font = '92px "Apple Color Emoji", "Segoe UI Emoji", "Noto Color Emoji", sans-serif'
    context.fillText(emoji, size / 2, size / 2 + 4)
  }
  const texture = new THREE.CanvasTexture(canvas)
  texture.colorSpace = THREE.SRGBColorSpace
  texture.minFilter = THREE.LinearFilter
  texture.magFilter = THREE.LinearFilter
  texture.generateMipmaps = false
  return texture
}

function sameBeds(a: FarmLayout, b: FarmLayout): boolean {
  return (
    a.cols === b.cols &&
    a.rows === b.rows &&
    a.spacing === b.spacing &&
    a.plotSize === b.plotSize &&
    a.originX === b.originX &&
    a.originZ === b.originZ
  )
}

export function createFarm(): Farm {
  const group = new THREE.Group()
  group.name = 'farm'

  const beds = new THREE.Group()
  beds.name = 'farm-beds'
  const sprinklerGroup = new THREE.Group()
  sprinklerGroup.name = 'farm-sprinklers'
  group.add(beds, sprinklerGroup)

  // ---------- resource ที่แชร์ทั้งฟาร์ม (dispose ครั้งเดียวตอน unmount) ----------
  const geometries = new Set<THREE.BufferGeometry>()
  const materials = new Set<THREE.Material>()
  const textures = new Set<THREE.Texture>()

  function ownGeometry<T extends THREE.BufferGeometry>(geometry: T): T {
    geometries.add(geometry)
    return geometry
  }

  function ownMaterial<T extends THREE.Material>(material: T): T {
    materials.add(material)
    return material
  }

  const boxGeometry = ownGeometry(new THREE.BoxGeometry(1, 1, 1))
  const cylinderGeometry = ownGeometry(new THREE.CylinderGeometry(1, 1, 1, 10))
  const sphereGeometry = ownGeometry(new THREE.SphereGeometry(1, 12, 10))
  const icoGeometry = ownGeometry(new THREE.IcosahedronGeometry(1, 0))
  const coneGeometry = ownGeometry(new THREE.ConeGeometry(1, 1, 7))
  const octaGeometry = ownGeometry(new THREE.OctahedronGeometry(1, 0))
  const ringGeometry = ownGeometry(new THREE.RingGeometry(0.84, 1, 42))
  const discGeometry = ownGeometry(new THREE.CircleGeometry(1, 24))

  const matteCache = new Map<number, THREE.MeshStandardMaterial>()

  function matte(color: number): THREE.MeshStandardMaterial {
    const cached = matteCache.get(color)
    if (cached) return cached
    const material = ownMaterial(
      new THREE.MeshStandardMaterial({ color, roughness: 0.92, metalness: 0 }),
    )
    matteCache.set(color, material)
    return material
  }

  const goldMaterial = ownMaterial(
    new THREE.MeshStandardMaterial({
      color: GOLD,
      emissive: 0xffb703,
      emissiveIntensity: 0.55,
      metalness: 0.55,
      roughness: 0.32,
    }),
  )

  const grassMaterial = matte(GRASS_LOCKED)
  const woodMaterial = matte(WOOD)
  const woodLightMaterial = matte(WOOD_LIGHT)
  const soilDryMaterial = matte(SOIL_DRY)
  const soilWetMaterial = matte(SOIL_WET)
  const soilMoundMaterial = matte(SOIL_MOUND)

  const dropletMaterial = ownMaterial(
    new THREE.MeshStandardMaterial({
      color: 0x8fd8ff,
      emissive: 0x38bdf8,
      emissiveIntensity: 0.3,
      transparent: true,
      opacity: 0.86,
      roughness: 0.25,
      metalness: 0.1,
    }),
  )
  const sprayMaterial = ownMaterial(
    new THREE.MeshBasicMaterial({
      color: 0xa5e9ff,
      transparent: true,
      opacity: 0.3,
      depthWrite: false,
      side: THREE.DoubleSide,
    }),
  )
  const sprinklerMetalMaterial = ownMaterial(
    new THREE.MeshStandardMaterial({ color: 0x6d7a84, roughness: 0.45, metalness: 0.55 }),
  )
  const sprinklerPipeMaterial = ownMaterial(
    new THREE.MeshStandardMaterial({ color: 0x8b6b4a, roughness: 0.7, metalness: 0.15 }),
  )
  const highlightMaterial = ownMaterial(
    new THREE.MeshBasicMaterial({
      color: 0xbbf7d0,
      transparent: true,
      opacity: 0.7,
      depthWrite: false,
      side: THREE.DoubleSide,
    }),
  )

  const emojiTextures = new Map<string, THREE.CanvasTexture>()
  const emojiMaterials = new Map<string, THREE.SpriteMaterial>()

  function emojiMaterial(emoji: string): THREE.SpriteMaterial {
    const cached = emojiMaterials.get(emoji)
    if (cached) return cached
    let texture = emojiTextures.get(emoji)
    if (!texture) {
      texture = makeEmojiTexture(emoji)
      emojiTextures.set(emoji, texture)
      textures.add(texture)
    }
    const material = ownMaterial(
      new THREE.SpriteMaterial({ map: texture, transparent: true, depthWrite: false }),
    )
    emojiMaterials.set(emoji, material)
    return material
  }

  function add(
    parent: THREE.Object3D,
    geometry: THREE.BufferGeometry,
    material: THREE.Material,
    options: AddOptions = {},
  ): THREE.Mesh {
    const mesh = new THREE.Mesh(geometry, material)
    mesh.position.set(options.x ?? 0, options.y ?? 0, options.z ?? 0)
    mesh.scale.set(options.sx ?? 1, options.sy ?? 1, options.sz ?? 1)
    mesh.rotation.set(options.rx ?? 0, options.ry ?? 0, options.rz ?? 0)
    mesh.castShadow = options.cast ?? true
    mesh.receiveShadow = options.receive ?? false
    parent.add(mesh)
    return mesh
  }

  // ---------- วงไฮไลต์ ----------
  const highlight = new THREE.Mesh(ringGeometry, highlightMaterial)
  highlight.rotation.x = -Math.PI / 2
  highlight.position.y = 0.19
  highlight.visible = false
  highlight.renderOrder = 2
  highlight.castShadow = false
  highlight.receiveShadow = false
  group.add(highlight)

  let layout = resolveFarmLayout(null)
  let bedsReady = false
  let plots: PlotRecord[] = []
  let plotMeshes: THREE.Object3D[] = []
  let lastSnapshot: PlotSnapshot[] = []
  let elapsed = 0
  let highlightReachable = true
  let signParts: SignPart[] = []
  let signDirty = true
  const reduceMotion =
    typeof window !== 'undefined' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const batchDummy = new THREE.Object3D()

  const sprinklers = new Map<string, SprinklerRecord>()

  function createPlotRecord(index: number, size: number): PlotRecord {
    const root = new THREE.Group()
    root.position.set(0, 0, 0)
    root.name = `plot-${index}`

    const baseHeight = 0.16
    const base = add(root, boxGeometry, soilDryMaterial, {
      y: baseHeight / 2,
      sx: size * 0.96,
      sy: baseHeight,
      sz: size * 0.96,
      cast: false,
      receive: true,
    })
    base.userData.plotIndex = index
    base.name = `plot-base-${index}`

    // ขอบไม้ 4 ด้านรวมเป็น InstancedMesh ใน rebuildBeds (ลด draw call)

    // หยดน้ำตอนรดแล้ว (ซ่อนไว้)
    const droplets = new THREE.Group()
    droplets.visible = false
    for (let i = 0; i < 4; i += 1) {
      const angle = (i / 4) * Math.PI * 2 + 0.4
      const drop = add(droplets, sphereGeometry, dropletMaterial, {
        x: Math.cos(angle) * size * 0.3,
        y: 0.21,
        z: Math.sin(angle) * size * 0.3,
        sx: 0.035,
        sy: 0.045,
        sz: 0.035,
        cast: false,
      })
      drop.userData.baseY = 0.21
    }
    root.add(droplets)

    const crop = new THREE.Group()
    crop.position.y = baseHeight
    root.add(crop)

    beds.add(root)

    return {
      index,
      root,
      base,
      crop,
      cropKey: '',
      marker: null,
      markerEmoji: '',
      markerWanted: false,
      droplets,
      sway: [],
      sparkles: [],
      locked: false,
      watered: false,
    }
  }

  /** สร้างขอบไม้รอบแปลง + ป้ายแปลงล็อก เป็น InstancedMesh ชุดเดียวทั้งฟาร์ม */
  function createBedDecor(next: FarmLayout, total: number): void {
    const half = next.plotSize / 2
    const rail = 0.09
    const railHeight = 0.13

    const rails = new THREE.InstancedMesh(boxGeometry, woodMaterial, total * 4)
    rails.name = 'plot-rails'
    rails.castShadow = false
    rails.receiveShadow = true
    rails.frustumCulled = false
    for (let i = 0; i < total; i += 1) {
      const center = farmPlotCenter(i, next)
      const transforms: Array<[number, number, number, number, number]> = [
        [0, -half, next.plotSize + rail, railHeight, rail],
        [0, half, next.plotSize + rail, railHeight, rail],
        [-half, 0, rail, railHeight, next.plotSize + rail],
        [half, 0, rail, railHeight, next.plotSize + rail],
      ]
      for (let j = 0; j < transforms.length; j += 1) {
        const [dx, dz, sx, sy, sz] = transforms[j]
        batchDummy.position.set(center.x + dx, railHeight / 2, center.z + dz)
        batchDummy.rotation.set(0, 0, 0)
        batchDummy.scale.set(sx, sy, sz)
        batchDummy.updateMatrix()
        rails.setMatrixAt(i * 4 + j, batchDummy.matrix)
      }
    }
    rails.instanceMatrix.needsUpdate = true
    rails.computeBoundingSphere()
    beds.add(rails)

    // ป้ายไม้ + เหรียญทองของแปลงที่ยังล็อก (4 ชิ้นรวมเป็น 4 draw call)
    const specs: Array<Omit<SignPart, 'mesh'>> = [
      { x: 0.36, y: 0.3, z: 0.36, sx: 0.07, sy: 0.58, sz: 0.07, rx: 0 },
      { x: 0.36, y: 0.6, z: 0.36, sx: 0.44, sy: 0.3, sz: 0.07, rx: 0 },
      { x: 0.36, y: 0.6, z: 0.415, sx: 0.105, sy: 0.024, sz: 0.105, rx: Math.PI / 2 },
      { x: 0.36, y: 0.6, z: 0.43, sx: 0.062, sy: 0.01, sz: 0.062, rx: Math.PI / 2 },
    ]
    const geometries = [boxGeometry, boxGeometry, cylinderGeometry, cylinderGeometry]
    const materials = [woodLightMaterial, woodMaterial, goldMaterial, matte(0xffe08a)]
    const casts = [true, true, false, false]
    signParts = specs.map((spec, index) => {
      const mesh = new THREE.InstancedMesh(geometries[index], materials[index], total)
      mesh.name = `plot-sign-${index}`
      mesh.castShadow = casts[index]
      mesh.receiveShadow = false
      mesh.frustumCulled = false
      mesh.count = 0
      beds.add(mesh)
      return { ...spec, mesh }
    })
    signDirty = true
  }

  function refreshSigns(): void {
    let count = 0
    for (const part of signParts) {
      count = 0
      for (const record of plots) {
        if (!record.locked) continue
        batchDummy.position.set(
          record.root.position.x + part.x,
          part.y,
          record.root.position.z + part.z,
        )
        batchDummy.rotation.set(part.rx, 0, 0)
        batchDummy.scale.set(part.sx, part.sy, part.sz)
        batchDummy.updateMatrix()
        part.mesh.setMatrixAt(count, batchDummy.matrix)
        count += 1
      }
      part.mesh.count = count
      part.mesh.instanceMatrix.needsUpdate = true
      part.mesh.computeBoundingSphere()
    }
    signDirty = false
  }

  function rebuildBeds(next: FarmLayout): void {
    layout = next
    for (const record of plots) record.root.removeFromParent()
    beds.clear()
    plots = []
    plotMeshes = []
    signParts = []
    const total = next.cols * next.rows
    for (let i = 0; i < total; i += 1) {
      const record = createPlotRecord(i, next.plotSize)
      const center = farmPlotCenter(i, next)
      record.root.position.set(center.x, 0, center.z)
      plots.push(record)
      plotMeshes.push(record.base)
    }
    createBedDecor(next, total)
  }

  // ---------- ตัวสร้างพืช ----------
  function paint(color: number, gold: boolean): THREE.Material {
    return gold ? goldMaterial : matte(color)
  }

  function swayItem(object: THREE.Object3D, phase: number, amount: number): SwayItem {
    return {
      object,
      baseY: object.position.y,
      baseRotZ: object.rotation.z,
      phase,
      amount,
    }
  }

  function addSparkles(crop: THREE.Group): SparkleItem[] {
    const sparkles: SparkleItem[] = []
    for (let i = 0; i < 3; i += 1) {
      const angle = (i / 3) * Math.PI * 2 + 0.5
      const sparkle = add(crop, octaGeometry, goldMaterial, {
        x: Math.cos(angle) * 0.26,
        y: 0.42 + i * 0.13,
        z: Math.sin(angle) * 0.26,
        sx: 0.05,
        sy: 0.085,
        sz: 0.05,
        cast: false,
      })
      sparkles.push({ object: sparkle, baseY: sparkle.position.y, phase: i * 2.1 })
    }
    return sparkles
  }

  function buildSeed(
    crop: THREE.Group,
    leafColor: number,
    stemColor: number,
    gold: boolean,
  ): CropBuild {
    add(crop, icoGeometry, soilMoundMaterial, {
      y: 0.025,
      sx: 0.17,
      sy: 0.08,
      sz: 0.17,
      cast: false,
    })
    add(crop, cylinderGeometry, paint(stemColor, gold), {
      y: 0.1,
      sx: 0.022,
      sy: 0.12,
      sz: 0.022,
    })
    const left = add(crop, sphereGeometry, paint(leafColor, gold), {
      x: -0.06,
      y: 0.14,
      sx: 0.09,
      sy: 0.03,
      sz: 0.13,
      rz: 0.5,
    })
    const right = add(crop, sphereGeometry, paint(leafColor, gold), {
      x: 0.06,
      y: 0.15,
      z: 0.02,
      sx: 0.09,
      sy: 0.03,
      sz: 0.13,
      rz: -0.5,
    })
    return {
      sway: [swayItem(left, 0.4, 0.06), swayItem(right, 2.4, 0.06)],
      sparkles: gold ? addSparkles(crop) : [],
    }
  }

  function buildSprout(
    crop: THREE.Group,
    leafColor: number,
    stemColor: number,
    gold: boolean,
  ): CropBuild {
    add(crop, icoGeometry, soilMoundMaterial, {
      y: 0.02,
      sx: 0.2,
      sy: 0.07,
      sz: 0.2,
      cast: false,
    })
    add(crop, cylinderGeometry, paint(stemColor, gold), {
      y: 0.17,
      sx: 0.028,
      sy: 0.32,
      sz: 0.028,
    })
    const sway: SwayItem[] = []
    for (let i = 0; i < 3; i += 1) {
      const angle = (i / 3) * Math.PI * 2
      const leaf = add(crop, sphereGeometry, paint(leafColor, gold), {
        x: Math.cos(angle) * 0.11,
        y: 0.25 + i * 0.04,
        z: Math.sin(angle) * 0.11,
        sx: 0.15,
        sy: 0.04,
        sz: 0.21,
        ry: -angle,
        rz: 0.22,
      })
      sway.push(swayItem(leaf, angle, 0.09))
    }
    return { sway, sparkles: gold ? addSparkles(crop) : [] }
  }

  function buildLeafy(
    crop: THREE.Group,
    leafColor: number,
    leafColor2: number,
    gold: boolean,
  ): CropBuild {
    const sway: SwayItem[] = []
    for (let i = 0; i < 7; i += 1) {
      const angle = (i / 7) * Math.PI * 2
      const leaf = add(crop, sphereGeometry, paint(i % 2 === 0 ? leafColor : leafColor2, gold), {
        x: Math.cos(angle) * 0.19,
        y: 0.24 + (i % 3) * 0.045,
        z: Math.sin(angle) * 0.19,
        sx: 0.23,
        sy: 0.055,
        sz: 0.31,
        ry: -angle,
        rz: 0.2 + (i % 2) * 0.1,
      })
      sway.push(swayItem(leaf, angle * 1.3, 0.08))
    }
    add(crop, icoGeometry, paint(leafColor2, gold), {
      y: 0.18,
      sx: 0.17,
      sy: 0.15,
      sz: 0.17,
    })
    return { sway, sparkles: gold ? addSparkles(crop) : [] }
  }

  function buildFruit(
    crop: THREE.Group,
    leafColor: number,
    leafColor2: number,
    fruitColor: number,
    gold: boolean,
  ): CropBuild {
    const sway: SwayItem[] = []
    const bush = add(crop, icoGeometry, paint(leafColor2, gold), {
      y: 0.24,
      sx: 0.3,
      sy: 0.27,
      sz: 0.3,
    })
    sway.push(swayItem(bush, 0.2, 0.02))
    add(crop, icoGeometry, paint(leafColor, gold), {
      x: 0.17,
      y: 0.19,
      z: 0.08,
      sx: 0.19,
      sy: 0.17,
      sz: 0.19,
    })
    add(crop, icoGeometry, paint(leafColor, gold), {
      x: -0.15,
      y: 0.2,
      z: -0.09,
      sx: 0.17,
      sy: 0.15,
      sz: 0.17,
    })
    for (let i = 0; i < 3; i += 1) {
      const angle = (i / 3) * Math.PI * 2 + 0.7
      const fruit = add(crop, sphereGeometry, paint(fruitColor, gold), {
        x: Math.cos(angle) * 0.2,
        y: 0.32 + (i % 2) * 0.06,
        z: Math.sin(angle) * 0.2,
        sx: 0.1,
        sy: 0.095,
        sz: 0.1,
      })
      sway.push(swayItem(fruit, angle, 0.02))
    }
    return { sway, sparkles: gold ? addSparkles(crop) : [] }
  }

  function buildRoot(
    crop: THREE.Group,
    leafColor: number,
    rootColor: number,
    gold: boolean,
  ): CropBuild {
    const sway: SwayItem[] = []
    add(crop, sphereGeometry, paint(rootColor, gold), {
      y: 0.095,
      sx: 0.17,
      sy: 0.13,
      sz: 0.17,
    })
    for (let i = 0; i < 4; i += 1) {
      const angle = (i / 4) * Math.PI * 2
      const leaf = add(crop, coneGeometry, paint(leafColor, gold), {
        x: Math.cos(angle) * 0.09,
        y: 0.32,
        z: Math.sin(angle) * 0.09,
        sx: 0.1,
        sy: 0.34,
        sz: 0.1,
        rx: Math.sin(angle) * 0.36,
        rz: -Math.cos(angle) * 0.36,
      })
      sway.push(swayItem(leaf, angle, 0.05))
    }
    add(crop, icoGeometry, paint(leafColor, gold), {
      y: 0.2,
      sx: 0.12,
      sy: 0.1,
      sz: 0.12,
    })
    return { sway, sparkles: gold ? addSparkles(crop) : [] }
  }

  function buildFlower(
    crop: THREE.Group,
    leafColor: number,
    flowerColor: number,
    gold: boolean,
  ): CropBuild {
    const sway: SwayItem[] = []
    add(crop, cylinderGeometry, paint(0x3f8f3a, gold), {
      y: 0.31,
      sx: 0.032,
      sy: 0.62,
      sz: 0.032,
    })
    const leafL = add(crop, sphereGeometry, paint(leafColor, gold), {
      x: -0.09,
      y: 0.24,
      sx: 0.13,
      sy: 0.035,
      sz: 0.18,
      rz: 0.55,
    })
    const leafR = add(crop, sphereGeometry, paint(leafColor, gold), {
      x: 0.09,
      y: 0.34,
      z: 0.02,
      sx: 0.12,
      sy: 0.035,
      sz: 0.17,
      rz: -0.55,
    })
    sway.push(swayItem(leafL, 0.7, 0.06), swayItem(leafR, 2.1, 0.06))

    const head = new THREE.Group()
    head.position.y = 0.66
    crop.add(head)
    for (let i = 0; i < 6; i += 1) {
      const angle = (i / 6) * Math.PI * 2
      add(head, sphereGeometry, paint(flowerColor, gold), {
        x: Math.cos(angle) * 0.13,
        y: 0,
        z: Math.sin(angle) * 0.13,
        sx: 0.12,
        sy: 0.035,
        sz: 0.16,
        ry: -angle,
        rz: 0.18,
      })
    }
    add(head, sphereGeometry, paint(0xffd54f, gold), {
      y: 0.02,
      sx: 0.075,
      sy: 0.06,
      sz: 0.075,
    })
    sway.push(swayItem(head, 0.3, 0.045))
    return { sway, sparkles: gold ? addSparkles(crop) : [] }
  }

  function buildVine(
    crop: THREE.Group,
    leafColor: number,
    leafColor2: number,
    accentColor: number,
    gold: boolean,
  ): CropBuild {
    const sway: SwayItem[] = []
    // เสาค้าง
    add(crop, cylinderGeometry, paint(0x8a5a2b, gold), {
      x: 0.24,
      y: 0.46,
      sx: 0.026,
      sy: 0.92,
      sz: 0.026,
    })
    for (let i = 0; i < 6; i += 1) {
      const angle = i * 1.75 + 0.4
      const height = 0.17 + i * 0.12
      const radius = 0.14 + (i % 2) * 0.05
      const leaf = add(crop, sphereGeometry, paint(i % 2 === 0 ? leafColor : leafColor2, gold), {
        x: Math.cos(angle) * radius,
        y: height,
        z: Math.sin(angle) * radius,
        sx: 0.14,
        sy: 0.035,
        sz: 0.19,
        ry: -angle,
        rz: 0.3,
      })
      sway.push(swayItem(leaf, angle, 0.07))
    }
    const top = add(crop, icoGeometry, paint(leafColor2, gold), {
      x: 0.18,
      y: 0.84,
      z: 0.04,
      sx: 0.16,
      sy: 0.14,
      sz: 0.16,
    })
    sway.push(swayItem(top, 0.8, 0.03))
    for (let i = 0; i < 2; i += 1) {
      add(crop, sphereGeometry, paint(accentColor, gold), {
        x: 0.05 + i * 0.15,
        y: 0.52 + i * 0.16,
        z: 0.2 - i * 0.06,
        sx: 0.07,
        sy: 0.075,
        sz: 0.07,
      })
    }
    return { sway, sparkles: gold ? addSparkles(crop) : [] }
  }

  function buildCrop(record: PlotRecord, plot: Plot, plant: Plant): CropBuild {
    record.crop.clear()
    record.sway = []
    record.sparkles = []

    const gold = plot.mutation === 'golden'
    const seed = hashString(plant.id)
    const leafColor = pickColor(LEAF_GREENS, seed)
    const leafColor2 = pickColor(LEAF_GREENS, seed, 2)
    const stemColor = pickColor(STEM_GREENS, seed)
    const kind = cropKindOf(plant)

    if (plot.stage === 1) return buildSeed(record.crop, leafColor, stemColor, gold)
    if (plot.stage === 2) {
      return buildSprout(record.crop, leafColor, stemColor, gold)
    }

    switch (kind) {
      case 'fruit':
        return buildFruit(record.crop, leafColor, leafColor2, pickColor(FRUIT_COLORS, seed), gold)
      case 'root':
        return buildRoot(record.crop, leafColor, pickColor(ROOT_COLORS, seed), gold)
      case 'flower':
        return buildFlower(record.crop, leafColor, pickColor(FLOWER_COLORS, seed), gold)
      case 'vine':
        return buildVine(
          record.crop,
          leafColor,
          leafColor2,
          pickColor(FRUIT_COLORS, seed, 3),
          gold,
        )
      default:
        return buildLeafy(record.crop, leafColor, leafColor2, gold)
    }
  }

  function clearCrop(record: PlotRecord): void {
    if (record.cropKey === '') return
    record.crop.clear()
    record.cropKey = ''
    record.sway = []
    record.sparkles = []
    record.crop.scale.setScalar(1)
  }

  function hideMarker(record: PlotRecord): void {
    record.markerWanted = false
    if (record.marker) record.marker.visible = false
  }

  function applyLocked(record: PlotRecord, locked: boolean): void {
    if (record.locked === locked) {
      record.base.material = locked
        ? grassMaterial
        : record.watered
          ? soilWetMaterial
          : soilDryMaterial
      return
    }
    record.locked = locked
    record.base.material = locked
      ? grassMaterial
      : record.watered
        ? soilWetMaterial
        : soilDryMaterial
    signDirty = true
    if (locked) {
      clearCrop(record)
      hideMarker(record)
      record.droplets.visible = false
    }
  }

  // ---------- สปริงเกอร์ ----------
  function createSprinkler(id: string): SprinklerRecord {
    const root = new THREE.Group()
    root.name = `sprinkler-${id}`

    add(root, cylinderGeometry, matte(0x5a6a52), {
      y: 0.05,
      sx: 0.18,
      sy: 0.1,
      sz: 0.18,
      cast: false,
      receive: true,
    })
    add(root, cylinderGeometry, sprinklerMetalMaterial, {
      y: 0.42,
      sx: 0.035,
      sy: 0.76,
      sz: 0.035,
    })

    const head = new THREE.Group()
    head.position.y = 0.82
    root.add(head)
    add(head, sphereGeometry, sprinklerMetalMaterial, {
      sx: 0.09,
      sy: 0.08,
      sz: 0.09,
    })
    for (let i = 0; i < 4; i += 1) {
      const angle = (i / 4) * Math.PI * 2
      add(head, boxGeometry, sprinklerMetalMaterial, {
        x: Math.cos(angle) * 0.14,
        y: 0.01,
        z: Math.sin(angle) * 0.14,
        sx: 0.24,
        sy: 0.045,
        sz: 0.045,
        ry: -angle,
      })
      add(head, sphereGeometry, sprinklerMetalMaterial, {
        x: Math.cos(angle) * 0.27,
        y: 0.01,
        z: Math.sin(angle) * 0.27,
        sx: 0.045,
        sy: 0.04,
        sz: 0.045,
      })
    }

    const spray = new THREE.Group()
    spray.position.y = 0.84
    spray.visible = false
    for (let i = 0; i < 2; i += 1) {
      const disc = new THREE.Mesh(discGeometry, sprayMaterial)
      disc.rotation.x = -Math.PI / 2
      disc.position.y = 0.02 + i * 0.12
      disc.scale.setScalar(0.65 + i * 0.35)
      disc.castShadow = false
      disc.receiveShadow = false
      spray.add(disc)
    }
    const sprayDrops = new THREE.Group()
    spray.add(sprayDrops)
    for (let i = 0; i < 8; i += 1) {
      const angle = (i / 8) * Math.PI * 2
      add(sprayDrops, sphereGeometry, dropletMaterial, {
        x: Math.cos(angle) * 0.85,
        y: 0.02,
        z: Math.sin(angle) * 0.85,
        sx: 0.035,
        sy: 0.045,
        sz: 0.035,
        cast: false,
      })
    }
    root.add(spray)

    sprinklerGroup.add(root)
    return { id, root, head, spray, active: false }
  }

  function updateSprinklers(state: GameState, radius: number): void {
    const seen = new Set<string>()
    for (const sprinkler of state.sprinklers) {
      seen.add(sprinkler.id)
      let record = sprinklers.get(sprinkler.id)
      if (!record) {
        record = createSprinkler(sprinkler.id)
        sprinklers.set(sprinkler.id, record)
      }
      record.root.position.set(sprinkler.x, 0, sprinkler.z)

      let active = false
      for (const plot of state.plots) {
        if (plot.stage >= 3 || !plot.plantId || plot.watered) continue
        const center = farmPlotCenter(plot.index, layout)
        if (Math.hypot(sprinkler.x - center.x, sprinkler.z - center.z) <= radius) {
          active = true
          break
        }
      }
      record.active = active
    }

    for (const [id, record] of sprinklers) {
      if (seen.has(id)) continue
      record.root.removeFromParent()
      record.root.clear()
      sprinklers.delete(id)
    }
  }

  function rebuildBedsFromLayout(next: FarmLayout): void {
    rebuildBeds(next)
  }

  const farm: Farm = {
    group,

    update(state, plants, layoutInput) {
      const resolved = resolveFarmLayout(layoutInput)
      if (!bedsReady || !sameBeds(resolved, layout)) {
        rebuildBeds(resolved)
        bedsReady = true
      } else {
        layout = resolved
      }

      const total = layout.cols * layout.rows
      const snapshot: PlotSnapshot[] = []

      for (let i = 0; i < plots.length; i += 1) {
        const record = plots[i]
        if (!record) continue
        const plot = state.plots[i]
        const locked = i >= state.unlockedPlots || !plot

        applyLocked(record, locked)

        if (locked || !plot || !plot.plantId || plot.stage <= 0) {
          clearCrop(record)
          hideMarker(record)
          record.droplets.visible = false
          record.watered = false
          record.base.material = record.locked
            ? grassMaterial
            : soilDryMaterial
          snapshot.push({
            index: i,
            x: record.root.position.x,
            z: record.root.position.z,
            locked,
            plantId: '',
            stage: 0,
            watered: false,
            mutation: '',
            hasCrop: false,
          })
          continue
        }

        const plant = plants.get(plot.plantId)
        const watered = plot.watered && plot.stage < 3
        if (record.watered !== watered) {
          record.watered = watered
          if (!record.locked) {
            record.base.material = watered ? soilWetMaterial : soilDryMaterial
          }
        }
        record.droplets.visible = watered

        if (!plant) {
          clearCrop(record)
          hideMarker(record)
          snapshot.push({
            index: i,
            x: record.root.position.x,
            z: record.root.position.z,
            locked,
            plantId: plot.plantId,
            stage: plot.stage,
            watered: plot.watered,
            mutation: plot.mutation,
            hasCrop: false,
          })
          continue
        }

        const key = `${plant.id}|${plot.stage}|${plot.mutation}|${plant.group}|${plant.type}`
        if (record.cropKey !== key) {
          const build = buildCrop(record, plot, plant)
          record.sway = build.sway
          record.sparkles = build.sparkles
          record.cropKey = key
        }

        // ขยายตาม progress เฉพาะช่วงเมล็ด/ต้นกล้า (stage 3 ใช้ขนาดเต็ม)
        const growth = Math.min(1, Math.max(0, plot.progress / Math.max(0.001, plant.time)))
        let scale = plot.mutation === 'giant' ? 1.55 : 1.18
        if (plot.stage === 1) scale *= 0.72 + 0.16 * growth
        else if (plot.stage === 2) scale *= 0.72 + 0.28 * growth
        record.crop.scale.setScalar(scale)

        if (plot.stage === 3) {
          if (!record.marker || record.markerEmoji !== plant.emoji) {
            if (record.marker) record.marker.removeFromParent()
            const marker = new THREE.Sprite(emojiMaterial(plant.emoji))
            marker.scale.set(0.6, 0.6, 1)
            marker.renderOrder = 3
            record.marker = marker
            record.markerEmoji = plant.emoji
            record.root.add(marker)
          }
          const markerY = plot.mutation === 'giant' ? 1.85 : 1.32
          record.marker.position.set(0, markerY, 0)
          record.marker.scale.setScalar(plot.mutation === 'giant' ? 0.44 : 0.36)
          record.markerWanted = true
          record.marker.visible = true
        } else {
          hideMarker(record)
        }

        snapshot.push({
          index: i,
          x: record.root.position.x,
          z: record.root.position.z,
          locked,
          plantId: plot.plantId,
          stage: plot.stage,
          watered: plot.watered,
          mutation: plot.mutation,
          hasCrop: record.cropKey !== '',
        })
      }

      // แปลงที่เหลือ (เกินจำนวนที่ส่งมา) ถือว่าล็อก
      for (let i = plots.length; i < total; i += 1) {
        const record = plots[i]
        if (record) {
          applyLocked(record, true)
          clearCrop(record)
          hideMarker(record)
        }
      }

      updateSprinklers(state, layout.sprinklerRadius)
      if (signDirty) refreshSigns()
      lastSnapshot = snapshot
    },

    tick(dt, viewer) {
      elapsed += dt

      // ซ่อนไอคอนพืชที่อยู่ไกลเกิน 20 ม. (ลด sprite เกินจำเป็น โดยเฉพาะตอนอยู่ตลาด)
      if (viewer) {
        const maxDistanceSq = 20 * 20
        for (const record of plots) {
          if (!record.marker || !record.markerWanted) continue
          const dx = record.root.position.x - viewer.x
          const dz = record.root.position.z - viewer.z
          record.marker.visible = dx * dx + dz * dz <= maxDistanceSq
        }
      }

      if (!reduceMotion) {
        for (const record of plots) {
          for (const item of record.sway) {
            item.object.rotation.z =
              item.baseRotZ + Math.sin(elapsed * 1.15 + item.phase) * item.amount
            item.object.position.y = item.baseY + Math.sin(elapsed * 0.9 + item.phase) * 0.008
          }
          for (const sparkle of record.sparkles) {
            sparkle.object.rotation.x += dt * 1.6
            sparkle.object.rotation.y += dt * 2.2
            sparkle.object.position.y =
              sparkle.baseY + Math.sin(elapsed * 2.4 + sparkle.phase) * 0.04
          }
          if (record.droplets.visible) {
            record.droplets.children.forEach((child, index) => {
              const base = typeof child.userData.baseY === 'number' ? child.userData.baseY : 0.21
              child.position.y = base + Math.sin(elapsed * 2.6 + index) * 0.022
            })
          }
        }

        for (const record of sprinklers.values()) {
          record.head.rotation.y += dt * (record.active ? 3.4 : 0.5)
          if (record.active) {
            const pulse = 1 + Math.sin(elapsed * 5.2) * 0.06
            record.spray.scale.set(pulse, 1, pulse)
          }
        }

        if (highlight.visible) {
          const material = highlight.material as THREE.MeshBasicMaterial
          material.opacity = 0.55 + Math.sin(elapsed * 4.2) * 0.16
          material.color.setHex(highlightReachable ? 0xbbf7d0 : 0xfca5a5)
        }
      }

      for (const record of sprinklers.values()) {
        record.spray.visible = record.active
      }
    },

    getPlotMeshes() {
      return plotMeshes
    },

    setHighlight(index, reachable) {
      const record = plots[index]
      if (!record) {
        highlight.visible = false
        return
      }
      highlightReachable = reachable
      highlight.position.set(record.root.position.x, 0.19, record.root.position.z)
      highlight.scale.setScalar(layout.plotSize * 0.56)
      highlight.visible = true
    },

    clearHighlight() {
      highlight.visible = false
    },

    plotCenter(index) {
      return farmPlotCenter(index, layout)
    },

    snapshot() {
      return lastSnapshot
    },

    dispose() {
      group.removeFromParent()
      for (const record of plots) {
        record.root.removeFromParent()
        record.crop.clear()
      }
      for (const record of sprinklers.values()) {
        record.root.removeFromParent()
        record.root.clear()
      }
      plots = []
      plotMeshes = []
      signParts = []
      sprinklers.clear()
      beds.clear()
      sprinklerGroup.clear()

      for (const texture of textures) texture.dispose()
      for (const material of materials) material.dispose()
      for (const geometry of geometries) geometry.dispose()

      textures.clear()
      materials.clear()
      geometries.clear()
      matteCache.clear()
      emojiTextures.clear()
      emojiMaterials.clear()
    },
  }

  return farm
}
