import vue from '@vitejs/plugin-vue'
import { readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath, URL } from 'node:url'
import { defineConfig, type Plugin } from 'vite'

// 开发时 Vite 托管前端（5173），/api /ws /static /agent 代理到 Go 后端；
// 生产构建产物 web-src/dist 由 Go 后端托管并 SPA 回退（AGENTS.md 第 9 节）
// 后端地址读项目根 config.json 的 WebServerAddr，避免硬编码
const rootConfig = JSON.parse(
  readFileSync(fileURLToPath(new URL('../config.json', import.meta.url)), 'utf-8')
) as { WebServerAddr?: string }

const addr = rootConfig.WebServerAddr || ':8053'
const backend = addr.startsWith(':') ? `http://localhost${addr}` : `http://${addr}`

// 构建清空并重写 dist 后恢复 .embed-keep 占位：该占位文件被 git 跟踪，
// 用于保证未构建前端的全新克隆上 go:embed（all:web-src/dist）也能编译（见根目录 WebEmbed.go）
const keepEmbedPlaceholder: Plugin = {
  name: 'keep-embed-placeholder',
  closeBundle() {
    writeFileSync(new URL('./dist/.embed-keep', import.meta.url), '')
  }
}

export default defineConfig({
  plugins: [vue(), keepEmbedPlaceholder],
  server: {
    port: 5173,
    proxy: {
      '/api': backend,
      '/agent': backend,
      '/static': backend,
      //WebSocket 代理需开启 ws
      '/ws': { target: backend, ws: true }
    }
  },
  build: {
    outDir: 'dist',
    chunkSizeWarningLimit: 2000
  }
})
