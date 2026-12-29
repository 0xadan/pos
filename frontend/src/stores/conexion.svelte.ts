// Estado de la conexión en vivo (/ws) para el indicador (hueco 10).
// T-PC1-08 (a). T-PC1-17: reenvía los avisos de la impresora al store.
import { crearEspera } from '../lib/reconexion'
import { crearConexion, type Conexion, type EstadoConexion, type SocketMinimo } from '../lib/ws'
import { cobroQR } from './cobroQR.svelte'
import { cobrosRecibidos } from './cobrosRecibidos.svelte'
import { cobrosCuenta } from './cobrosCuenta.svelte'
import { esperasCuenta } from './esperasCuenta.svelte'
import { impresora } from './impresora.svelte'
import { marcarNoEmparejado, pedirSesion, sesion } from './sesion.svelte'
import { visor } from './visor.svelte'

export const conexion = $state<{ estado: EstadoConexion }>({ estado: 'conectando' })

// Cuenta los avisos de cambio de configuración (T-PC1-24, RNF-10) y de celulares (RF-23).
export const avisos = $state({ configuracion: 0, dispositivos: 0 })

let actual: Conexion | null = null

function urlWS(): string {
  const esquema = location.protocol === 'https:' ? 'wss' : 'ws'
  return `${esquema}://${location.host}/ws`
}

export function conectar(): void {
  if (actual !== null) return
  conexion.estado = 'conectando'
  const c = crearConexion({
    url: urlWS(),
    // El WebSocket del navegador cumple SocketMinimo (sus manejadores reciben
    // eventos más ricos); la conversión es solo de tipos.
    crearSocket: (url) => new WebSocket(url) as unknown as SocketMinimo,
    pedirSesion,
    espera: crearEspera(),
    alEstado: (e) => {
      // Mientras reintenta después de un corte se sigue mostrando "Sin conexión".
      if (e === 'conectando' && conexion.estado === 'sin_conexion') return
      conexion.estado = e
      visor.alCambiarConexion(e) // visor del cliente (T-PC5-05): corte de 5 s y GET al volver
      impresora.alCambiarConexion(e, sesion.dispositivo?.id ?? null)
      if (e === 'no_emparejado') {
        desconectar()
        marcarNoEmparejado()
      }
    },
    // T-PC1-17: avisos de la impresora y del cajón de esta pantalla (RF-39, RF-47).
    alMensaje: (m) => {
      if (m.tipo === 'configuracion_cambiada') avisos.configuracion++
      if (m.tipo === 'dispositivos_cambio') avisos.dispositivos++
      cobroQR.alMensajeWS(m)
      cobrosRecibidos.alMensajeWS(m)
      cobrosCuenta.alMensajeWS(m)
      esperasCuenta.alMensajeWS(m)
      visor.alMensajeWS(m)
      impresora.alMensajeWS(m, sesion.dispositivo?.id ?? null)
    },
  })
  actual = c
  c.iniciar()
}

export function desconectar(): void {
  const c = actual
  actual = null
  c?.detener()
}
