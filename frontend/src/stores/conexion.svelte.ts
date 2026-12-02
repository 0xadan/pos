// Estado de la conexión en vivo (/ws) para el indicador (hueco 10).
// T-PC1-08 (a).
import { crearEspera } from '../lib/reconexion'
import { crearConexion, type Conexion, type EstadoConexion, type SocketMinimo } from '../lib/ws'
import { marcarNoEmparejado, pedirSesion } from './sesion.svelte'

export const conexion = $state<{ estado: EstadoConexion }>({ estado: 'conectando' })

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
      if (e === 'no_emparejado') {
        desconectar()
        marcarNoEmparejado()
      }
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
