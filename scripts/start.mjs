#!/usr/bin/env node
// รันโปรดักชันจาก dist/ — Go เสิร์ฟทั้ง API และไฟล์ frontend ที่พอร์ตเดียว
import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))
const binary = path.join(root, 'dist', 'growagarden')
const publicDir = path.join(root, 'dist', 'public')

if (!existsSync(binary) || !existsSync(publicDir)) {
  console.error('⚠️  ยังไม่มีไฟล์สำหรับโปรดักชัน — รัน `npm run build` ก่อน')
  process.exit(1)
}

const port = process.env.PORT ?? '8080'
const child = spawn(binary, [], {
  cwd: root,
  stdio: 'inherit',
  env: {
    ...process.env,
    PORT: port,
    STATIC_DIR: publicDir,
    DATA_DIR: process.env.DATA_DIR ?? path.join(root, 'backend', 'data', 'saves'),
  },
})

child.on('error', (error) => {
  console.error(`เริ่มเซิร์ฟเวอร์ไม่สำเร็จ: ${error.message}`)
  process.exit(1)
})

child.on('exit', (code) => process.exit(code ?? 0))
process.on('SIGINT', () => child.kill('SIGINT'))
process.on('SIGTERM', () => child.kill('SIGTERM'))
