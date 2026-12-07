// ค่าคงที่ layout ของโลก 3D — ใช้ร่วมกันระหว่าง world / player / controls
// ผังแปลงจริงมาจาก bootstrap (backend) ค่าคงที่ชุดนี้เป็นค่าเริ่มต้น/ค่าสำรอง

import type { AABB, WorldBounds } from './collision'
import type { FarmLayout } from '../types'

/** จำนวนคอลัมน์ของแปลงผัก (ค่าเริ่มต้น — backend ส่งผังจริงมาทาง bootstrap) */
export const PLOT_COLS = 6
/** จำนวนแถวของแปลงผัก */
export const PLOT_ROWS = 5
/** ระยะห่างระหว่างกลางแปลง (เมตร) */
export const PLOT_SPACING = 2.4
/** ขนาดด้านของแปลงแต่ละแปลง (เมตร) */
export const PLOT_SIZE = 1.7
/** จุดกำเนิดแกน X ของลานแปลง */
export const PLOT_ORIGIN_X = 0
/** จุดกำเนิดแกน Z ของลานแปลง */
export const PLOT_ORIGIN_Z = 0
/** รัศมี sprinkler ที่รดน้ำรอบแปลง (แสดงผล — backend ตรวจซ้ำเสมอ) */
export const SPRINKLER_RADIUS = 4.2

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

/** ตรวจ/เติมผังให้ปลอดภัยก่อนใช้คำนวณ (ค่าเสีย → ใช้ค่าเริ่มต้น) */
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

/** รัศมีตัวผู้เล่นสำหรับการชน (เมตร) */
export const PLAYER_RADIUS = 0.38
/** ความเร็วเดินปกติ (เมตร/วินาที) */
export const PLAYER_SPEED = 4.4

/** ขอบเขตแมพที่ผู้เล่นเดินได้ */
export const WORLD_BOUNDS: WorldBounds = {
  minX: -24,
  maxX: 24,
  minZ: -18,
  maxZ: 30,
}

/** ขอบเขตรั้วไม้รอบสวน */
export const FENCE = {
  minX: -9.6,
  maxX: 9.6,
  minZ: -8.2,
  maxZ: 8.2,
  height: 0.95,
  thickness: 0.16,
}

/** ช่องประตูทางเข้าด้านทิศใต้ของรั้ว */
export const GATE = {
  halfWidth: 1.8,
  postHeight: 3.65,
}

/** ลานตลาดอยู่ทางทิศใต้ของสวน (แกน Z บวก = ใต้) */
export const PLAZA = {
  centerX: 0,
  centerZ: 17.5,
  radiusX: 13,
  radiusZ: 7.2,
  y: 0.02,
}

/** จุดเกิดผู้เล่นบริเวณทางเข้า (หันหน้าเข้าสวนทางทิศเหนือ) */
export const SPAWN_POINT = {
  x: 0,
  z: 10.6,
  heading: Math.PI,
}

export type StallKind = 'seeds' | 'tools' | 'produce' | 'orders' | 'quests' | 'upgrade'

export interface StallSpec {
  id: StallKind
  label: string
  /** ตำแหน่งแกน X ของศูนย์กลางแผง */
  x: number
  /** ตำแหน่งแกน Z ของศูนย์กลางแผง */
  z: number
  /** การหมุนรอบแกน Y — ด้านหน้าของแผงคือแกน +Z ใน local space */
  yaw: number
  /** สีหลักของหลังคา/ป้าย */
  color: number
  /** สีป้ายไม้อ่อน */
  signColor: number
}

const WEST_ROW_X = -11.2
const EAST_ROW_X = 11.2

/**
 * เปลือกแผงร้าน 6 จุดรอบลานตลาด
 * (ป้าย/UI ด้านหน้าผูกกับ id เหล่านี้ผ่าน stationMeta.ts)
 */
export const MARKET_STALLS: StallSpec[] = [
  {
    id: 'seeds',
    label: 'ร้านเมล็ดพันธุ์',
    x: WEST_ROW_X,
    z: 12.4,
    yaw: Math.PI / 2,
    color: 0x2f9e44,
    signColor: 0xf3d9a4,
  },
  {
    id: 'tools',
    label: 'ร้านอุปกรณ์',
    x: WEST_ROW_X,
    z: 17.6,
    yaw: Math.PI / 2,
    color: 0x1c7ed6,
    signColor: 0xf3d9a4,
  },
  {
    id: 'upgrade',
    label: 'โต๊ะอัปเกรด',
    x: WEST_ROW_X,
    z: 22.8,
    yaw: Math.PI / 2,
    color: 0xe8a317,
    signColor: 0xf3d9a4,
  },
  {
    id: 'produce',
    label: 'แผงขายผลผลิต',
    x: EAST_ROW_X,
    z: 12.4,
    yaw: -Math.PI / 2,
    color: 0xf08c00,
    signColor: 0xf3d9a4,
  },
  {
    id: 'orders',
    label: 'กระดานออเดอร์',
    x: EAST_ROW_X,
    z: 17.6,
    yaw: -Math.PI / 2,
    color: 0xd64545,
    signColor: 0xf3d9a4,
  },
  {
    id: 'quests',
    label: 'กระดานภารกิจ',
    x: EAST_ROW_X,
    z: 22.8,
    yaw: -Math.PI / 2,
    color: 0x7048e8,
    signColor: 0xf3d9a4,
  },
]

/**
 * กล่องชนของแผงร้าน (คำนวณจาก yaw ±90° ให้เป็น AABB)
 */
export function stallCollider(spec: StallSpec): AABB {
  const halfWidth = 2.05
  const halfDepth = 1.25
  const c = Math.abs(Math.cos(spec.yaw))
  const s = Math.abs(Math.sin(spec.yaw))
  const ex = halfWidth * c + halfDepth * s
  const ez = halfWidth * s + halfDepth * c
  return {
    minX: spec.x - ex,
    maxX: spec.x + ex,
    minZ: spec.z - ez,
    maxZ: spec.z + ez,
  }
}

/** กล่องชนรั้วไม้รอบสวน — เว้นช่องประตูด้านทิศใต้ */
export function fenceColliders(): AABB[] {
  const pad = 0.18
  const { minX, maxX, minZ, maxZ } = FENCE
  const gateMinX = -GATE.halfWidth
  const gateMaxX = GATE.halfWidth
  return [
    { minX: minX - pad, maxX: maxX + pad, minZ: minZ - pad, maxZ: minZ + pad },
    { minX: minX - pad, maxX: gateMinX, minZ: maxZ - pad, maxZ: maxZ + pad },
    { minX: gateMaxX, maxX: maxX + pad, minZ: maxZ - pad, maxZ: maxZ + pad },
    { minX: minX - pad, maxX: minX + pad, minZ: minZ - pad, maxZ: maxZ + pad },
    { minX: maxX - pad, maxX: maxX + pad, minZ: minZ - pad, maxZ: maxZ + pad },
  ]
}

/** แปลงพิกัดวงรีของลานตลาดเป็นระยะจากศูนย์กลาง (0 = กลาง, 1 = ขอบ) */
export function plazaDistance(x: number, z: number): number {
  const dx = (x - PLAZA.centerX) / PLAZA.radiusX
  const dz = (z - PLAZA.centerZ) / PLAZA.radiusZ
  return Math.sqrt(dx * dx + dz * dz)
}
