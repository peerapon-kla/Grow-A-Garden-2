import type { Action, ActionResult, Bootstrap, GameState } from './types'

// เรียกผ่าน Vite proxy (/api → http://localhost:8080)
const BASE = '/api'
const TIMEOUT_MS = 12_000

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), TIMEOUT_MS)

  try {
    const response = await fetch(`${BASE}${path}`, {
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      ...init,
      signal: controller.signal,
    })

    if (!response.ok) {
      let message = `เซิร์ฟเวอร์ตอบกลับ ${response.status}`
      try {
        const body = (await response.json()) as { error?: string }
        if (body.error) message = body.error
      } catch {
        // ใช้ข้อความเริ่มต้น
      }
      throw new Error(message)
    }

    return (await response.json()) as T
  } catch (err) {
    if (err instanceof Error && err.name === 'AbortError') {
      throw new Error('เซิร์ฟเวอร์ตอบช้าเกินไป — ลองใหม่อีกครั้ง')
    }
    if (err instanceof TypeError) {
      throw new Error('เชื่อมต่อเซิร์ฟเวอร์ไม่ได้ — ตรวจสอบว่า backend ทำงานอยู่')
    }
    throw err
  } finally {
    clearTimeout(timer)
  }
}

export function bootstrap(): Promise<Bootstrap> {
  return request<Bootstrap>('/bootstrap')
}

export function fetchState(): Promise<GameState> {
  return request<GameState>('/state')
}

export function sendAction(action: Action): Promise<ActionResult> {
  return request<ActionResult>('/action', {
    method: 'POST',
    body: JSON.stringify(action),
  })
}

export function resetGame(): Promise<ActionResult> {
  return request<ActionResult>('/reset', { method: 'POST' })
}
