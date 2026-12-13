/// <reference types="vitest/config" />
// Vite: Svelte + Tailwind. En desarrollo (make dev) la interfaz se abre en
// http://127.0.0.1:5173/ y /api, /ws y /salud van al backend por proxy. El
// backend exige Host y Origin exactos (ProtegerOrigen, ADR 0003): el proxy
// cambia Host (changeOrigin) y reescribe Origin al del backend solo si falta
// o es el de Vite; otro Origin pasa tal cual y el backend da 403
// (src/lib/proxyOrigen.ts). T-PC1-08.
import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'
import { ORIGEN_BACKEND as BACKEND, ajustarOrigen, type PedidoEntrante, type PedidoProxy } from './src/lib/proxyOrigen.ts'

type Oyente = (saliente: PedidoProxy, entrante: PedidoEntrante) => void

function aBackend(ws = false) {
  return {
    target: BACKEND,
    changeOrigin: true,
    ws,
    configure(proxy: { on(evento: string, f: Oyente): void }) {
      proxy.on('proxyReq', (saliente, entrante) => ajustarOrigen(saliente, entrante, BACKEND))
      proxy.on('proxyReqWs', (saliente, entrante) => ajustarOrigen(saliente, entrante, BACKEND))
    },
  }
}

export default defineConfig({
  plugins: [svelte(), tailwindcss()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': aBackend(),
      '/salud': aBackend(),
      '/ws': aBackend(true),
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    assetsDir: 'assets',
    // Sin módulos en línea (CSP default-src 'self').
    assetsInlineLimit: 0,
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.ts', 'diseno/**/*.test.ts'],
  },
})
