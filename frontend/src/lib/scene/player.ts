// ตัวละครผู้เล่น low-poly สร้างจาก primitive ทั้งหมด
// เดินได้ด้วย animation แกว่งแขน/ขา และพกบัวรดน้ำ (แสดงเมื่อซื้อแล้ว)

import * as THREE from 'three'

export interface PlayerAvatar {
  group: THREE.Group
  /** อัปเดต animation — speed คือความเร็วเดินจริง (เมตร/วินาที) */
  update(dt: number, speed: number): void
  /** แสดง/ซ่อนบัวรดน้ำในมือขวา */
  setHoldingCan(holding: boolean): void
  isHoldingCan(): boolean
  dispose(): void
}

function material(color: number, extra: THREE.MeshStandardMaterialParameters = {}) {
  return new THREE.MeshStandardMaterial({ color, roughness: 0.85, metalness: 0, ...extra })
}

export function createPlayer(): PlayerAvatar {
  const group = new THREE.Group()
  group.name = 'player'
  group.rotation.y = Math.PI

  // เงาใต้ตัวแบบนุ่ม ๆ ช่วยให้เห็นตำแหน่งตอนปิด shadow map (มือถือ)
  const blob = new THREE.Mesh(
    new THREE.CircleGeometry(0.42, 24),
    new THREE.MeshBasicMaterial({
      color: 0x0b2e14,
      transparent: true,
      opacity: 0.22,
      depthWrite: false,
    }),
  )
  blob.rotation.x = -Math.PI / 2
  blob.position.y = 0.025
  group.add(blob)

  const skin = material(0xf2c49a)
  const overalls = material(0x3f6fb5)
  const shirt = material(0x2f9e44)
  const boot = material(0x5c3a1e)
  const straw = material(0xe3b96b, { flatShading: true })
  const hatBand = material(0xc0392b)
  const hair = material(0x4a2c17)
  const eye = material(0x1b1b1b, { roughness: 0.4 })
  const metal = material(0x4a90c2, { roughness: 0.5, metalness: 0.25 })

  // ---------- ขา ----------
  const legGeometry = new THREE.BoxGeometry(0.18, 0.52, 0.22)
  const footGeometry = new THREE.BoxGeometry(0.2, 0.14, 0.3)

  function makeLeg(x: number): THREE.Group {
    const pivot = new THREE.Group()
    pivot.position.set(x, 0.62, 0)
    const leg = new THREE.Mesh(legGeometry, overalls)
    leg.position.y = -0.26
    const foot = new THREE.Mesh(footGeometry, boot)
    foot.position.set(0, -0.55, 0.05)
    pivot.add(leg, foot)
    return pivot
  }

  const leftLeg = makeLeg(-0.14)
  const rightLeg = makeLeg(0.14)
  group.add(leftLeg, rightLeg)

  // ---------- ลำตัว (ขยับขึ้นลงตอนเดิน) ----------
  const bodyRoot = new THREE.Group()
  group.add(bodyRoot)

  const torso = new THREE.Mesh(new THREE.CapsuleGeometry(0.27, 0.38, 4, 10), shirt)
  torso.position.y = 1.06
  bodyRoot.add(torso)

  const bib = new THREE.Mesh(new THREE.BoxGeometry(0.34, 0.36, 0.08), overalls)
  bib.position.set(0, 1.02, 0.235)
  bodyRoot.add(bib)

  const strapGeometry = new THREE.BoxGeometry(0.08, 0.3, 0.06)
  const strapLeft = new THREE.Mesh(strapGeometry, overalls)
  strapLeft.position.set(-0.13, 1.28, 0.22)
  strapLeft.rotation.x = -0.16
  const strapRight = new THREE.Mesh(strapGeometry, overalls)
  strapRight.position.set(0.13, 1.28, 0.22)
  strapRight.rotation.x = -0.16
  bodyRoot.add(strapLeft, strapRight)

  const neck = new THREE.Mesh(new THREE.CylinderGeometry(0.09, 0.1, 0.12, 8), skin)
  neck.position.y = 1.47
  bodyRoot.add(neck)

  const head = new THREE.Mesh(new THREE.SphereGeometry(0.26, 20, 14), skin)
  head.position.y = 1.66
  head.scale.set(1, 1.06, 0.95)
  bodyRoot.add(head)

  // ผมด้านหลัง/ข้าง
  const hairBack = new THREE.Mesh(new THREE.SphereGeometry(0.265, 16, 12), hair)
  hairBack.position.set(0, 1.71, -0.035)
  hairBack.scale.set(1.02, 0.9, 0.92)
  bodyRoot.add(hairBack)

  // ตา + จมูก (ด้านหน้า local +Z)
  const eyeGeometry = new THREE.SphereGeometry(0.034, 8, 6)
  const eyeLeft = new THREE.Mesh(eyeGeometry, eye)
  eyeLeft.position.set(-0.09, 1.68, 0.225)
  const eyeRight = new THREE.Mesh(eyeGeometry, eye)
  eyeRight.position.set(0.09, 1.68, 0.225)
  const nose = new THREE.Mesh(new THREE.SphereGeometry(0.045, 8, 6), skin)
  nose.position.set(0, 1.62, 0.255)
  bodyRoot.add(eyeLeft, eyeRight, nose)

  // หมวกฟาง
  const brim = new THREE.Mesh(new THREE.CylinderGeometry(0.43, 0.45, 0.05, 18), straw)
  brim.position.y = 1.86
  const crown = new THREE.Mesh(new THREE.CylinderGeometry(0.24, 0.29, 0.2, 14), straw)
  crown.position.y = 1.97
  const band = new THREE.Mesh(new THREE.CylinderGeometry(0.245, 0.29, 0.06, 14), hatBand)
  band.position.y = 1.9
  bodyRoot.add(brim, crown, band)

  // ---------- แขน ----------
  const armGeometry = new THREE.BoxGeometry(0.13, 0.42, 0.15)
  const handGeometry = new THREE.SphereGeometry(0.085, 10, 8)

  function makeArm(x: number): THREE.Group {
    const pivot = new THREE.Group()
    pivot.position.set(x, 1.32, 0)
    const arm = new THREE.Mesh(armGeometry, shirt)
    arm.position.y = -0.2
    const hand = new THREE.Mesh(handGeometry, skin)
    hand.position.y = -0.44
    pivot.add(arm, hand)
    return pivot
  }

  const leftArm = makeArm(-0.34)
  const rightArm = makeArm(0.34)
  bodyRoot.add(leftArm, rightArm)

  // ---------- บัวรดน้ำ (ซ่อนไว้ก่อน) ----------
  const can = new THREE.Group()
  can.name = 'watering-can'
  can.position.set(0.06, -0.46, 0.08)
  can.rotation.z = 0.08

  const canBody = new THREE.Mesh(new THREE.CylinderGeometry(0.12, 0.13, 0.22, 12), metal)
  const canTop = new THREE.Mesh(new THREE.SphereGeometry(0.12, 12, 8), metal)
  canTop.position.y = 0.1
  canTop.scale.set(1, 0.35, 1)
  const spout = new THREE.Mesh(new THREE.CylinderGeometry(0.026, 0.04, 0.3, 8), metal)
  spout.position.set(0.14, 0.03, 0.12)
  spout.rotation.z = -0.85
  spout.rotation.x = 0.45
  const spoutHead = new THREE.Mesh(new THREE.CylinderGeometry(0.06, 0.04, 0.06, 8), metal)
  spoutHead.position.set(0.25, 0.11, 0.19)
  spoutHead.rotation.z = -0.85
  const handle = new THREE.Mesh(new THREE.TorusGeometry(0.1, 0.018, 6, 12, Math.PI), metal)
  handle.position.set(-0.1, 0.02, 0)
  handle.rotation.set(0, Math.PI / 2, Math.PI / 2)
  can.add(canBody, canTop, spout, spoutHead, handle)
  can.visible = false
  rightArm.add(can)

  // ให้ตัวละครและบัวรดน้ำทอดเงาลงพื้น
  group.traverse((object) => {
    const mesh = object as THREE.Mesh
      if (mesh.isMesh && mesh !== blob) {
      mesh.castShadow = true
      mesh.receiveShadow = false
    }
  })

  let walkPhase = 0
  let walkBlend = 0
  let idleTime = 0
  let holdingCan = false

  const avatar: PlayerAvatar = {
    group,
    update(dt, speed) {
      idleTime += dt
      const targetBlend = Math.min(1, Math.max(0, speed / 3.2))
      const blendRate = 1 - Math.exp(-dt * 9)
      walkBlend += (targetBlend - walkBlend) * blendRate

      if (speed > 0.08) {
        walkPhase += dt * (6.2 + speed * 1.1)
      } else {
        // ค่อย ๆ หยุดแกว่ง แล้วกลับไปหายใจเบา ๆ
        walkPhase += dt * 1.6
      }

      const swing = Math.sin(walkPhase) * 0.62 * walkBlend
      leftLeg.rotation.x = swing
      rightLeg.rotation.x = -swing
      leftArm.rotation.x = -swing * 0.85
      rightArm.rotation.x = swing * 0.85
      leftArm.rotation.z = 0.05
      rightArm.rotation.z = -0.05

      if (group.position.y > 0) {
        leftLeg.rotation.x = -0.36
        rightLeg.rotation.x = 0.13
        leftArm.rotation.x = -0.35
        rightArm.rotation.x = -0.19
      }

      const bob = Math.abs(Math.sin(walkPhase)) * 0.035 * walkBlend
      const breath = Math.sin(idleTime * 1.8) * 0.008 * (1 - walkBlend)
      bodyRoot.position.y = bob + breath
      bodyRoot.rotation.z = Math.sin(walkPhase) * 0.015 * walkBlend

      // ให้เงาอยู่บนพื้นขณะกระโดด
      blob.position.y = 0.025 - group.position.y
    },
    setHoldingCan(value) {
      holdingCan = value
      can.visible = value
    },
    isHoldingCan() {
      return holdingCan
    },
    dispose() {
      group.removeFromParent()
      const geometries = new Set<THREE.BufferGeometry>()
      const materials = new Set<THREE.Material>()
      group.traverse((object) => {
        const mesh = object as THREE.Mesh
        if (mesh.isMesh) {
          if (mesh.geometry) geometries.add(mesh.geometry)
          const meshMaterial = mesh.material
          if (Array.isArray(meshMaterial)) {
            for (const item of meshMaterial) materials.add(item)
          } else if (meshMaterial) {
            materials.add(meshMaterial)
          }
        }
      })
      for (const geometry of geometries) geometry.dispose()
      for (const item of materials) item.dispose()
      can.clear()
    },
  }

  return avatar
}
