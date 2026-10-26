// สร้างโลก 3D: ท้องฟ้า แสง พื้นหญ้า ทางเดิน รั้วสวน ต้นไม้ และเปลือกแผงร้าน 6 จุด
// ทุกอย่างสร้างจาก primitive (กล่อง/ทรงกระบอก/ทรงกลม) ไม่ใช้ไฟล์โมเดลภายนอก

import * as THREE from 'three'
import type { AABB } from './collision'
import {
  FENCE,
  farmPlotCenter,
  GATE,
  MARKET_STALLS,
  PLAZA,
  plazaDistance,
  resolveFarmLayout,
  stallCollider,
  type StallSpec,
} from './layout'
import type { FarmLayout } from '../types'

export interface World {
  group: THREE.Group
  colliders: AABB[]
  update(dt: number): void
  dispose(): void
}

interface Automation {
  object: THREE.Object3D
  phase: number
  amount: number
}

interface Drifter {
  object: THREE.Object3D
  speed: number
}

function mulberry32(seed: number): () => number {
  let state = seed >>> 0
  return () => {
    state += 0x6d2b79f5
    let t = state
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

function makeSpeckleTexture(base: string, spots: string[], repeat: number, count = 900): THREE.CanvasTexture {
  const size = 128
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const context = canvas.getContext('2d')
  if (context) {
    context.fillStyle = base
    context.fillRect(0, 0, size, size)
    const random = mulberry32(4242)
    for (let i = 0; i < count; i += 1) {
      context.fillStyle = spots[i % spots.length]
      const radius = 0.5 + random() * 2.1
      context.beginPath()
      context.arc(random() * size, random() * size, radius, 0, Math.PI * 2)
      context.fill()
    }
  }
  const texture = new THREE.CanvasTexture(canvas)
  texture.wrapS = THREE.RepeatWrapping
  texture.wrapT = THREE.RepeatWrapping
  texture.repeat.set(repeat, repeat)
  texture.colorSpace = THREE.SRGBColorSpace
  texture.anisotropy = 4
  return texture
}

function makeStripeTexture(color: number): THREE.CanvasTexture {
  const size = 64
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const context = canvas.getContext('2d')
  const stripe = `#${color.toString(16).padStart(6, '0')}`
  if (context) {
    context.fillStyle = '#f7f1e0'
    context.fillRect(0, 0, size, size)
    context.fillStyle = stripe
    for (let x = 0; x < size; x += 16) {
      context.fillRect(x, 0, 8, size)
    }
  }
  const texture = new THREE.CanvasTexture(canvas)
  texture.wrapS = THREE.RepeatWrapping
  texture.wrapT = THREE.RepeatWrapping
  texture.repeat.set(2.4, 1)
  texture.colorSpace = THREE.SRGBColorSpace
  return texture
}

interface MeshOptions {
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

function addMesh(
  parent: THREE.Object3D,
  geometry: THREE.BufferGeometry,
  material: THREE.Material,
  options: MeshOptions = {},
): THREE.Mesh {
  const object = new THREE.Mesh(geometry, material)
  object.position.set(options.x ?? 0, options.y ?? 0, options.z ?? 0)
  object.scale.set(options.sx ?? 1, options.sy ?? 1, options.sz ?? 1)
  object.rotation.set(options.rx ?? 0, options.ry ?? 0, options.rz ?? 0)
  object.castShadow = options.cast ?? true
  object.receiveShadow = options.receive ?? false
  parent.add(object)
  return object
}

export function createWorld(scene: THREE.Scene, layoutInput?: FarmLayout | null): World {
  // ผังแปลงจริงจาก backend (ค่าสำรอง 6×5 ถ้ายังไม่มา)
  const layout = resolveFarmLayout(layoutInput)
  const plotCols = layout.cols
  const plotRows = layout.rows
  const plotSpacing = layout.spacing
  const originX = layout.originX
  const originZ = layout.originZ
  const furrowPosition = (index: number) => farmPlotCenter(index, layout)

  const group = new THREE.Group()
  group.name = 'world'
  scene.add(group)

  const colliders: AABB[] = []
  const swaying: Automation[] = []
  const drifters: Drifter[] = []
  /** กลุ่มที่ยังเคลื่อนไหวทุกเฟรม — ห้ามรวมเข้า instancing */
  const dynamicRoots = new Set<THREE.Object3D>()
  const reduceMotion =
    typeof window !== 'undefined' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const random = mulberry32(20261023)

  // ---------- พื้นผิวที่สร้างจาก canvas (ไม่ใช้ไฟล์ภายนอก) ----------
  const grassTexture = makeSpeckleTexture('#6bab3e', ['#5d9c33', '#79bd4a', '#568f2f'], 60, 1100)
  const dirtTexture = makeSpeckleTexture('#b98a58', ['#a97a49', '#c99b68', '#9c6f42'], 6, 500)
  const stoneTexture = makeSpeckleTexture('#c6a273', ['#b8935f', '#d2b184', '#a98556'], 5, 600)

  const materials = {
    grass: new THREE.MeshStandardMaterial({ map: grassTexture, roughness: 1, metalness: 0 }),
    dirt: new THREE.MeshStandardMaterial({ map: dirtTexture, roughness: 1, metalness: 0 }),
    stone: new THREE.MeshStandardMaterial({ map: stoneTexture, roughness: 1, metalness: 0 }),
    stoneEdge: new THREE.MeshStandardMaterial({ color: 0xa9835a, roughness: 1 }),
    soil: new THREE.MeshStandardMaterial({ color: 0x7a5434, roughness: 1 }),
    soilDark: new THREE.MeshStandardMaterial({ color: 0x64412a, roughness: 1 }),
    wood: new THREE.MeshStandardMaterial({ color: 0x9a6735, roughness: 0.9 }),
    woodDark: new THREE.MeshStandardMaterial({ color: 0x6d4522, roughness: 0.95 }),
    woodLight: new THREE.MeshStandardMaterial({ color: 0xc79a5d, roughness: 0.88 }),
    leafA: new THREE.MeshStandardMaterial({ color: 0x3f8f3a, roughness: 1, flatShading: true }),
    leafB: new THREE.MeshStandardMaterial({ color: 0x54a544, roughness: 1, flatShading: true }),
    leafC: new THREE.MeshStandardMaterial({ color: 0x2f7a33, roughness: 1, flatShading: true }),
    hill: new THREE.MeshStandardMaterial({ color: 0x6da24e, roughness: 1, flatShading: true }),
    rock: new THREE.MeshStandardMaterial({ color: 0x9aa0a3, roughness: 0.95, flatShading: true }),
    trunk: new THREE.MeshStandardMaterial({ color: 0x7a512d, roughness: 1 }),
    cloud: new THREE.MeshStandardMaterial({
      color: 0xffffff,
      roughness: 1,
      emissive: 0xdfeef7,
      emissiveIntensity: 0.18,
    }),
    gold: new THREE.MeshStandardMaterial({ color: 0xf2c14e, roughness: 0.45, metalness: 0.35 }),
    cork: new THREE.MeshStandardMaterial({ color: 0xc39a67, roughness: 1 }),
    paper: new THREE.MeshStandardMaterial({ color: 0xfaf4e1, roughness: 1 }),
    metal: new THREE.MeshStandardMaterial({ color: 0x7f8c96, roughness: 0.55, metalness: 0.4 }),
  }

  // ---------- geometry ที่ใช้ซ้ำ ----------
  const boxGeometry = new THREE.BoxGeometry(1, 1, 1)
  const cylinderGeometry = new THREE.CylinderGeometry(1, 1, 1, 10)
  const sphereGeometry = new THREE.SphereGeometry(1, 16, 12)
  const icoGeometry = new THREE.IcosahedronGeometry(1, 0)
  const dodecaGeometry = new THREE.DodecahedronGeometry(1, 0)
  const coneGeometry = new THREE.ConeGeometry(1, 1, 6)
  const planeGeometry = new THREE.PlaneGeometry(1, 1)
  const circleGeometry = new THREE.CircleGeometry(1, 40)
  const ringGeometry = new THREE.RingGeometry(0.945, 1, 48)
  const octaGeometry = new THREE.OctahedronGeometry(1, 0)

  // ---------- ท้องฟ้า + หมอก + แสง ----------
  const skyGeometry = new THREE.SphereGeometry(150, 24, 16)
  const skyMaterial = new THREE.ShaderMaterial({
    side: THREE.BackSide,
    depthWrite: false,
    fog: false,
    uniforms: {
      topColor: { value: new THREE.Color(0x5aa9e6) },
      horizonColor: { value: new THREE.Color(0xeaf5d0) },
    },
    vertexShader: `
      varying float vHeight;
      void main() {
        vHeight = normalize(position).y;
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: `
      uniform vec3 topColor;
      uniform vec3 horizonColor;
      varying float vHeight;
      void main() {
        float t = smoothstep(0.0, 0.3, vHeight);
        gl_FragColor = vec4(mix(horizonColor, topColor, t), 1.0);
        #include <colorspace_fragment>
      }
    `,
  })
  const sky = new THREE.Mesh(skyGeometry, skyMaterial)
  sky.name = 'sky'
  group.add(sky)

  const fog = new THREE.Fog(0xd3e9bd, 50, 135)
  scene.fog = fog
  const backgroundColor = new THREE.Color(0xd3e9bd)
  scene.background = backgroundColor

  const hemisphere = new THREE.HemisphereLight(0xd4ecff, 0x4e6f2d, 0.78)
  group.add(hemisphere)

  const sun = new THREE.DirectionalLight(0xfff2d0, 1.6)
  sun.position.set(17, 27, 13)
  sun.target.position.set(0, 0, 6)
  sun.castShadow = true
  // 1536 พอสำหรับเงาที่นุ่มและประหยัด GPU กว่า 2048 (มือถือปิดเงาอยู่แล้ว)
  sun.shadow.mapSize.set(1536, 1536)
  sun.shadow.camera.left = -28
  sun.shadow.camera.right = 28
  sun.shadow.camera.top = 30
  sun.shadow.camera.bottom = -30
  sun.shadow.camera.near = 1
  sun.shadow.camera.far = 80
  sun.shadow.bias = -0.0006
  sun.shadow.normalBias = 0.02
  group.add(sun)
  group.add(sun.target)

  group.add(new THREE.AmbientLight(0xffffff, 0.14))

  // ---------- พื้นหญ้า / ลานตลาด / ทางเดิน ----------
  const ground = addMesh(group, planeGeometry, materials.grass, {
    y: 0,
    sx: 300,
    sy: 300,
    rx: -Math.PI / 2,
    cast: false,
    receive: true,
  })
  ground.name = 'ground'

  addMesh(group, circleGeometry, materials.stone, {
    x: PLAZA.centerX,
    y: PLAZA.y,
    z: PLAZA.centerZ,
    sx: PLAZA.radiusX,
    sy: PLAZA.radiusZ,
    sz: 1,
    rx: -Math.PI / 2,
    cast: false,
    receive: true,
  })

  addMesh(group, ringGeometry, materials.stoneEdge, {
    x: PLAZA.centerX,
    y: PLAZA.y + 0.004,
    z: PLAZA.centerZ,
    sx: PLAZA.radiusX,
    sy: PLAZA.radiusZ,
    sz: 1,
    rx: -Math.PI / 2,
    cast: false,
    receive: false,
  })

  // ทางเดินดินจากประตูสวนลงมาที่ลานตลาด
  addMesh(group, planeGeometry, materials.dirt, {
    x: 0,
    y: 0.012,
    z: 9.35,
    sx: 3.6,
    sy: 3.2,
    sz: 1,
    rx: -Math.PI / 2,
    cast: false,
    receive: true,
  })

  // แปลงดินกลางสวน (แปลงผัก 3D จาก crops.ts วางทับ)
  addMesh(group, planeGeometry, materials.soil, {
    x: originX,
    y: 0.02,
    z: originZ,
    sx: plotCols * plotSpacing + 0.4,
    sy: plotRows * plotSpacing + 0.4,
    sz: 1,
    rx: -Math.PI / 2,
    cast: false,
    receive: true,
  })

  // ร่องดินอ่อน ๆ ตามแถวแปลง
  for (let row = 0; row < plotRows; row += 1) {
    const position = furrowPosition(row * plotCols)
    addMesh(group, boxGeometry, materials.soilDark, {
      x: originX,
      y: 0.028,
      z: position.z,
      sx: plotCols * plotSpacing - 0.3,
      sy: 0.012,
      sz: 0.1,
      cast: false,
      receive: true,
    })
  }
  // ร่องดินตามคอลัมน์ ช่วยแบ่งสายตาแปลงแต่ละช่อง
  for (let col = 0; col < plotCols; col += 1) {
    const position = furrowPosition(col)
    addMesh(group, boxGeometry, materials.soilDark, {
      x: position.x,
      y: 0.027,
      z: originZ,
      sx: 0.08,
      sy: 0.01,
      sz: plotRows * plotSpacing - 0.3,
      cast: false,
      receive: true,
    })
  }

  // กรอบไม้เตี้ยรอบแปลงดิน
  const bedHalfWidth = (plotCols * plotSpacing) / 2 + 0.1
  const bedHalfDepth = (plotRows * plotSpacing) / 2 + 0.1
  addMesh(group, boxGeometry, materials.woodDark, {
    x: originX,
    y: 0.06,
    z: originZ - bedHalfDepth,
    sx: bedHalfWidth * 2 + 0.16,
    sy: 0.12,
    sz: 0.14,
    cast: false,
    receive: true,
  })
  addMesh(group, boxGeometry, materials.woodDark, {
    x: originX,
    y: 0.06,
    z: originZ + bedHalfDepth,
    sx: bedHalfWidth * 2 + 0.16,
    sy: 0.12,
    sz: 0.14,
    cast: false,
    receive: true,
  })
  addMesh(group, boxGeometry, materials.woodDark, {
    x: originX - bedHalfWidth,
    y: 0.06,
    z: originZ,
    sx: 0.14,
    sy: 0.12,
    sz: bedHalfDepth * 2,
    cast: false,
    receive: true,
  })
  addMesh(group, boxGeometry, materials.woodDark, {
    x: originX + bedHalfWidth,
    y: 0.06,
    z: originZ,
    sx: 0.14,
    sy: 0.12,
    sz: bedHalfDepth * 2,
    cast: false,
    receive: true,
  })

  // ---------- รั้วไม้ + ประตูทางเข้า ----------
  const { minX, maxX, minZ, maxZ } = FENCE
  const gateMinX = -GATE.halfWidth
  const gateMaxX = GATE.halfWidth
  const postGeometry = new THREE.BoxGeometry(1, 1, 1)

  function addFencePost(x: number, z: number, height = FENCE.height, thickness = FENCE.thickness) {
    addMesh(group, postGeometry, materials.woodDark, {
      x,
      y: height / 2,
      z,
      sx: thickness,
      sy: height,
      sz: thickness,
    })
  }

  function addRailAlongX(z: number, x1: number, x2: number, height: number) {
    addMesh(group, boxGeometry, materials.wood, {
      x: (x1 + x2) / 2,
      y: height,
      z,
      sx: Math.abs(x2 - x1),
      sy: 0.12,
      sz: 0.1,
    })
  }

  function addRailAlongZ(x: number, z1: number, z2: number, height: number) {
    addMesh(group, boxGeometry, materials.wood, {
      x,
      y: height,
      z: (z1 + z2) / 2,
      sx: 0.1,
      sy: 0.12,
      sz: Math.abs(z2 - z1),
    })
  }

  // ราว 2 ชั้น
  for (const height of [0.36, 0.72]) {
    addRailAlongX(minZ, minX, maxX, height)
    addRailAlongX(maxZ, minX, gateMinX, height)
    addRailAlongX(maxZ, gateMaxX, maxX, height)
    addRailAlongZ(minX, minZ, maxZ, height)
    addRailAlongZ(maxX, minZ, maxZ, height)
  }

  // เสารั้วทุกช่วง ~2 เมตร
  const postSpacing = 2.05
  const xCount = Math.round((maxX - minX) / postSpacing)
  for (let i = 0; i <= xCount; i += 1) {
    const x = minX + ((maxX - minX) * i) / xCount
    addFencePost(x, minZ)
    if (Math.abs(x) > GATE.halfWidth + 0.12) addFencePost(x, maxZ)
  }
  const zCount = Math.round((maxZ - minZ) / postSpacing)
  for (let i = 0; i <= zCount; i += 1) {
    const z = minZ + ((maxZ - minZ) * i) / zCount
    addFencePost(minX, z)
    addFencePost(maxX, z)
  }

  // เสาประตูสูง + คาน + ป้ายทางเข้า
  const gatePostX = GATE.halfWidth + 0.16
  for (const x of [-gatePostX, gatePostX]) {
    addMesh(group, postGeometry, materials.woodDark, {
      x,
      y: GATE.postHeight / 2,
      z: maxZ,
      sx: 0.22,
      sy: GATE.postHeight,
      sz: 0.22,
    })
    addMesh(group, sphereGeometry, materials.gold, {
      x,
      y: GATE.postHeight + 0.06,
      z: maxZ,
      sx: 0.16,
      sy: 0.16,
      sz: 0.16,
    })
  }
  addMesh(group, boxGeometry, materials.wood, {
    x: 0,
    y: GATE.postHeight,
    z: maxZ,
    sx: (gatePostX + 0.16) * 2,
    sy: 0.18,
    sz: 0.2,
  })
  addMesh(group, boxGeometry, materials.woodLight, {
    x: 0,
    y: GATE.postHeight - 0.48,
    z: maxZ + 0.02,
    sx: 1.8,
    sy: 0.72,
    sz: 0.1,
  })
  // ลายป้าย: วงกลมสีทอง + ใบไม้ (ไม่มีตัวอักษร 3D)
  addMesh(group, cylinderGeometry, materials.gold, {
    x: 0,
    y: GATE.postHeight - 0.48,
    z: maxZ + 0.075,
    sx: 0.2,
    sy: 0.045,
    sz: 0.2,
    rx: Math.PI / 2,
  })
  addMesh(group, sphereGeometry, materials.leafA, {
    x: -0.32,
    y: GATE.postHeight - 0.6,
    z: maxZ + 0.075,
    sx: 0.13,
    sy: 0.07,
    sz: 0.05,
    rz: 0.45,
  })
  addMesh(group, sphereGeometry, materials.leafA, {
    x: 0.32,
    y: GATE.postHeight - 0.36,
    z: maxZ + 0.075,
    sx: 0.13,
    sy: 0.07,
    sz: 0.05,
    rz: -0.45,
  })

  // กล่องชนรั้ว (เว้นช่องประตู)
  const fencePad = 0.16
  colliders.push(
    { minX: minX - fencePad, maxX: maxX + fencePad, minZ: minZ - fencePad, maxZ: minZ + fencePad },
    { minX: minX - fencePad, maxX: gateMinX, minZ: maxZ - fencePad, maxZ: maxZ + fencePad },
    { minX: gateMaxX, maxX: maxX + fencePad, minZ: maxZ - fencePad, maxZ: maxZ + fencePad },
    { minX: minX - fencePad, maxX: minX + fencePad, minZ: minZ - fencePad, maxZ: maxZ + fencePad },
    { minX: maxX - fencePad, maxX: maxX + fencePad, minZ: minZ - fencePad, maxZ: maxZ + fencePad },
  )

  // ---------- ต้นไม้ประดับ ----------
  const treeSpots: Array<[number, number, number, number]> = [
    [-16, -12, 1.0, 0],
    [15, -12, 1.15, 1],
    [-20, -4, 1.3, 2],
    [20, -2, 1.1, 0],
    [-19, 6, 1.15, 1],
    [19, 7, 1.0, 2],
    [-16.5, 16, 1.2, 0],
    [16.5, 19, 1.15, 1],
    [-14, 26, 1.1, 2],
    [14, 27, 1.2, 0],
    [-6, -15, 0.95, 1],
    [7, -15, 1.15, 2],
    [-22, 13, 0.9, 0],
    [22, 12, 1.2, 1],
    [-17.5, 24, 0.95, 2],
    [17.5, 26, 1.0, 0],
  ]
  const leafMaterials = [materials.leafA, materials.leafB, materials.leafC]

  for (const [x, z, scale, tone] of treeSpots) {
    const tree = new THREE.Group()
    tree.position.set(x, 0, z)
    tree.scale.setScalar(scale)

    addMesh(tree, cylinderGeometry, materials.trunk, {
      y: 0.8,
      sx: 0.17,
      sy: 1.6,
      sz: 0.17,
    })
    addMesh(tree, cylinderGeometry, materials.trunk, {
      y: 1.6,
      x: 0.22,
      z: 0.1,
      sx: 0.08,
      sy: 0.8,
      sz: 0.08,
      rz: -0.5,
    })

    const crown = new THREE.Group()
    crown.position.y = 1.8
    addMesh(crown, icoGeometry, leafMaterials[tone], {
      y: 0.25,
      sx: 0.98,
      sy: 0.92,
      sz: 0.98,
    })
    addMesh(crown, icoGeometry, leafMaterials[(tone + 1) % 3], {
      x: 0.5,
      y: 0.62,
      z: 0.18,
      sx: 0.66,
      sy: 0.7,
      sz: 0.66,
    })
    addMesh(crown, icoGeometry, leafMaterials[(tone + 2) % 3], {
      x: -0.45,
      y: 0.7,
      z: -0.2,
      sx: 0.58,
      sy: 0.62,
      sz: 0.58,
    })
    tree.add(crown)
    dynamicRoots.add(crown)

    group.add(tree)
    swaying.push({
      object: crown,
      phase: random() * Math.PI * 2,
      amount: 0.025,
    })

    const half = 0.5 * scale
    colliders.push({ minX: x - half, maxX: x + half, minZ: z - half, maxZ: z + half })
  }

  // ---------- พุ่มไม้และก้อนหิน ----------
  const bushSpots: Array<[number, number, number]> = [
    [-8.3, -6.9, 1.0],
    [8.3, -6.9, 0.9],
    [-8.3, 6.9, 0.85],
    [8.3, 6.9, 0.95],
    [-13.5, 9.5, 0.8],
    [13.5, 9.3, 0.75],
    [-6.5, 27.5, 1.0],
    [7, 28, 0.85],
  ]

  for (const [x, z, scale] of bushSpots) {
    const bush = new THREE.Group()
    bush.position.set(x, 0, z)
    bush.scale.setScalar(scale)
    addMesh(bush, icoGeometry, materials.leafB, {
      y: 0.48,
      sx: 0.62,
      sy: 0.52,
      sz: 0.62,
    })
    addMesh(bush, icoGeometry, materials.leafA, {
      x: 0.42,
      y: 0.38,
      z: 0.18,
      sx: 0.42,
      sy: 0.38,
      sz: 0.42,
    })
    addMesh(bush, icoGeometry, materials.leafC, {
      x: -0.38,
      y: 0.34,
      z: -0.12,
      sx: 0.38,
      sy: 0.34,
      sz: 0.38,
    })
    group.add(bush)

    if (scale >= 0.8) {
      const half = 0.58 * scale
      colliders.push({ minX: x - half, maxX: x + half, minZ: z - half, maxZ: z + half })
    }
  }

  const rockSpots: Array<[number, number, number]> = [
    [-12.6, 8.4, 0.6],
    [12.8, 8.8, 0.5],
    [-19, 21, 0.8],
    [20, 23, 0.7],
    [-21, -9, 0.65],
    [21.5, -6, 0.55],
    [4.6, -16.5, 0.75],
  ]

  for (const [x, z, scale] of rockSpots) {
    const rock = addMesh(group, dodecaGeometry, materials.rock, {
      x,
      y: scale * 0.36,
      z,
      sx: scale,
      sy: scale * 0.7,
      sz: scale * 0.85,
      ry: random() * Math.PI,
    })
    rock.name = 'rock'
    const half = scale * 0.55
    colliders.push({ minX: x - half, maxX: x + half, minZ: z - half, maxZ: z + half })
  }

  // ---------- กระจุกหญ้าและดอกไม้ (InstancedMesh) ----------
  const grassGeometry = new THREE.ConeGeometry(0.09, 0.36, 4)
  const grassMaterial = new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 1 })
  const grassCount = 260
  const grassTufts = new THREE.InstancedMesh(grassGeometry, grassMaterial, grassCount)
  grassTufts.castShadow = false
  grassTufts.receiveShadow = false
  const dummy = new THREE.Object3D()
  const tuftColor = new THREE.Color()
  let placedTufts = 0
  let attempts = 0
  while (placedTufts < grassCount && attempts < 4000) {
    attempts += 1
    const x = -23 + random() * 46
    const z = -17 + random() * 46
    const inGarden =
      x > FENCE.minX - 0.9 && x < FENCE.maxX + 0.9 && z > FENCE.minZ - 0.9 && z < FENCE.maxZ + 0.9
    const onPlaza = plazaDistance(x, z) < 1.12
    const nearStall = MARKET_STALLS.some(
      (stall) => Math.abs(x - stall.x) < 3.4 && Math.abs(z - stall.z) < 3.4,
    )
    if (inGarden || onPlaza || nearStall) continue

    dummy.position.set(x, 0.16 + random() * 0.05, z)
    dummy.rotation.set(0, random() * Math.PI * 2, (random() - 0.5) * 0.35)
    const scale = 0.7 + random() * 0.9
    dummy.scale.set(scale, scale, scale)
    dummy.updateMatrix()
    grassTufts.setMatrixAt(placedTufts, dummy.matrix)
    tuftColor.setHSL(0.24 + random() * 0.06, 0.5 + random() * 0.18, 0.34 + random() * 0.14)
    grassTufts.setColorAt(placedTufts, tuftColor)
    placedTufts += 1
  }
  grassTufts.count = placedTufts
  grassTufts.instanceMatrix.needsUpdate = true
  if (grassTufts.instanceColor) grassTufts.instanceColor.needsUpdate = true
  group.add(grassTufts)

  const stemGeometry = new THREE.CylinderGeometry(0.016, 0.02, 0.3, 5)
  const stemMaterial = new THREE.MeshStandardMaterial({ color: 0x4c8b32, roughness: 1 })
  const flowerGeometry = new THREE.IcosahedronGeometry(0.085, 0)
  const flowerMaterial = new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.9 })
  const flowerCount = 90
  const stems = new THREE.InstancedMesh(stemGeometry, stemMaterial, flowerCount)
  const flowers = new THREE.InstancedMesh(flowerGeometry, flowerMaterial, flowerCount)
  stems.castShadow = false
  flowers.castShadow = false
  const flowerPalette = [0xf472b6, 0xfacc15, 0xf87171, 0xa78bfa, 0xfb923c, 0xfdf2f8]
  let placedFlowers = 0
  attempts = 0
  while (placedFlowers < flowerCount && attempts < 5000) {
    attempts += 1
    const x = -21 + random() * 42
    const z = -16 + random() * 44
    const inGarden =
      x > FENCE.minX - 0.4 && x < FENCE.maxX + 0.4 && z > FENCE.minZ - 0.4 && z < FENCE.maxZ + 0.4
    const onPlaza = plazaDistance(x, z) < 1.02
    const nearStall = MARKET_STALLS.some(
      (stall) => Math.abs(x - stall.x) < 3.2 && Math.abs(z - stall.z) < 3.2,
    )
    if (inGarden || onPlaza || nearStall) continue

    const height = 0.24 + random() * 0.14
    dummy.position.set(x, height / 2, z)
    dummy.rotation.set(0, 0, (random() - 0.5) * 0.25)
    dummy.scale.set(1, height / 0.3, 1)
    dummy.updateMatrix()
    stems.setMatrixAt(placedFlowers, dummy.matrix)

    dummy.position.set(x, height + 0.02, z)
    dummy.rotation.set(random() * Math.PI, random() * Math.PI, 0)
    dummy.scale.setScalar(0.8 + random() * 0.7)
    dummy.updateMatrix()
    flowers.setMatrixAt(placedFlowers, dummy.matrix)
    tuftColor.setHex(flowerPalette[Math.floor(random() * flowerPalette.length)])
    flowers.setColorAt(placedFlowers, tuftColor)
    placedFlowers += 1
  }
  stems.count = placedFlowers
  flowers.count = placedFlowers
  stems.instanceMatrix.needsUpdate = true
  flowers.instanceMatrix.needsUpdate = true
  if (flowers.instanceColor) flowers.instanceColor.needsUpdate = true
  group.add(stems, flowers)

  // ---------- แผงร้าน 6 จุด ----------
  function createStall(spec: StallSpec): THREE.Group {
    const stall = new THREE.Group()
    stall.position.set(spec.x, 0, spec.z)
    stall.rotation.y = spec.yaw
    stall.name = `stall-${spec.id}`

    const roofTexture = makeStripeTexture(spec.color)
    const roofMaterial = new THREE.MeshStandardMaterial({ map: roofTexture, roughness: 0.85 })
    const accent = new THREE.MeshStandardMaterial({ color: spec.color, roughness: 0.8 })
    const signMaterial = new THREE.MeshStandardMaterial({ color: spec.signColor, roughness: 0.9 })

    // ฐานไม้
    addMesh(stall, boxGeometry, materials.woodDark, {
      y: 0.08,
      sx: 4.2,
      sy: 0.16,
      sz: 2.8,
      receive: true,
    })

    // เคาน์เตอร์ด้านหน้า (local +Z)
    addMesh(stall, boxGeometry, materials.wood, {
      y: 0.56,
      z: 0.78,
      sx: 3.3,
      sy: 0.72,
      sz: 0.7,
    })
    addMesh(stall, boxGeometry, materials.woodLight, {
      y: 0.96,
      z: 0.78,
      sx: 3.5,
      sy: 0.1,
      sz: 0.86,
    })
    addMesh(stall, boxGeometry, accent, {
      y: 0.42,
      z: 1.14,
      sx: 2.9,
      sy: 0.16,
      sz: 0.04,
    })

    // เสา 4 ต้น
    for (const px of [-1.85, 1.85]) {
      for (const pz of [-1.18, 1.18]) {
        addMesh(stall, boxGeometry, materials.woodDark, {
          x: px,
          y: 1.16,
          z: pz,
          sx: 0.14,
          sy: 2.32,
          sz: 0.14,
        })
      }
    }

    // หลังคาไม้ลายทาง
    addMesh(stall, boxGeometry, roofMaterial, {
      y: 2.36,
      z: 0.02,
      sx: 4.4,
      sy: 0.16,
      sz: 3,
      receive: true,
    })
    addMesh(stall, boxGeometry, materials.woodDark, {
      y: 2.26,
      z: 0.02,
      sx: 4.3,
      sy: 0.08,
      sz: 2.9,
    })
    // ชายคาด้านหน้า
    addMesh(stall, boxGeometry, accent, {
      y: 2.2,
      z: 1.48,
      sx: 4.4,
      sy: 0.34,
      sz: 0.08,
    })

    // ป้ายไม้ด้านหน้า (ไม่มีตัวอักษร 3D)
    addMesh(stall, boxGeometry, signMaterial, {
      y: 1.88,
      z: 1.2,
      sx: 2.2,
      sy: 0.52,
      sz: 0.08,
    })
    addMesh(stall, boxGeometry, materials.woodDark, {
      y: 1.88,
      z: 1.16,
      sx: 2.32,
      sy: 0.62,
      sz: 0.05,
    })
    addMesh(stall, cylinderGeometry, accent, {
      y: 1.9,
      z: 1.26,
      sx: 0.15,
      sy: 0.03,
      sz: 0.15,
      rx: Math.PI / 2,
    })
    for (const offset of [-0.28, 0.28]) {
      addMesh(stall, boxGeometry, materials.wood, {
        x: offset,
        y: 1.9,
        z: 1.26,
        sx: 0.42,
        sy: 0.05,
        sz: 0.02,
      })
    }

    // ของตกแต่งตามชนิดร้าน
    if (spec.id === 'seeds' || spec.id === 'produce') {
      const bagColor = spec.id === 'seeds' ? 0x74b84a : 0xe8a33d
      for (const x of [-1, 0, 1]) {
        addMesh(stall, boxGeometry, materials.woodLight, {
          x,
          y: 1.1,
          z: 0.78,
          sx: 0.6,
          sy: 0.28,
          sz: 0.5,
        })
        const goods = new THREE.MeshStandardMaterial({ color: bagColor, roughness: 0.9 })
        addMesh(stall, sphereGeometry, goods, {
          x,
          y: 1.32,
          z: 0.78,
          sx: 0.2,
          sy: 0.18,
          sz: 0.2,
        })
      }
    } else if (spec.id === 'tools') {
      addMesh(stall, cylinderGeometry, materials.metal, {
        x: -0.8,
        y: 1.15,
        z: 0.78,
        sx: 0.26,
        sy: 0.4,
        sz: 0.26,
      })
      addMesh(stall, boxGeometry, materials.woodDark, {
        x: 0.8,
        y: 1.14,
        z: 0.78,
        sx: 0.7,
        sy: 0.24,
        sz: 0.5,
      })
      addMesh(stall, cylinderGeometry, materials.metal, {
        x: 0.15,
        y: 1.2,
        z: 0.78,
        sx: 0.18,
        sy: 0.36,
        sz: 0.18,
      })
    } else if (spec.id === 'orders' || spec.id === 'quests') {
      addMesh(stall, boxGeometry, materials.cork, {
        y: 1.62,
        z: -0.68,
        sx: 3.1,
        sy: 1.6,
        sz: 0.1,
      })
      addMesh(stall, boxGeometry, materials.woodDark, {
        y: 1.62,
        z: -0.72,
        sx: 3.28,
        sy: 1.78,
        sz: 0.06,
      })
      for (let i = 0; i < 4; i += 1) {
        addMesh(stall, boxGeometry, materials.paper, {
          x: -0.9 + i * 0.6,
          y: 1.5 + (i % 2) * 0.35,
          z: -0.6,
          sx: 0.42,
          sy: 0.52,
          sz: 0.02,
          rz: (i % 2 === 0 ? -1 : 1) * 0.06,
        })
      }
      if (spec.id === 'quests') {
        addMesh(stall, octaGeometry, materials.gold, {
          x: 0,
          y: 2.02,
          z: -0.6,
          sx: 0.2,
          sy: 0.24,
          sz: 0.08,
        })
      }
    } else if (spec.id === 'upgrade') {
      addMesh(stall, boxGeometry, materials.woodDark, {
        x: -0.6,
        y: 1.15,
        z: 0.78,
        sx: 1.1,
        sy: 0.3,
        sz: 0.6,
      })
      addMesh(stall, cylinderGeometry, materials.gold, {
        x: 0.7,
        y: 1.2,
        z: 0.78,
        sx: 0.3,
        sy: 0.12,
        sz: 0.3,
      })
      addMesh(stall, cylinderGeometry, materials.metal, {
        x: 0.7,
        y: 1.3,
        z: 0.78,
        sx: 0.12,
        sy: 0.22,
        sz: 0.12,
      })
    }

    group.add(stall)
    colliders.push(stallCollider(spec))
    return stall
  }

  for (const spec of MARKET_STALLS) createStall(spec)

  // ---------- เนินเขาไกล ๆ และเมฆ ----------
  const hills: Array<[number, number, number, number, number]> = [
    [-54, -4, -8, 32, 24],
    [52, -5, 10, 28, 22],
    [4, -6, -55, 38, 27],
  ]
  for (const [x, y, z, sx, sz] of hills) {
    addMesh(group, sphereGeometry, materials.hill, {
      x,
      y,
      z,
      sx,
      sy: 11,
      sz,
      cast: false,
    })
  }

  for (let i = 0; i < 6; i += 1) {
    const cloud = new THREE.Group()
    cloud.position.set(-38 + random() * 76, 22 + random() * 10, -22 + random() * 54)
    const puffCount = 3
    for (let p = 0; p < puffCount; p += 1) {
      addMesh(cloud, sphereGeometry, materials.cloud, {
        x: (p - 1) * 2.6,
        y: (p % 2) * 0.5,
        z: (p % 2 === 0 ? -0.6 : 0.6),
        sx: 2.6 + p * 0.3,
        sy: 1.1,
        sz: 1.7,
        cast: false,
      })
    }
    group.add(cloud)
    dynamicRoots.add(cloud)
    drifters.push({ object: cloud, speed: 0.35 + random() * 0.35 })
  }

  // ---------- รวม mesh นิ่งที่ใช้ geometry/material เดียวกันเป็น InstancedMesh ----------
  // ลด draw call ของรั้ว ต้นไม้ พุ่มไม้ แผงร้าน และเนินเขา โดยไม่กระทบวัตถุที่เคลื่อนไหว
  batchStatics()

  function isInsideDynamic(object: THREE.Object3D): boolean {
    let node: THREE.Object3D | null = object
    while (node && node !== group) {
      if (dynamicRoots.has(node)) return true
      node = node.parent
    }
    return false
  }

  function batchStatics(): void {
    group.updateMatrixWorld(true)

    interface Bucket {
      geometry: THREE.BufferGeometry
      material: THREE.Material
      castShadow: boolean
      receiveShadow: boolean
      matrices: THREE.Matrix4[]
      meshes: THREE.Mesh[]
    }

    const buckets = new Map<string, Bucket>()
    group.traverse((object) => {
      const mesh = object as THREE.Mesh
      if (!mesh.isMesh) return
      if ((object as unknown as THREE.InstancedMesh).isInstancedMesh) return
      if (object === sky) return
      const material = mesh.material
      if (Array.isArray(material)) return
      if (isInsideDynamic(object)) return

      const castShadow = mesh.castShadow
      const receiveShadow = mesh.receiveShadow
      const key = `${mesh.geometry.uuid}|${material.uuid}|${castShadow ? 1 : 0}|${receiveShadow ? 1 : 0}`
      let bucket = buckets.get(key)
      if (!bucket) {
        bucket = {
          geometry: mesh.geometry,
          material,
          castShadow,
          receiveShadow,
          matrices: [],
          meshes: [],
        }
        buckets.set(key, bucket)
      }
      bucket.matrices.push(mesh.matrixWorld.clone())
      bucket.meshes.push(mesh)
    })

    for (const bucket of buckets.values()) {
      if (bucket.matrices.length < 2) continue
      const instanced = new THREE.InstancedMesh(
        bucket.geometry,
        bucket.material,
        bucket.matrices.length,
      )
      instanced.castShadow = bucket.castShadow
      instanced.receiveShadow = bucket.receiveShadow
      for (let i = 0; i < bucket.matrices.length; i += 1) {
        instanced.setMatrixAt(i, bucket.matrices[i])
      }
      instanced.instanceMatrix.needsUpdate = true
      instanced.computeBoundingSphere()
      group.add(instanced)
      for (const mesh of bucket.meshes) mesh.removeFromParent()
    }
  }

  let elapsed = 0
  let disposed = false

  return {
    group,
    colliders,
    update(dt) {
      if (disposed || reduceMotion) return
      elapsed += dt
      for (const item of swaying) {
        item.object.rotation.z = Math.sin(elapsed * 0.85 + item.phase) * item.amount
        item.object.rotation.x = Math.cos(elapsed * 0.6 + item.phase) * item.amount * 0.6
      }
      for (const cloud of drifters) {
        cloud.object.position.x += cloud.speed * dt
        if (cloud.object.position.x > 60) cloud.object.position.x = -60
      }
    },
    dispose() {
      if (disposed) return
      disposed = true
      group.removeFromParent()

      const geometries = new Set<THREE.BufferGeometry>()
      const materialsToDispose = new Set<THREE.Material>()
      const textures = new Set<THREE.Texture>()

      group.traverse((object) => {
        const mesh = object as THREE.Mesh
        if (mesh.isMesh) {
          if (mesh.geometry) geometries.add(mesh.geometry)
          const meshMaterial = mesh.material
          const list = Array.isArray(meshMaterial) ? meshMaterial : [meshMaterial]
          for (const material of list) {
            if (!material) continue
            materialsToDispose.add(material)
            const record = material as unknown as Record<string, unknown>
            for (const key of [
              'map',
              'normalMap',
              'roughnessMap',
              'metalnessMap',
              'emissiveMap',
              'alphaMap',
              'aoMap',
              'bumpMap',
              'displacementMap',
            ]) {
              const value = record[key]
              if (value instanceof THREE.Texture) textures.add(value)
            }
          }
        }
      })

      for (const texture of textures) texture.dispose()
      for (const material of materialsToDispose) material.dispose()
      for (const geometry of geometries) geometry.dispose()

      if (scene.fog === fog) scene.fog = null
      if (scene.background === backgroundColor) scene.background = null
    },
  }
}
