#!/usr/bin/env node
// ตรวจคุณภาพโค้ดทั้งสองฝั่ง: svelte-check + go vet + go test
import { spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))
const frontendDir = path.join(root, 'frontend')
const backendDir = path.join(root, 'backend')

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

if (existsSync(path.join(frontendDir, 'node_modules'))) {
  run('ตรวจ Svelte + TypeScript', 'npm', ['run', 'check'], frontendDir)
} else {
  console.warn('⚠️  ข้ามการตรวจ frontend เพราะยังไม่ได้ติดตั้ง dependency (npm run setup)')
}

run('ตรวจ Go (vet)', 'go', ['vet', './...'], backendDir)
run('ทดสอบ Go (test + race detector)', 'go', ['test', '-race', './...'], backendDir)

console.log('\n✅ ผ่านการตรวจทั้งหมด')
