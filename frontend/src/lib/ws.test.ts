// S5 / 10.1 (WebSocket con reconexión; al reconectar se pide el estado
// completo), hueco 10 (indicador "Conectado" / "Sin conexión con el sistema.
// Reintentando…") y RNF-04 (reemparejar invalida la sesión). Plan T-PC1-08
// (a), "Frontend" (lib/ws.ts) y nota 2 del orquestador: WebSocket y espera
// inyectados; temporizadores falsos de Vitest; sin DOM. T-PC1-08 (a).
//
// Contrato que asumen estas pruebas (frontend/src/lib/ws.ts):
//
//   export type EstadoConexion = 'conectando' | 'conectado' | 'sin_conexion' | 'no_emparejado'
//   export interface SocketMinimo {
//     onopen: ((ev: unknown) => void) | null
//     onmessage: ((ev: { data: unknown }) => void) | null
//     onclose: ((ev: { code: number }) => void) | null
//     onerror: ((ev: unknown) => void) | null
//     close(code?: number): void
//   }
//   export interface OpcionesConexion {
//     url: string
//     crearSocket: (url: string) => SocketMinimo
//     pedirSesion: () => Promise<{ emparejado: boolean }>   // GET /api/sesion
//     espera: { siguiente(): number; reiniciar(): void }  // lib/reconexion.ts
//     alEstado: (e: EstadoConexion) => void                // solo cuando cambia
//     alMensaje?: (m: { tipo: string; [k: string]: unknown }) => void // todo menos hola
//   }
//   export function crearConexion(op: OpcionesConexion): { iniciar(): void; detener(): void; estado(): EstadoConexion }
//
// Reglas: "conectado" recién con el mensaje hola (no con onopen). Al
// cerrarse: "sin_conexion" y reintento tras espera.siguiente() ms. Antes de
// reabrir el socket pide la sesión: emparejado=false → "no_emparejado" y no
// reintenta más; si falla el pedido, sigue "sin_conexion" y reintenta. hola
// reinicia la espera. detener() cierra y no deja temporizadores.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { crearConexion, type EstadoConexion, type SocketMinimo } from './ws'

class SocketFalso implements SocketMinimo {
  onopen: ((ev: unknown) => void) | null = null
  onmessage: ((ev: { data: unknown }) => void) | null = null
  onclose: ((ev: { code: number }) => void) | null = null
  onerror: ((ev: unknown) => void) | null = null
  cerrado = false
  constructor(readonly url: string) {}
  close(): void {
    this.cerrado = true
  }
  abrir(): void {
    this.onopen?.({})
  }
  recibir(m: unknown): void {
    this.onmessage?.({ data: JSON.stringify(m) })
  }
  caer(code = 1006): void {
    this.onclose?.({ code })
  }
}

const HOLA = { tipo: 'hola', version: 'v-prueba', dispositivo: { id: 1, nombre: 'Caja PC' } }

function armar(op: { sesion?: Array<{ emparejado: boolean } | Error>; esperas?: number[] } = {}) {
  const sockets: SocketFalso[] = []
  const estados: EstadoConexion[] = []
  const mensajes: unknown[] = []
  const saludos: unknown[] = []
  const sesiones = [...(op.sesion ?? [])]
  const pedirSesion = vi.fn(async () => {
    const s = sesiones.length > 0 ? sesiones.shift()! : { emparejado: true }
    if (s instanceof Error) throw s
    return s
  })
  const esperas = [...(op.esperas ?? [500, 1000, 2000, 4000])]
  const espera = {
    siguiente: vi.fn(() => (esperas.length > 1 ? esperas.shift()! : esperas[0])),
    reiniciar: vi.fn(),
  }
  const c = crearConexion({
    url: 'ws://127.0.0.1:7070/ws',
    crearSocket: (url) => {
      const s = new SocketFalso(url)
      sockets.push(s)
      return s
    },
    pedirSesion,
    espera,
    alEstado: (e) => estados.push(e),
    alMensaje: (m) => mensajes.push(m),
    alSaludo: (m) => saludos.push(m),
  })
  return { c, sockets, estados, mensajes, saludos, pedirSesion, espera, ultimo: () => sockets[sockets.length - 1] }
}

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('ws: conecta y reconecta', () => {
  it('iniciar abre el socket a la URL; "conectado" recién con hola', async () => {
    const a = armar()
    a.c.iniciar()
    expect(a.sockets).toHaveLength(1)
    expect(a.sockets[0].url).toBe('ws://127.0.0.1:7070/ws')
    a.ultimo().abrir()
    expect(a.c.estado()).not.toBe('conectado')
    a.ultimo().recibir(HOLA)
    expect(a.c.estado()).toBe('conectado')
    expect(a.estados.at(-1)).toBe('conectado')
    expect(a.espera.reiniciar).toHaveBeenCalled()
    expect(a.mensajes).toEqual([]) // hola no se pasa como mensaje de negocio
    expect(a.saludos).toEqual([HOLA]) // va aparte: el celular mira la versión
    a.c.detener()
  })

  it('reenvía los demás mensajes y descarta los que no son JSON', () => {
    const a = armar()
    a.c.iniciar()
    a.ultimo().recibir(HOLA)
    a.ultimo().recibir({ tipo: 'pago_aprobado', datos: { venta: 7 } })
    a.ultimo().onmessage?.({ data: 'no es json' })
    expect(a.mensajes).toEqual([{ tipo: 'pago_aprobado', datos: { venta: 7 } }])
    expect(a.c.estado()).toBe('conectado')
    a.c.detener()
  })

  it('cierre → "sin_conexion" y reintento según la espera; al reconectar pide GET /api/sesion', async () => {
    const a = armar({ esperas: [500, 1000] })
    a.c.iniciar()
    a.ultimo().recibir(HOLA)
    expect(a.pedirSesion).not.toHaveBeenCalled()

    a.ultimo().caer()
    expect(a.c.estado()).toBe('sin_conexion')
    expect(a.estados.at(-1)).toBe('sin_conexion')
    expect(a.sockets).toHaveLength(1)

    await vi.advanceTimersByTimeAsync(499)
    expect(a.pedirSesion).not.toHaveBeenCalled()
    expect(a.sockets).toHaveLength(1)
    await vi.advanceTimersByTimeAsync(1)
    expect(a.pedirSesion).toHaveBeenCalledTimes(1)
    expect(a.sockets).toHaveLength(2)

    a.ultimo().recibir(HOLA)
    expect(a.c.estado()).toBe('conectado')
    a.c.detener()
  })

  it('reintentos seguidos usan la espera creciente', async () => {
    const a = armar({ esperas: [500, 1000, 2000] })
    a.c.iniciar()
    a.ultimo().caer()
    await vi.advanceTimersByTimeAsync(500)
    expect(a.sockets).toHaveLength(2)
    a.ultimo().caer()
    await vi.advanceTimersByTimeAsync(999)
    expect(a.sockets).toHaveLength(2)
    await vi.advanceTimersByTimeAsync(1)
    expect(a.sockets).toHaveLength(3)
    a.ultimo().caer()
    await vi.advanceTimersByTimeAsync(2000)
    expect(a.sockets).toHaveLength(4)
    expect(a.espera.siguiente).toHaveBeenCalledTimes(3)
    expect(a.c.estado()).toBe('conectando')
    a.c.detener()
  })

  it('onerror seguido de onclose cuenta como un solo corte', async () => {
    const a = armar({ esperas: [500] })
    a.c.iniciar()
    a.ultimo().recibir(HOLA)
    a.ultimo().onerror?.({})
    a.ultimo().caer()
    await vi.advanceTimersByTimeAsync(500)
    expect(a.sockets).toHaveLength(2)
    expect(a.espera.siguiente).toHaveBeenCalledTimes(1)
    a.c.detener()
  })

  it('cierre por 401/reemparejado: la sesión dice emparejado=false → "no_emparejado" y no reintenta más', async () => {
    const a = armar({ sesion: [{ emparejado: false }], esperas: [500] })
    a.c.iniciar()
    a.ultimo().recibir(HOLA)
    a.ultimo().caer(1001)
    await vi.advanceTimersByTimeAsync(500)
    expect(a.pedirSesion).toHaveBeenCalledTimes(1)
    expect(a.c.estado()).toBe('no_emparejado')
    expect(a.estados.at(-1)).toBe('no_emparejado')
    expect(a.sockets).toHaveLength(1) // no abrió otro
    await vi.advanceTimersByTimeAsync(120_000)
    expect(a.sockets).toHaveLength(1)
    expect(vi.getTimerCount()).toBe(0)
  })

  it('si falla el pedido de sesión (sin red), sigue "sin_conexion" y reintenta', async () => {
    const a = armar({ sesion: [new TypeError('Failed to fetch')], esperas: [500, 1000] })
    a.c.iniciar()
    a.ultimo().caer()
    await vi.advanceTimersByTimeAsync(500)
    expect(a.pedirSesion).toHaveBeenCalledTimes(1)
    expect(a.c.estado()).toBe('sin_conexion')
    expect(a.sockets).toHaveLength(1)
    await vi.advanceTimersByTimeAsync(1000)
    expect(a.pedirSesion).toHaveBeenCalledTimes(2)
    expect(a.sockets).toHaveLength(2)
    a.c.detener()
  })

  it('alEstado solo avisa cambios (sin repetidos)', async () => {
    const a = armar({ esperas: [500] })
    a.c.iniciar()
    a.ultimo().recibir(HOLA)
    a.ultimo().recibir(HOLA)
    a.ultimo().caer()
    await vi.advanceTimersByTimeAsync(500)
    a.ultimo().recibir(HOLA)
    for (let i = 1; i < a.estados.length; i++) expect(a.estados[i]).not.toBe(a.estados[i - 1])
    expect(a.estados.filter((e) => e === 'conectado')).toHaveLength(2)
    a.c.detener()
  })

  it('detener() cierra el socket y no deja temporizadores, ni con un reintento pendiente', async () => {
    const a = armar({ esperas: [500] })
    a.c.iniciar()
    a.ultimo().recibir(HOLA)
    a.c.detener()
    expect(a.sockets[0].cerrado).toBe(true)
    expect(vi.getTimerCount()).toBe(0)

    const b = armar({ esperas: [500] })
    b.c.iniciar()
    b.ultimo().caer()
    expect(vi.getTimerCount()).toBeGreaterThan(0)
    b.c.detener()
    expect(vi.getTimerCount()).toBe(0)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(b.sockets).toHaveLength(1)
    expect(b.pedirSesion).not.toHaveBeenCalled()
    // Un onclose tardío del socket viejo no reprograma nada.
    b.sockets[0].caer()
    expect(vi.getTimerCount()).toBe(0)
  })
})
