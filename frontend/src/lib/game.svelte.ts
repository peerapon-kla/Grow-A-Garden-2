// Store กลางของเกม (Svelte 5 runes)
// backend เป็นเจ้าของ state จริงเสมอ — ที่นี่เก็บสำเนาไว้แสดงผล + ส่ง action
import * as api from './api'
import type {
  Action,
  Bootstrap,
  EquipmentDef,
  EventKind,
  FarmLayout,
  GameConfig,
  GameEvent,
  GameState,
  Plant,
  UpgradeDef,
} from './types'
import type { StationId } from './stationMeta'

export type { StationId } from './stationMeta'

export interface Toast {
  id: number
  kind: EventKind
  text: string
  icon: string
  plantId?: string
}

let toastSeq = 0
const POLL_INTERVAL = 1000

class GameStore {
  // --- ข้อมูลจาก backend ---
  state = $state<GameState | null>(null)
  plants = $state<Plant[]>([])
  groups = $state<string[]>([])
  upgrades = $state<UpgradeDef[]>([])
  equipmentDefs = $state<EquipmentDef[]>([])
  farmLayout = $state<FarmLayout | null>(null)
  config = $state<GameConfig | null>(null)

  // --- สถานะ UI ---
  tool = $state<string>('water')
  shopGroup = $state<string>('ทั้งหมด')
  shopQuery = $state('')
  onlyUnlocked = $state(false)
  toasts = $state<Toast[]>([])
  showHelp = $state(false)
  /** แผงร้านที่เปิดอยู่ (null = ไม่ได้เปิดแผงไหน) */
  station = $state<StationId | null>(null)
  /** กำลังโหมดวางสปริงเกอร์ในสวนหรือไม่ */
  placingSprinkler = $state(false)

  // --- สถานะการเชื่อมต่อ ---
  loading = $state(true)
  error = $state('')
  online = $state(true)
  pending = $state(0)

  // --- เวลาสำหรับนับถอยหลัง (ใช้เวลาจากเซิร์ฟเวอร์) ---
  nowMs = $state(Date.now())
  clockOffset = $state(0)

  plantMap = new Map<string, Plant>()
  private pollTimer: number | null = null
  private clockTimer: number | null = null
  private actionChain: Promise<void> = Promise.resolve()
  private refreshing = false
  private resetting = false

  // --- getters ---
  get ready(): boolean {
    return this.state !== null
  }

  get selectedSeed(): Plant | null {
    return this.plantMap.get(this.tool) ?? null
  }

  // --- เวลาเซิร์ฟเวอร์ ---
  get serverNow(): number {
    return (this.nowMs + this.clockOffset) / 1000
  }

  remainingSeconds(expiresAt: number): number {
    return Math.max(0, expiresAt - this.serverNow)
  }

  // --- lifecycle ---
  async boot(): Promise<void> {
    this.loading = true
    this.error = ''
    try {
      const data: Bootstrap = await api.bootstrap()
      this.applyBootstrap(data)
      this.online = true
    } catch (err) {
      this.error = err instanceof Error ? err.message : 'เชื่อมต่อเซิร์ฟเวอร์ไม่ได้'
    } finally {
      this.loading = false
    }
  }

  private applyBootstrap(data: Bootstrap): void {
    this.plants = data.plants
    this.groups = data.groups
    this.upgrades = data.upgrades
    this.equipmentDefs = data.equipment
    this.farmLayout = data.farmLayout
    this.config = data.config
    this.plantMap = new Map(data.plants.map((plant) => [plant.id, plant]))
    this.applyState(data.player)
  }

  applyState(state: GameState): void {
    const current = this.state
    // กัน response เก่ามาทับ state ใหม่: revision ต่ำกว่าและเวลเซิร์ฟเวอร์ไม่ใหม่กว่า
    // (ถ้า serverTime ใหม่กว่าแปลว่าเซิร์ฟเวอร์เพิ่งรีสตาร์ท/reload save — ยอมรับได้)
    if (
      current &&
      state.revision < current.revision &&
      state.serverTime <= current.serverTime
    ) {
      return
    }
    this.state = state
    // ปรับนาฬิกาให้ตรงกับเซิร์ฟเวอร์ เพื่อนับถอยหลังออเดอร์ได้แม่นยำ
    this.clockOffset = state.serverTime * 1000 - Date.now()
  }

  start(): () => void {
    this.stop()
    this.pollTimer = window.setInterval(() => void this.refresh(), POLL_INTERVAL)
    this.clockTimer = window.setInterval(() => {
      this.nowMs = Date.now()
    }, 500)
    document.addEventListener('visibilitychange', this.handleVisibility)
    return () => this.stop()
  }

  stop(): void {
    if (this.pollTimer !== null) {
      window.clearInterval(this.pollTimer)
      this.pollTimer = null
    }
    if (this.clockTimer !== null) {
      window.clearInterval(this.clockTimer)
      this.clockTimer = null
    }
    document.removeEventListener('visibilitychange', this.handleVisibility)
  }

  private handleVisibility = (): void => {
    if (document.visibilityState === 'visible') {
      void this.refresh()
    }
  }

  /** ดึง state ล่าสุดจากเซิร์ฟเวอร์ (ข้ามถ้ากำลังส่ง action อยู่หรือคำขอก่อนยังไม่จบ) */
  async refresh(): Promise<void> {
    if (this.refreshing || this.pending > 0 || document.visibilityState !== 'visible') return
    this.refreshing = true
    try {
      const state = await api.fetchState()
      this.applyState(state)
      this.online = true
      this.error = ''
    } catch {
      this.online = false
    } finally {
      this.refreshing = false
    }
  }

  // --- actions ---
  // จัดคิว action ให้ทำทีละรายการ เพื่อไม่ให้ผลลัพธ์ที่มาช้ากว่าทับ state ใหม่
  act(action: Action): Promise<void> {
    if (!this.ready || this.resetting) return Promise.resolve()

    this.pending += 1
    const run = this.actionChain.then(async () => {
      try {
        const result = await api.sendAction(action)
        this.applyState(result.state)
        this.online = true
        if (result.events) this.pushEvents(result.events)
      } catch (err) {
        this.online = false
        this.toast('error', err instanceof Error ? err.message : 'ส่งคำสั่งไม่สำเร็จ', '⚠️')
      } finally {
        this.pending -= 1
      }
    })

    this.actionChain = run.catch(() => {})
    return run
  }

  /** รีเซ็ตเกม — เข้าคิวหลัง action ที่ค้างอยู่ทั้งหมดเพื่อไม่ให้ผลเก่ามาทับ state ใหม่ */
  async reset(): Promise<void> {
    if (this.resetting) return
    this.resetting = true
    this.pending += 1

    const run = this.actionChain.then(async () => {
      try {
        const result = await api.resetGame()
        this.applyState(result.state)
        this.online = true
        if (result.events) this.pushEvents(result.events)
        this.tool = 'water'
        this.station = null
        this.placingSprinkler = false
      } catch (err) {
        this.online = false
        this.toast(
          'error',
          err instanceof Error ? err.message : 'รีเซ็ตเกมไม่สำเร็จ',
          '⚠️',
        )
      } finally {
        this.pending -= 1
        this.resetting = false
      }
    })

    this.actionChain = run.catch(() => {})
    return run
  }

  setTool(tool: string): void {
    this.tool = tool
  }

  // --- แผงร้าน / โหมดวางสปริงเกอร์ ---

  openStation(id: StationId): void {
    this.station = id
    this.placingSprinkler = false
  }

  closeStation(): void {
    this.station = null
  }

  /** เข้าโหมดวางสปริงเกอร์ — ต้องมีของในสต็อกก่อน */
  beginSprinklerPlacement(): void {
    const stock = this.state?.sprinklerStock ?? 0
    if (stock <= 0) {
      this.toast('info', 'ยังไม่มีสปริงเกอร์ในสต็อก — ซื้อได้ที่ร้านอุปกรณ์', '💦')
      return
    }
    this.station = null
    this.placingSprinkler = true
  }

  cancelSprinklerPlacement(): void {
    this.placingSprinkler = false
  }

  // --- helpers ---
  plantOf(id: string): Plant | undefined {
    return this.plantMap.get(id)
  }

  unitsOf(plantId: string): number {
    return this.state?.inventory.find((entry) => entry.plantId === plantId)?.units ?? 0
  }

  buyPrice(plant: Plant): number {
    const discount = this.state?.seedDiscount ?? 1
    return Math.round(plant.buy * discount)
  }

  marketOf(plantId: string): number {
    return this.state?.market[plantId] ?? 1
  }

  unitValue(plant: Plant): number {
    const bonus = this.state?.sellBonus ?? 1
    return (plant.sell / Math.max(1, plant.yield)) * this.marketOf(plant.id) * bonus
  }

  harvestValue(plant: Plant): number {
    const bonus = this.state?.sellBonus ?? 1
    return Math.round(plant.sell * this.marketOf(plant.id) * bonus)
  }

  canAfford(amount: number): boolean {
    return (this.state?.coins ?? 0) >= amount
  }

  /** มีพืชในแปลงหรือผลผลิตในโกดังที่ขายต่อได้หรือไม่ */
  get hasRecoverableValue(): boolean {
    const state = this.state
    if (!state) return false
    return state.plots.some((plot) => plot.plantId !== '') || state.inventory.some((entry) => entry.units > 0)
  }

  /**
   * ตรวจการซื้อของถาวร (อัปเกรด/แปลง/อุปกรณ์) แบบพรีวิว:
   * ต้องเหลือเงินซื้อเมล็ดขั้นต่ำ เว้นแต่มีพืช/ผลผลิตที่ทำเงินต่อได้แล้ว
   * (backend ตรวจซ้ำเสมอ — นี่เป็นเพียงการแสดงผล)
   */
  canSpend(amount: number): boolean {
    const state = this.state
    if (!state || state.coins < amount) return false
    if (this.hasRecoverableValue) return true
    return state.coins - amount >= (this.config?.minSeedReserve ?? 10)
  }

  // --- อุปกรณ์และสปริงเกอร์ (ข้อมูล — แสดงผลผ่าน EquipmentPanel/Hotbar/ฉาก 3D) ---
  equipmentDef(id: string): EquipmentDef | undefined {
    return this.equipmentDefs.find((def) => def.id === id)
  }

  hasEquipment(id: string): boolean {
    return this.state?.equipment?.[id] === true
  }

  // --- toasts ---
  pushEvents(events: GameEvent[]): void {
    events.forEach((event, index) => {
      window.setTimeout(() => this.toast(event.kind, event.text, event.icon, event.plantId), index * 160)
    })
  }

  toast(kind: EventKind, text: string, icon = '🌱', plantId?: string): void {
    const id = ++toastSeq
    this.toasts = [...this.toasts, { id, kind, text, icon, plantId }].slice(-5)
    window.setTimeout(() => {
      this.toasts = this.toasts.filter((toast) => toast.id !== id)
    }, 2800)
  }

  dismissToast(id: number): void {
    this.toasts = this.toasts.filter((toast) => toast.id !== id)
  }
}

export const game = new GameStore()
