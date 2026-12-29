/// <reference types="vitest/config" />
// Vite: Svelte + Tailwind. En desarrollo (make dev) la interfaz se abre en
// http://127.0.0.1:5173/ y /api, /ws y /salud van al backend por proxy. El
// backend exige Host y Origin exactos (ProtegerOrigen, ADR 0003): el proxy
// cambia Host (changeOrigin) y reescribe Origin al del backend solo si falta
// o es el de Vite; otro Origin pasa tal cual y el backend da 403
// (src/lib/proxyOrigen.ts). T-PC1-08.
// Hay dos entradas: index.html (la caja) y celular.html (la app del celular,
// T-AND1-01). Con «--mode celular» (make dev-celular) se abre la segunda en
// http://127.0.0.1:5174/ contra la entrada de celulares del backend.
import { defineConfig, type Plugin } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'
import {
  ORIGEN_BACKEND,
  ORIGEN_BACKEND_CELULAR,
  ORIGEN_VITE,
  ORIGEN_VITE_CELULAR,
  ajustarOrigen,
  type PedidoEntrante,
  type PedidoProxy,
} from './src/lib/proxyOrigen.ts'

type Oyente = (saliente: PedidoProxy, entrante: PedidoEntrante) => void

/** En modo celular, «/» es la app del celular. */
const inicioCelular: Plugin = {
  name: 'inicio-celular',
  configureServer(servidor) {
    servidor.middlewares.use((pedido, _respuesta, seguir) => {
      if (pedido.url === '/') pedido.url = '/celular.html'
      seguir()
    })
  },
}

export default defineConfig(({ mode }) => {
  const celular = mode === 'celular'
  const backend = celular ? ORIGEN_BACKEND_CELULAR : ORIGEN_BACKEND
  const vite = celular ? ORIGEN_VITE_CELULAR : ORIGEN_VITE
  const aBackend = (ws = false) => ({
    target: backend,
    changeOrigin: true,
    ws,
    configure(proxy: { on(evento: string, f: Oyente): void }) {
      proxy.on('proxyReq', (saliente, entrante) => ajustarOrigen(saliente, entrante, backend, vite))
      proxy.on('proxyReqWs', (saliente, entrante) => ajustarOrigen(saliente, entrante, backend, vite))
    },
  })

  return {
    plugins: [svelte(), tailwindcss(), ...(celular ? [inicioCelular] : [])],
    server: {
      host: '127.0.0.1',
      port: Number(new URL(vite).port),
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
      // El backend arma sw.js con la lista de lo que usa celular.html (.vite/manifest.json).
      manifest: true,
      rolldownOptions: { input: { index: 'index.html', celular: 'celular.html' } },
    },
    test: {
      environment: 'node' as const,
      include: ['src/**/*.test.ts', 'diseno/**/*.test.ts'],
    },
  }
})
