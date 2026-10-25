// การชนแบบง่าย: วงกลมของผู้เล่นกับกล่อง AABB และขอบเขตแมพ

export interface AABB {
  minX: number
  maxX: number
  minZ: number
  maxZ: number
}

export interface WorldBounds {
  minX: number
  maxX: number
  minZ: number
  maxZ: number
}

function clamp(value: number, min: number, max: number): number {
  return value < min ? min : value > max ? max : value
}

/** ตรวจว่าจุด (x, z) อยู่ในกล่องหรือไม่ (เผื่อระยะ pad) */
export function pointHitsAABB(x: number, z: number, box: AABB, pad = 0): boolean {
  return (
    x >= box.minX - pad &&
    x <= box.maxX + pad &&
    z >= box.minZ - pad &&
    z <= box.maxZ + pad
  )
}

/** ตรวจว่าวงกลม (x, z, radius) ทับกล่องหรือไม่ */
export function circleHitsAABB(
  x: number,
  z: number,
  radius: number,
  box: AABB,
): boolean {
  const nearestX = clamp(x, box.minX, box.maxX)
  const nearestZ = clamp(z, box.minZ, box.maxZ)
  const dx = x - nearestX
  const dz = z - nearestZ
  return dx * dx + dz * dz < radius * radius
}

export function circleHitsAny(
  x: number,
  z: number,
  radius: number,
  boxes: readonly AABB[],
): boolean {
  for (const box of boxes) {
    if (circleHitsAABB(x, z, radius, box)) return true
  }
  return false
}

/**
 * ขยับผู้เล่นจาก (x, z) ตาม (dx, dz) แล้วดันออกจากกล่องที่ทับ
 * ใช้การดันตามแกนที่ทะลุน้อยที่สุด ทำให้เดินไถลไปตามกำแพงได้
 */
export function resolveMovement(
  x: number,
  z: number,
  dx: number,
  dz: number,
  radius: number,
  boxes: readonly AABB[],
  bounds: WorldBounds,
): { x: number; z: number } {
  let nx = x + dx
  let nz = z + dz

  // วนสองรอบให้พอสำหรับมุมที่ชนสองกล่องพร้อมกัน
  for (let pass = 0; pass < 2; pass += 1) {
    for (const box of boxes) {
      const nearestX = clamp(nx, box.minX, box.maxX)
      const nearestZ = clamp(nz, box.minZ, box.maxZ)
      const ox = nx - nearestX
      const oz = nz - nearestZ
      const distSq = ox * ox + oz * oz
      if (distSq >= radius * radius) continue

      if (distSq > 1e-8) {
        const dist = Math.sqrt(distSq)
        const push = radius - dist
        nx += (ox / dist) * push
        nz += (oz / dist) * push
      } else {
        // จุดศูนย์กลางอยู่ในการ์ดกล่อง — ดันออกทางด้านที่ใกล้ที่สุด
        const toLeft = nx - box.minX
        const toRight = box.maxX - nx
        const toBack = nz - box.minZ
        const toFront = box.maxZ - nz
        const min = Math.min(toLeft, toRight, toBack, toFront)
        if (min === toLeft) nx = box.minX - radius
        else if (min === toRight) nx = box.maxX + radius
        else if (min === toBack) nz = box.minZ - radius
        else nz = box.maxZ + radius
      }
    }
  }

  nx = clamp(nx, bounds.minX + radius, bounds.maxX - radius)
  nz = clamp(nz, bounds.minZ + radius, bounds.maxZ - radius)
  return { x: nx, z: nz }
}
