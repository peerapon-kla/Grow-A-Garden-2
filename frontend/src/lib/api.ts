import type { Action, ActionResult, Bootstrap, GameState } from './types'

// เรียกผ่าน Vite proxy (/api → http://localhost:8080)
const BASE = '/api'

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${BASE}${path}`, {
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    ...init,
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
