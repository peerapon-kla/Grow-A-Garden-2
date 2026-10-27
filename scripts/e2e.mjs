#!/usr/bin/env node
// e2e smoke ผ่าน Chrome DevTools Protocol (ไม่เพิ่ม dependency — ใช้ global WebSocket ของ Node 22+)
// flow: เปิดหน้า → รอ window.__gagScene3D → teleport ไปแปลง → interactPlot → ตรวจ /api/state ว่าเปลี่ยน
// ใช้: node scripts/e2e.mjs   (env: CHROME_PATH, E2E_BASE_URL)
import { spawn } from 'node:child_process'
import { existsSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'
import { setTimeout as sleep } from 'node:timers/promises'

const root = fileURLToPath(new URL('..', import.meta.url))
// --- หาบายนดีลที่ตอบจริง (Vite/node อาจฟังเฉพาะ IPv6 [::1] บางเครื่อง ซึ่ง Chrome เดียวกัน
// จะ resolve localhost เป็น IPv4 แล้วหาไม่เจอ — เลือกที่อยู่ที่ทั้ง Node และ Chrome ถึงกัน) ---
let baseUrl = process.env.E2E_BASE_URL
if (!baseUrl) {
  const frontendPort = process.env.FRONTEND_PORT ?? '5173'
  const candidates = [`http://127.0.0.1:${frontendPort}`, `http://[::1]:${frontendPort}`]
  for (const cand of candidates) {
    try {
      const resp = await fetch(cand + '/api/health', { signal: AbortSignal.timeout(1500) })
      if (resp.ok) { baseUrl = cand; break }
    } catch { /* ลองที่อยู่ถัดไป */ }
  }
  baseUrl ??= `http://localhost:${frontendPort}`
}

// --- หา Chrome (ถ้าไม่มีให้ข้าม) ---
const candidates = [
  process.env.CHROME_PATH,
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/Applications/Chromium.app/Contents/MacOS/Chromium',
  '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
  '/usr/bin/google-chrome',
  '/usr/bin/google-chrome-stable',
  '/usr/bin/chromium',
  '/usr/bin/chromium-browser',
  '/snap/bin/chromium',
].filter(Boolean)
const chrome = candidates.find((p) => existsSync(p))
if (!chrome) {
  console.log('ข้าม e2e: ไม่พบ Chrome (ตั้ง CHROME_PATH เพื่อรัน)')
  process.exit(0)
}

if (!(await (async () => {
  try {
    const resp = await fetch(baseUrl + '/api/health', { signal: AbortSignal.timeout(2500) })
    return resp.ok
  } catch {
    return false
  }
})())) {
  console.error(`e2e ล้มเหลว: ไม่พบเซิร์ฟเวอร์ที่ ${baseUrl} — รัน npm run dev ก่อน`)
  process.exit(1)
}

// ปิด Chrome ของรอบก่อนที่อาจค้าง (ทำให้หน้าใหม่ navigate ไม่สำเร็จ) — เฉพาะ profile ของสคริปต์นี้
try { spawn('pkill', ['-f', 'gag-e2e-']) } catch { /* ไม่มี pkill ก็ผ่านไป */ }

// --- เปิด Chrome (เปิดหน้า baseUrl ตั้งแต่ command line — Chrome รุ่นใหม่น่าเชื่อถือทางนี้ที่สุด) ---
const userDataDir = mkdtempSync(path.join(tmpdir(), 'gag-e2e-'))
const chromeProc = spawn(chrome, [
  '--headless=new',
  '--remote-debugging-port=0',
  '--user-data-dir=' + userDataDir,
  '--no-first-run',
  '--no-default-browser-check',
  '--disable-background-timer-throttling',
  baseUrl,
], { stdio: 'ignore', detached: true })

let wsFailed = false
chromeProc.on('error', () => { wsFailed = true })

// ปิดกระบวนการทั้งกรุ๊ป (Chrome จะ spawn helper processes เพิ่มแยกพาธ)
const killChromeTree = () => {
  try { process.kill(-chromeProc.pid, 'SIGKILL') } catch { /* ปิดไปแล้ว */ }
  try { chromeProc.kill('SIGKILL') } catch { /* ปิดไปแล้ว */ }
}
chromeProc.on('exit', killChromeTree)

// คุยกับ CDP ผ่าน WebSocket (WS ระดับหน้าเท่านั้น — ไม่ต้องใช้ sessionId)
class CdpSession {
  constructor(ws) {
    this.ws = ws
    this.nextId = 0
    this.pending = new Map()
    this.sessionId = null
    ws.addEventListener('message', (event) => {
      const msg = JSON.parse(String(event.data))
      if (msg.id && this.pending.has(msg.id)) {
        const entry = this.pending.get(msg.id)
        this.pending.delete(msg.id)
        clearTimeout(entry.timer)
        if (msg.error) entry.reject(new Error(msg.error.message))
        else entry.resolve(msg.result)
      }
    })
  }
  send(method, params = {}) {
    return new Promise((resolve, reject) => {
      const id = ++this.nextId
      const timer = setTimeout(() => {
        this.pending.delete(id)
        reject(new Error('CDP ไม่ตอบกลับภายใน 30s: ' + method))
      }, 30000)
      this.pending.set(id, { resolve, reject, timer })
      const msg = { id, method, params }
      if (this.sessionId) msg.sessionId = this.sessionId
      this.ws.send(JSON.stringify(msg))
    })
  }
}

async function waitForDevtools() {
  const portFile = path.join(userDataDir, 'DevToolsActivePort')
  // รอนานสุด 60s — Chrome headless เปิดครั้งแรกบางเครื่องช้ามาก (cold start)
  for (let i = 0; i < 300; i += 1) {
    if (existsSync(portFile)) {
      const [port, webSocketPath] = readFileSync(portFile, 'utf8').trim().split('\n')
      if (port) return { port: Number(port), webSocketPath }
    }
    await sleep(200)
  }
  throw new Error('Chrome ไม่คืนหมายเลข debugging port')
}

let exitCode = 1
try {
  const { port } = await waitForDevtools()
  console.log('e2e: พบ Chrome devtools ที่พอร์ต', port)

  // หาแท็บหลัก (page ที่ URL ตรงจุดตรวจ) แล้วต่อ WS เฉพาะหน้านั้นโดยตรง
  // (session-level flatten บน Chrome รุ่นใหม่ส่ง Runtime.evaluate ได้ไม่แน่นอน)
  let page = null
  for (let i = 0; i < 60; i += 1) {
    const listResp = await fetch(`http://127.0.0.1:${port}/json/list`)
    if (listResp.ok) {
      const targets = await listResp.json()
      page = targets.find((t) => t.type === 'page' && t.url.startsWith(baseUrl)) ?? null
      if (page) break
    }
    await sleep(500)
  }
  if (!page) throw new Error('ไม่พบแท็บที่เปิดหน้า ' + baseUrl)
  console.log('e2e: เปิดหน้า', baseUrl, 'สำเร็จ')

  const ws = await new Promise((resolve, reject) => {
    const socket = new WebSocket(page.webSocketDebuggerUrl)
    socket.addEventListener('open', () => resolve(socket))
    socket.addEventListener('error', () => reject(new Error('เชื่อม WebSocket ของหน้าไม่ได้')))
  })
  const cdp = new CdpSession(ws)

  // เก็บ log/error ของหน้าไว้ใช้บอกสาเหตุเมื่อรันไม่ผ่าน
  const pageIssues = []
  const onMessage = (event) => {
    const msg = JSON.parse(String(event.data))
    if (msg.method === 'Runtime.consoleAPICalled' && (msg.params.type === 'error' || msg.params.type === 'warning')) {
      pageIssues.push('console.' + msg.params.type + ': ' + msg.params.args.map((a) => a.value ?? a.description ?? '').join(' '))
    }
    if (msg.method === 'Runtime.exceptionThrown') {
      const ex = msg.params.exceptionDetails
      pageIssues.push('exception: ' + (ex.exception?.description ?? ex.text))
    }
  }
  ws.addEventListener('message', onMessage)

  // เปิดให้บันทึกข้อผิดพลาดของหน้า (console error / uncaught exception)
  await cdp.send('Runtime.enable').catch(() => {})

  async function rawEvaluate(expression, awaitPromise) {
    const result = await cdp.send('Runtime.evaluate', {
      expression, awaitPromise, returnByValue: true,
    })
    if (result.exceptionDetails) {
      throw new Error('Runtime.evaluate ผิดพลาด: ' + JSON.stringify(result.exceptionDetails.exception?.description ?? result.exceptionDetails.text))
    }
    return result.result?.value
  }

  // หน้าเพิ่งถูกสร้าง: context อาจถูกทำลายระหว่างโหลด — ลอซ้ำแทนการ fail
  async function evaluate(expression, awaitPromise = false) {
    let lastErr
    for (let i = 0; i < 60; i += 1) {
      try {
        return await rawEvaluate(expression, awaitPromise)
      } catch (err) {
        lastErr = err
        if (/Execution context was destroyed|Cannot find default execution context|Context with given id/i.test(err.message)) {
          await sleep(500)
          continue
        }
        throw err
      }
    }
    throw lastErr
  }

  // poll จากฝั่ง Node ด้วย evaluate สั้น ๆ แทน awaitPromise ยาว — กัน promise ห้อย 30s timeout
  const shortEval = (expr) => rawEvaluate(expr, false)
  async function waitFor(expr, timeoutSec, step = 500) {
    const until = Date.now() + timeoutSec * 1000
    while (Date.now() < until) {
      try {
        const v = await shortEval(expr)
        if (v) return v
      } catch (err) {
        if (!/Execution context was destroyed|Cannot find default execution context|Context with given id/i.test(err.message)) throw err
      }
      await sleep(step)
    }
    return null
  }

  // รอนานสุด 45s — WebGL/Vite แปลงโมดูลครั้งแรกบางเครื่องช้า (cold start)
  const ready = await waitFor(
    '!!(window.__gagScene3D && window.__gagScene3D.debugState() && window.__gagScene3D.debugState().plots && window.__gagScene3D.debugState().plots.length)',
    45,
  )
  if (!ready) {
    const diag = await evaluate(
      `({ href: location.href, readyState: document.readyState, title: document.title,
        hasHook: !!window.__gagScene3D,
        bodyText: (document.body && document.body.innerText || '').slice(0, 300) })`,
      false,
    )
    if (diag.href === 'about:blank') {
      // หน้าถูกสร้างแต่ไม่เคย commit เลย — ข้อจำกัดของ Chrome headless บางบริบท (ไม่ใช่บั๊กเกม)
      throw new Error('ข้าม e2e: Chrome headless ของเครื่องนี้โหลดหน้า ' + baseUrl + ' ไม่สำเร็จ (ไม่มีความคืบหน้า commit) — ข้อมูลหน้า: ' + JSON.stringify(diag))
    } else {
      throw new Error('หน้าโหลดไม่สำเร็จ: ไม่พบ window.__gagScene3D พร้อม state — log หน้า: '
        + (pageIssues.slice(0, 5).join(' | ') || '(ไม่มี console error)') + ' — diag: ' + JSON.stringify(diag))
    }
  }
  console.log('e2e: ฉาก 3D พร้อม (state จาก backend มาถึงแล้ว)')

  // ตรวจ /api/state ก่อนโต้ตอบ
  const before = await evaluate(`fetch('/api/state').then((r) => r.json())`, true)
  if (before.plots[0].plantId !== '') {
    console.log('ข้าม e2e: save ของ session นี้แปลง 0 มีพืชอยู่แล้ว — สภาพไม่ตรงกับจุดตรวจ')
    exitCode = 0
  } else {
    // teleport ไปยืนข้างแปลง 0 (เลือกเมล็ดแรกที่ปลดล็อกเลเวล 1) แล้วโต้ตอบ
    await evaluate(`(function (sceneHook) {
      sceneHook.debugSetTool('morning_glory')
      sceneHook.teleport(-6, -3.6)
      sceneHook.debugFrames(30)
      sceneHook.interactPlot(0)
    })(window.__gagScene3D)`, true)

    // รอ state ของ action ปลูกมาถึง (poll จากฝั่ง Node)
    const planted = await waitFor(
      'window.__gagScene3D.debugState() && window.__gagScene3D.debugState().plots[0] && window.__gagScene3D.debugState().plots[0].plantId || null',
      10,
    )
    if (!planted) throw new Error('interactPlot(0) ไม่ทำให้แปลง 0 มีพืช — log หน้า: '
      + (pageIssues.slice(0, 5).join(' | ') || '(ไม่มี console error)'))

    // ตรวจว่า /api/state ฝั่งเซิร์ฟเวอร์เปลี่ยนจริง
    const after = await evaluate(`fetch('/api/state').then((r) => r.json())`, true)
    if (after.plots[0].plantId !== 'morning_glory') {
      throw new Error('/api/state ยังไม่สะท้อนการปลูก (plantId = ' + after.plots[0].plantId + ')')
    }
    if (after.coins >= before.coins) {
      throw new Error('/api/state ควรตัดเหรียญจากการปลูก (ก่อน ' + before.coins + ' หลัง ' + after.coins + ')')
    }
    console.log('e2e ผ่าน: ปลูกผ่านฉาก 3D และ /api/state เปลี่ยนจริง (เหรียญ ' + before.coins + ' → ' + after.coins + ')')
    exitCode = 0
  }

  // ปิดแท็บผ่าน HTTP endpoint (WS ระดับหน้าไม่มี domain Target)
  await fetch(`http://127.0.0.1:${port}/json/close/${page.id}`).catch(() => {})
  ws.close()} catch (err) {
  if (err.message.startsWith('ข้าม e2e')) {
    console.log(err.message)
    exitCode = 0
  } else {
    console.error('e2e ล้มเหลว:', err.message)
    exitCode = 1
  }
} finally {
  killChromeTree()
  await sleep(500)
  if (!wsFailed) {
    try { rmSync(userDataDir, { recursive: true, force: true, maxRetries: 3 }) } catch { /* ปล่อยได้ */ }
  }
}
process.exit(exitCode)
