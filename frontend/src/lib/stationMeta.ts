// ข้อมูลประจำแผงร้านในตลาด — ใช้ร่วมกันระหว่าง store, ฉาก 3D และ UI
// ตำแหน่งจริงของแผงอยู่ใน scene/layout.ts (MARKET_STALLS)

export type StationId = 'seeds' | 'tools' | 'produce' | 'orders' | 'quests' | 'upgrade'

export interface StationInfo {
  id: StationId
  label: string
  icon: string
  /** คำอธิบายสั้น ๆ ที่แสดงใต้ชื่อร้านในหน้าต่างแผง */
  blurb: string
}

export const STATION_INFO: Record<StationId, StationInfo> = {
  seeds: {
    id: 'seeds',
    label: 'ร้านเมล็ดพันธุ์',
    icon: '🛒',
    blurb: 'เลือกเมล็ดผัก ดอกไม้ และไม้เลื้อยไปปลูกในสวน',
  },
  tools: {
    id: 'tools',
    label: 'ร้านอุปกรณ์',
    icon: '🚿',
    blurb: 'บัวรดน้ำและสปริงเกอร์ช่วยให้สวนทำงานได้เอง',
  },
  produce: {
    id: 'produce',
    label: 'แผงขายผลผลิต',
    icon: '⚖️',
    blurb: 'ขายผลผลิตจากโกดังตามราคาตลาดวันนี้',
  },
  orders: {
    id: 'orders',
    label: 'กระดานออเดอร์',
    icon: '📋',
    blurb: 'ส่งของให้ลูกค้าเพื่อรับเหรียญโบนัสและค่าประสบการณ์',
  },
  quests: {
    id: 'quests',
    label: 'กระดานภารกิจ',
    icon: '🏆',
    blurb: 'ทำภารกิจให้ครบแล้วรับรางวัล',
  },
  upgrade: {
    id: 'upgrade',
    label: 'โต๊ะอัปเกรด',
    icon: '🛠️',
    blurb: 'ขยายแปลงและอัปเกรดสวนแบบถาวร',
  },
}

export function stationInfo(id: StationId): StationInfo {
  return STATION_INFO[id]
}
