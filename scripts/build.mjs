#!/usr/bin/env node
// สร้างไฟล์สำหรับ deploy: dist/public (frontend) + dist/growagarden (binary)
import { spawnSync } from 'node:child_process'
import { cpSync, existsSync, mkdirSync, rmSync } from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))
const frontendDir = path.join(root, 'frontend')
const backendDir = path.join(root, 'backend')
const distDir = path.join(root, 'dist')

function run(label, command, args, cwd) {
  console.log(`\n▶ ${label}`)
  const result = spawnSync(command, args, { cwd, stdio: 'inherit', env: process.env })
  if (result.error) {
    console.error(`✖ ${label} ล้มเหลว: ${result.error.message}`)
    process.exit(1)
  }
  if (result.status !== 0) {
    console.error(`✖ ${label} ล้มเหลว (exit ${result.status})`)
    process.exit(result.status ?? 1)
  }
}

if (!existsSync(path.join(frontendDir, 'node_modules'))) {
  console.error('⚠️  ยังไม่ได้ติดตั้ง dependency ของ frontend — รัน `npm run setup` ก่อน')
  process.exit(1)
}

run('สร้าง frontend (Svelte + TypeScript)', 'npm', ['run', 'build'], frontendDir)

console.log('\n▶ เตรียมโฟลเดอร์ dist/')
rmSync(distDir, { recursive: true, force: true })
mkdirSync(distDir, { recursive: true })
cpSync(path.join(frontendDir, 'dist'), path.join(distDir, 'public'), { recursive: true })

run(
  'สร้าง backend (Go binary)',
  'go',
  ['build', '-trimpath', '-o', path.join(distDir, 'growagarden'), './cmd/server'],
  backendDir,
)

console.log('\n✅ Build สำเร็จ')
console.log('   dist/public       → ไฟล์เว็บที่ build แล้ว')
console.log('   dist/growagarden  → เซิร์ฟเวอร์ Go')
console.log('\n   รันโปรดักชัน:  npm start   (http://localhost:8080)')
