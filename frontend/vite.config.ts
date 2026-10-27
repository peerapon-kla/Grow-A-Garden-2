import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// frontend dev server :5173 — proxy /api ไป backend Go
// เปลี่ยนพอร์ตได้ด้วย FRONTEND_PORT (เช่นเมื่อพอร์ต 5173 ถูกใช้อยู่)
// เปลี่ยนปลายทางได้ด้วย VITE_API_TARGET (เช่นเมื่อพอร์ต 8080 ถูกใช้อยู่)
const apiTarget = process.env.VITE_API_TARGET ?? 'http://localhost:8080'
const devPort = Number(process.env.FRONTEND_PORT ?? 5173)

export default defineConfig({
  plugins: [svelte()],
  server: {
    port: devPort,
    strictPort: true,
    proxy: {
      '/api': {
        target: apiTarget,
        changeOrigin: false,
      },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    rollupOptions: {
      output: {
        // แยก three.js เป็น vendor chunk — ตัวเกมโหลดเร็วขึ้นและ cache ได้นาน
        manualChunks(id) {
          if (id.includes('node_modules/three')) return 'three'
        },
      },
    },
    // three.js เพียงไฟล์เดียวมีขนาดเกิน 500 kB อยู่แล้ว — ตั้งเพดานให้ตรงกับ vendor chunk จริง
    chunkSizeWarningLimit: 800,
  },
})
