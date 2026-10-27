#!/usr/bin/env node
// รัน frontend (Vite :5173) + backend (Go :8080) พร้อมกันในคำสั่งเดียว
// เปลี่ยนพอร์ตได้ด้วย env: PORT (backend), FRONTEND_PORT (frontend)
import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import net from 'node:net'
import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))
const frontendDir = path.join(root, 'frontend')
const backendDir = path.join(root, 'backend')

if (!existsSync(path.join(frontendDir, 'node_modules'))) {
  console.error('\n⚠️  ยังไม่ได้ติดตั้ง dependency ของ frontend')
  console.error('   รันคำสั่งนี้ก่อน:  npm run setup\n')
  process.exit(1)
}

const children = new Set()
let stopping = false

function start(name, color, command, args, cwd, extraEnv = {}) {
  const prefix = `\x1b[${color}m[${name}]\x1b[0m`
  const child = spawn(command, args, {
    cwd,
    env: { ...process.env, ...extraEnv },
    stdio: ['ignore', 'pipe', 'pipe'],
  })
  children.add(child)

  const relay = (stream) => {
    let buffer = ''
    stream.setEncoding('utf8')
    stream.on('data', (chunk) => {
      buffer += chunk
      const lines = buffer.split('\n')
      buffer = lines.pop() ?? ''
      for (const line of lines) {
        if (line.trim()) process.stdout.write(`${prefix} ${line}\n`)
      }
    })
  }
  relay(child.stdout)
  relay(child.stderr)

  child.on('error', (error) => {
    console.error(`${prefix} เริ่มไม่สำเร็จ: ${error.message}`)
    stop(1)
  })

  child.on('exit', (code, signal) => {
    children.delete(child)
    if (stopping) return
    console.log(`${prefix} หยุดทำงาน (${signal ?? `code ${code}`})`)
    stop(code ?? 1)
  })
}

function stop(code = 0) {
  if (stopping) return
  stopping = true
  for (const child of children) child.kill('SIGTERM')
  setTimeout(() => process.exit(code), 300)
}

process.on('SIGINT', () => stop(0))
process.on('SIGTERM', () => stop(0))

const port = process.env.PORT ?? '8080'
const frontendPort = process.env.FRONTEND_PORT ?? '5173'

/** ตรวจว่าพอร์ตว่าว่างหรือไม่ (ดักก่อน spawn เพื่อบอกวิธีแก้เป็นภาษาไทย) */
function portFree(value) {
  return new Promise((resolve) => {
    const probe = net.createServer()
    probe.once('error', () => resolve(false))
    probe.once('listening', () => probe.close(() => resolve(true)))
    probe.listen(Number(value))
  })
}

const [backendFree, frontendFree] = await Promise.all([portFree(port), portFree(frontendPort)])
if (!backendFree || !frontendFree) {
  if (!backendFree) {
    console.error(`\n❌ พอร์ต backend ${port} ถูกใช้งานอยู่`)
    console.error(`   ปิดโปรเซสเดิมก่อน หรือรันด้วยพอร์ตอื่น:  PORT=8090 npm run dev\n`)
  }
  if (!frontendFree) {
    console.error(`\n❌ พอร์ต frontend ${frontendPort} ถูกใช้งานอยู่`)
    console.error(`   ปิดโปรเซสเดิมก่อน หรือรันด้วยพอร์ตอื่น:  FRONTEND_PORT=5180 npm run dev\n`)
  }
  process.exit(1)
}

console.log('\n🌻 Grow A Garden 2 — เริ่มโหมดพัฒนา')
console.log(`   backend  → http://localhost:${port}  (API + บันทึกเกม)`)
console.log(`   frontend → http://localhost:${frontendPort}  (เปิดหน้านี้ในเบราว์เซอร์)`)
console.log('   กด Ctrl+C เพื่อหยุดทั้งสองโปรเซส\n')

start('backend', '36', 'go', ['run', './cmd/server'], backendDir, {
  PORT: port,
  GAG_ALLOWED_ORIGINS: `http://localhost:${frontendPort},http://127.0.0.1:${frontendPort}`,
})
start('frontend', '35', 'npm', ['run', 'dev'], frontendDir, {
  FRONTEND_PORT: frontendPort,
  VITE_API_TARGET: `http://localhost:${port}`,
})
