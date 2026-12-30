// Entrada de la app del celular (celular.html, T-AND1-01). La caja no carga nada de esto.
import { mount } from 'svelte'
import type { SocketMinimo } from '../lib/ws'
import AppCelular from './AppCelular.svelte'
import './celular.css'
import { crearAnotacionesIDB } from './lib/anotacionesIDB'
import { crearComprasIDB } from './lib/comprasIDB'
import { crearCopiaIDB } from './lib/copiaIDB'
import { crearVentasIDB } from './lib/ventasIDB'
import { crearActualizacion } from './lib/actualizacion'
import { crearCelular, type PedidoInstalar } from './stores/celular.svelte'

// Con el almacenamiento bloqueado, leer window.localStorage ya falla.
function almacen() {
  try {
    return window.localStorage
  } catch {
    return { getItem: () => null, setItem: () => {}, removeItem: () => {} }
  }
}

const app = crearCelular({
  fetch: (url, init) => window.fetch(url, init),
  almacen: almacen(),
  instalada: window.matchMedia('(display-mode: standalone)').matches,
  ubicacion: window.location,
  historial: window.history,
  documento: document,
  ventana: window,
  urlWS: `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws`,
  // El WebSocket del navegador cumple SocketMinimo; el tipo no lo puede ver por los manejadores.
  crearSocket: (url) => new WebSocket(url) as unknown as SocketMinimo,
  copia: crearCopiaIDB(),
  ventas: crearVentasIDB(),
  anotaciones: crearAnotacionesIDB(),
  compras: crearComprasIDB(),
})

// Que Android no borre los datos guardados si falta lugar.
void navigator.storage?.persist?.().catch(() => {})

window.addEventListener('beforeinstallprompt', (e) => {
  e.preventDefault()
  app.pedirInstalar(e as PedidoInstalar)
})

// sw.js lo arma el backend; en desarrollo con Vite no existe y no pasa nada.
if (window.isSecureContext && 'serviceWorker' in navigator) {
  navigator.serviceWorker.register('/sw.js').then(
    (registro) =>
      app.conectarActualizacion(
        crearActualizacion({
          registro,
          contenedor: navigator.serviceWorker,
          recargar: () => location.reload(),
          alDisponible: () => app.hayVersionNueva(),
        }),
      ),
    () => {},
  )
}

const destino = document.getElementById('app')
if (destino === null) throw new Error('falta #app en celular.html')

export default mount(AppCelular, { target: destino, props: { app } })
