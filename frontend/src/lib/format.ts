// ฟังก์ชันจัดรูปแบบตัวเลข/เวลาที่ใช้ร่วมกันทั้ง UI

export function formatNumber(value: number): string {
  return Math.round(value).toLocaleString('th-TH')
}

export function formatWeight(grams: number): string {
  return `${(grams / 1000).toFixed(2)} กก.`
}

/** ย่อตัวเลขยาว เช่น 12,500 → 12.5k */
export function compactNumber(value: number): string {
  const abs = Math.abs(value)
  if (abs >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`
  if (abs >= 10_000) return `${Math.round(value / 1000)}k`
  if (abs >= 1_000) return `${(value / 1000).toFixed(1)}k`
  return String(Math.round(value))
}

/** วินาที → mm:ss */
export function formatDuration(seconds: number): string {
  const safe = Math.max(0, Math.ceil(seconds))
  const mins = Math.floor(safe / 60)
  const secs = safe % 60
  return `${mins}:${secs.toString().padStart(2, '0')}`
}

/** ส่วนต่างราคาตลาดเป็นเปอร์เซ็นต์ (ปัดเป็นจำนวนเต็ม) */
export function marketTrend(multiplier: number): { label: string; direction: 'up' | 'down' | 'flat' } {
  const percent = Math.round((multiplier - 1) * 100)
  if (percent > 1) return { label: `+${percent}%`, direction: 'up' }
  if (percent < -1) return { label: `${percent}%`, direction: 'down' }
  return { label: 'ปกติ', direction: 'flat' }
}

export function percent(current: number, total: number): number {
  if (total <= 0) return 0
  return Math.min(100, Math.max(0, (current / total) * 100))
}

export function rarityLabel(rarity: string): string {
  switch (rarity) {
    case 'uncommon':
      return 'หายากน้อย'
    case 'rare':
      return 'หายาก'
    case 'epic':
      return 'มหากาพย์'
    default:
      return 'ทั่วไป'
  }
}
