// ชนิดข้อมูลทั้งหมดที่ตรงกับ JSON จาก backend (Go)
// ถ้าแก้ struct ฝั่ง Go ต้องแก้ที่นี่ให้ตรงกันด้วย

export type PlantType = 'veg' | 'flower' | 'vine'
export type Rarity = 'common' | 'uncommon' | 'rare' | 'epic'
export type Mutation = '' | 'golden' | 'giant'

export interface Plant {
  id: string
  name: string
  type: PlantType
  group: string
  emoji: string
  buy: number
  sell: number
  time: number
  yield: number
  rarity: Rarity
  unlockLevel: number
  regrows: boolean
  retired?: boolean
}

export interface Plot {
  index: number
  plantId: string
  stage: number
  progress: number
  watered: boolean
  mutation: Mutation
  plantedAt: number
  weightGrams: number
  regrowing: boolean
}

export interface InventoryEntry {
  plantId: string
  units: number
}

export interface Order {
  id: string
  plantId: string
  units: number
  rewardCoins: number
  rewardXp: number
  customerName: string
  customerEmoji: string
  createdAt: number
  expiresAt: number
}

export type QuestKind = 'harvest' | 'earn' | 'orders' | 'plant'

export interface Quest {
  id: string
  kind: QuestKind
  title: string
  target: number
  progress: number
  rewardCoins: number
  rewardXp: number
  ready: boolean
}

export interface Stats {
  harvested: number
  grown: number
  planted: number
  watered: number
  produceSold: number
  coinsEarned: number
  ordersDone: number
  mutations: number
  bestSale: number
}

/** สปริงเกอร์ที่วางไว้ในสวน (พิกัด X/Z บนระนาบพื้น) */
export interface Sprinkler {
  id: string
  x: number
  z: number
}

export type EquipmentKind = 'tool' | 'deployable'

/** อุปกรณ์ที่ขายในร้านอุปกรณ์ (ข้อมูลจาก backend) */
export interface EquipmentDef {
  id: string
  name: string
  emoji: string
  description: string
  price: number
  kind: EquipmentKind
  maxOwned: number
  radius?: number
}

/** ผังลานแปลง 3D — ต้องตรงกับ backend FarmLayout */
export interface FarmLayout {
  cols: number
  rows: number
  spacing: number
  plotSize: number
  originX: number
  originZ: number
  sprinklerRadius: number
}

export interface GameState {
  playerId: string
  coins: number
  level: number
  xp: number
  xpToNext: number
  levelCap: number
  autoSell: boolean
  plots: Plot[]
  unlockedPlots: number
  maxPlots: number
  plotCost: number
  inventory: InventoryEntry[]
  inventoryValue: number
  orders: Order[]
  quests: Quest[]
  market: Record<string, number>
  upgrades: Record<string, number>
  upgradeCosts: Record<string, number>
  growthSpeed: number
  sellBonus: number
  seedDiscount: number
  stats: Stats
  serverTime: number
  /** เพิ่มขึ้นทุกครั้งที่ state เปลี่ยน — ใช้ตัดสิน state เก่าที่มาช้า */
  revision: number
  /** ผู้เล่นเงินหมดและไม่มีพืช/ผลผลิต — แสดงปุ่มขอเมล็ดฟรี */
  helpReady: boolean
  equipment: Record<string, boolean>
  sprinklerStock: number
  sprinklers: Sprinkler[]
  sprinklerMax: number
}

export interface UpgradeDef {
  id: string
  name: string
  emoji: string
  description: string
  maxLevel: number
  baseCost: number
}

export interface GameConfig {
  maxPlots: number
  startPlots: number
  levelCap: number
  orderSlots: number
  questSlots: number
  orderTTL: number
  /** เงินขั้นต่ำที่ต้องเหลือไว้ซื้อเมล็ดก่อนซื้อของถาวร */
  minSeedReserve: number
  /** คูลดาวน์ของปุ่มขอเมล็ดฟรี (วินาที) */
  helpCooldown: number
}

export interface Bootstrap {
  player: GameState
  plants: Plant[]
  groups: string[]
  upgrades: UpgradeDef[]
  equipment: EquipmentDef[]
  farmLayout: FarmLayout
  config: GameConfig
}

export type EventKind = 'success' | 'error' | 'info' | 'reward' | 'level'

export interface GameEvent {
  kind: EventKind
  text: string
  icon: string
  plantId?: string
}

export interface ActionResult {
  ok: boolean
  state: GameState
  events: GameEvent[] | null
}

export type Action =
  | { type: 'plant'; plot: number; plantId: string }
  | { type: 'water'; plot: number }
  | { type: 'water_all' }
  | { type: 'harvest'; plot: number }
  | { type: 'clear'; plot: number }
  | { type: 'sell'; plantId: string; qty: number }
  | { type: 'sell_all' }
  | { type: 'fulfill_order'; orderId: string }
  | { type: 'decline_order'; orderId: string }
  | { type: 'buy_upgrade'; upgrade: string }
  | { type: 'unlock_plot'; plot: number }
  | { type: 'claim_quest'; questId: string }
  | { type: 'claim_help' }
  | { type: 'set_auto_sell'; value: boolean }
  | { type: 'buy_equipment'; equipment: string }
  | { type: 'place_sprinkler'; x: number; z: number }
  | { type: 'pickup_sprinkler'; sprinklerId: string }
