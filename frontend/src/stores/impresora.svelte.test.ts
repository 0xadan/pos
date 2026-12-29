// RF-47 (P en Escaneo reimprime el último ticket; impresión física con aviso
// que no bloquea), RF-39 (aviso del cajón), CP-04 y @PC-1 HU-04 («"P" en modo
// Escaneo reimprime ese ticket si el cliente lo pide»), RF-31 (sonido ok /
// error). Store de impresora con cliente sobre crearApi y fetch falso, audio
// falso y mensajes WS armados a mano. Sin red ni DOM. Importar el módulo no
// hace pedidos. Plan T-PC1-17, tanda 3.
//
// Contrato que asumen estas pruebas:
//
//   frontend/src/lib/impresora.ts:
//     export const RUTA_REIMPRIMIR_ULTIMO = '/api/caja/ticket/reimprimir-ultimo'
//     export interface ResultadoReimpresion { numeroTicket: number }
//     export interface ClienteImpresora { reimprimirUltimo(): Promise<ResultadoReimpresion> }
//     export function crearClienteImpresora(api: Api): ClienteImpresora
//       // POST sin cuerpo; 202 {numero_ticket} → {numeroTicket}. numero_ticket
//       // que no es entero positivo → ErrorApi('error_interno', MENSAJE_GENERICO).
//       // Los errores HTTP llegan como ErrorApi (404 → codigo 'sin_ticket').
//     export function mensajeReimprimiendo(numeroTicket: number): string  // 'Reimprimiendo ticket Nº 123'
//     export type EstadoAvisoImpresora = 'reintentando' | 'descartado' | 'ok'
//     export type ObjetoImpresora = 'ticket' | 'cajon' | 'caja'   // 'caja' desde T-PC1-18 (movimientos y cierres)
//     export interface AvisoImpresora {
//       estado: EstadoAvisoImpresora; objeto: ObjetoImpresora
//       numeroTicket: number; dispositivoId: number; mensaje: string
//     }
//     export function leerAvisoImpresora(m: MensajeWS): AvisoImpresora | null
//       // {tipo:'impresora', datos:{estado, objeto, numero_ticket, dispositivo_id, mensaje}};
//       // otro tipo o datos inválidos → null (nunca tira). Los avisos de 'caja'
//       // llegan con numero_ticket 0 (T-PC1-18).
//
//   frontend/src/stores/impresora.svelte.ts:
//     export interface EstadoImpresoraDatos {
//       enviando: boolean
//       mensaje: { texto: string; error: boolean } | null  // resultado de P
//       avisos: Record<ObjetoImpresora, AvisoImpresora | null>  // último aviso WS por objeto (ronda 1)
//     }
//     export interface EstadoImpresora {
//       readonly estado: EstadoImpresoraDatos
//       reimprimirUltimo(): Promise<boolean>   // nunca tira; true si el backend aceptó (202);
//                                              // con un pedido en curso, sonido de error y false
//       alMensajeWS(m: MensajeWS, dispositivoId: number | null): void
//       cerrarMensaje(): void
//       cerrarAviso(objeto: ObjetoImpresora): void
//     }
//     export function crearEstadoImpresora(cliente: ClienteImpresora, audio: ReproductorAudio): EstadoImpresora
//     export const impresora: EstadoImpresora  // instancia de la app
import { describe, expect, it, vi } from 'vitest'
import { crearApi, ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearAudioFalso } from '../lib/audio'
import {
  RUTA_REIMPRIMIR_ULTIMO,
  crearClienteImpresora,
  leerAvisoImpresora,
  mensajeReimprimiendo,
  type ClienteImpresora,
} from '../lib/impresora'
import type { MensajeWS } from '../lib/ws'
import { crearEstadoImpresora } from './impresora.svelte'

const MSG_DESCARTADO_TICKET = 'No se imprimió el ticket Nº 123. Revisá la impresora y apretá Alt+P para reimprimir.'
const MSG_DESCARTADO_CAJON = 'No se pudo abrir el cajón. Revisá la impresora.'
const MSG_SIN_TICKET = 'No hay ticket para reimprimir.'
const DISPOSITIVO = 7

interface LlamadaFetch {
  ruta: string
  init: RequestInit | undefined
}

/** fetch falso: devuelve las respuestas en orden y anota las llamadas. */
function fetchFalso(...respuestas: Array<{ estado: number; cuerpo: unknown } | Error>) {
  const llamadas: LlamadaFetch[] = []
  const f = vi.fn(async (ruta: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    llamadas.push({ ruta: String(ruta), init })
    const r = respuestas.length > 1 ? respuestas.shift() : respuestas[0]
    if (r === undefined) throw new Error('fetch falso sin respuesta')
    if (r instanceof Error) throw r
    return new Response(JSON.stringify(r.cuerpo), { status: r.estado, headers: { 'Content-Type': 'application/json' } })
  })
  return { fetch: f as unknown as typeof fetch, llamadas }
}

function clienteReal(...respuestas: Array<{ estado: number; cuerpo: unknown } | Error>) {
  const ff = fetchFalso(...respuestas)
  return { cliente: crearClienteImpresora(crearApi({ fetch: ff.fetch })), llamadas: ff.llamadas }
}

const R202 = { estado: 202, cuerpo: { numero_ticket: 123 } }
const R404 = { estado: 404, cuerpo: { error: { codigo: 'sin_ticket', mensaje: MSG_SIN_TICKET } } }

function msgImpresora(datos: Record<string, unknown>): MensajeWS {
  return {
    tipo: 'impresora',
    datos: {
      estado: 'descartado',
      objeto: 'ticket',
      numero_ticket: 123,
      dispositivo_id: DISPOSITIVO,
      mensaje: MSG_DESCARTADO_TICKET,
      ...datos,
    },
  }
}

// RF-47: cliente HTTP de la reimpresión.
describe('impresora: cliente POST /api/caja/ticket/reimprimir-ultimo (RF-47)', () => {
  it('la ruta es la del backend', () => {
    expect(RUTA_REIMPRIMIR_ULTIMO).toBe('/api/caja/ticket/reimprimir-ultimo')
  })

  it('202 → numeroTicket; POST sin cuerpo a la ruta', async () => {
    const { cliente, llamadas } = clienteReal(R202)
    await expect(cliente.reimprimirUltimo()).resolves.toEqual({ numeroTicket: 123 })
    expect(llamadas).toHaveLength(1)
    expect(llamadas[0].ruta).toBe('/api/caja/ticket/reimprimir-ultimo')
    expect(llamadas[0].init?.method).toBe('POST')
    expect(llamadas[0].init?.body).toBeUndefined()
  })

  it('404 sin_ticket → ErrorApi con el mensaje del backend', async () => {
    const { cliente } = clienteReal(R404)
    const err = await cliente.reimprimirUltimo().catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ErrorApi)
    expect(err).toMatchObject({ codigo: 'sin_ticket', estado: 404, message: MSG_SIN_TICKET })
  })

  it('numero_ticket inválido → error genérico', async () => {
    for (const cuerpo of [{}, { numero_ticket: 0 }, { numero_ticket: -1 }, { numero_ticket: 1.5 }, { numero_ticket: '123' }]) {
      const { cliente } = clienteReal({ estado: 202, cuerpo })
      const err = await cliente.reimprimirUltimo().catch((e: unknown) => e)
      expect(err, JSON.stringify(cuerpo)).toBeInstanceOf(ErrorApi)
      expect(err, JSON.stringify(cuerpo)).toMatchObject({ codigo: 'error_interno', message: MENSAJE_GENERICO })
    }
  })

  it('mensajeReimprimiendo usa el número del ticket', () => {
    expect(mensajeReimprimiendo(123)).toBe('Reimprimiendo ticket Nº 123')
  })
})

// RF-47 CP-04 @PC-1 HU-04: P reimprime; sin ticket, sonido de error y mensaje.
describe('impresora store: reimprimirUltimo (RF-47, CP-04, HU-04)', () => {
  it('estado inicial vacío; crear el store no hace pedidos', () => {
    const { cliente, llamadas } = clienteReal(R202)
    const s = crearEstadoImpresora(cliente, crearAudioFalso())
    expect(s.estado).toEqual({ enviando: false, mensaje: null, avisos: { ticket: null, cajon: null, caja: null } })
    expect(llamadas).toHaveLength(0)
  })

  it('202 → sonido ok y «Reimprimiendo ticket Nº 123»', async () => {
    const audio = crearAudioFalso()
    const { cliente, llamadas } = clienteReal(R202)
    const s = crearEstadoImpresora(cliente, audio)
    await expect(s.reimprimirUltimo()).resolves.toBe(true)
    expect(llamadas).toHaveLength(1)
    expect(audio.llamadas).toEqual(['ok'])
    expect(s.estado.mensaje).toEqual({ texto: 'Reimprimiendo ticket Nº 123', error: false })
    expect(s.estado.enviando).toBe(false)
  })

  it('404 sin_ticket → sonido de error y «No hay ticket para reimprimir.»', async () => {
    const audio = crearAudioFalso()
    const { cliente } = clienteReal(R404)
    const s = crearEstadoImpresora(cliente, audio)
    await expect(s.reimprimirUltimo()).resolves.toBe(false)
    expect(audio.llamadas).toEqual(['error'])
    expect(s.estado.mensaje).toEqual({ texto: MSG_SIN_TICKET, error: true })
    expect(s.estado.enviando).toBe(false)
  })

  it('sin conexión → sonido de error y el mensaje de sin conexión', async () => {
    const audio = crearAudioFalso()
    const { cliente } = clienteReal(new TypeError('fallo de red'))
    const s = crearEstadoImpresora(cliente, audio)
    await expect(s.reimprimirUltimo()).resolves.toBe(false)
    expect(audio.llamadas).toEqual(['error'])
    expect(s.estado.mensaje).toEqual({ texto: MENSAJE_SIN_CONEXION, error: true })
  })

  it('error que no es ErrorApi → mensaje genérico, sin tirar', async () => {
    const audio = crearAudioFalso()
    const cliente: ClienteImpresora = { reimprimirUltimo: vi.fn(async () => Promise.reject(new Error('raro'))), avisos: async () => [] }
    const s = crearEstadoImpresora(cliente, audio)
    await expect(s.reimprimirUltimo()).resolves.toBe(false)
    expect(audio.llamadas).toEqual(['error'])
    expect(s.estado.mensaje).toEqual({ texto: MENSAJE_GENERICO, error: true })
  })

  it('mientras espera la respuesta: enviando y un segundo P no vuelve a pedir y suena error', async () => {
    let soltar: (v: { numeroTicket: number }) => void = () => {}
    const cliente: ClienteImpresora = {
      reimprimirUltimo: vi.fn(() => new Promise<{ numeroTicket: number }>((res) => (soltar = res))),
      avisos: async () => [],
    }
    const audio = crearAudioFalso()
    const s = crearEstadoImpresora(cliente, audio)
    const p1 = s.reimprimirUltimo()
    expect(s.estado.enviando).toBe(true)
    await expect(s.reimprimirUltimo()).resolves.toBe(false)
    expect(cliente.reimprimirUltimo).toHaveBeenCalledTimes(1)
    expect(audio.llamadas).toEqual(['error'])
    soltar({ numeroTicket: 124 })
    await expect(p1).resolves.toBe(true)
    expect(s.estado.enviando).toBe(false)
    expect(s.estado.mensaje).toEqual({ texto: 'Reimprimiendo ticket Nº 124', error: false })
    expect(audio.llamadas).toEqual(['error', 'ok'])
  })

  it('cerrarMensaje lo borra; un P nuevo reemplaza el mensaje anterior', async () => {
    const { cliente } = clienteReal(R404, R202)
    const s = crearEstadoImpresora(cliente, crearAudioFalso())
    await s.reimprimirUltimo()
    expect(s.estado.mensaje?.error).toBe(true)
    await s.reimprimirUltimo()
    expect(s.estado.mensaje).toEqual({ texto: 'Reimprimiendo ticket Nº 123', error: false })
    s.cerrarMensaje()
    expect(s.estado.mensaje).toBeNull()
  })
})

// RF-47 RF-39: mensaje WS «impresora» {estado, objeto, numero_ticket, dispositivo_id, mensaje}.
describe('impresora: leerAvisoImpresora (mensaje WS)', () => {
  it('mensaje válido → aviso', () => {
    expect(leerAvisoImpresora(msgImpresora({}))).toEqual({
      estado: 'descartado',
      objeto: 'ticket',
      numeroTicket: 123,
      dispositivoId: DISPOSITIVO,
      mensaje: MSG_DESCARTADO_TICKET,
    })
    expect(leerAvisoImpresora(msgImpresora({ objeto: 'cajon', mensaje: MSG_DESCARTADO_CAJON }))).toMatchObject({
      objeto: 'cajon',
      mensaje: MSG_DESCARTADO_CAJON,
    })
    for (const estado of ['reintentando', 'ok']) {
      expect(leerAvisoImpresora(msgImpresora({ estado }))?.estado).toBe(estado)
    }
  })

  it('otro tipo o datos inválidos → null, sin tirar', () => {
    const invalidos: MensajeWS[] = [
      { tipo: 'turno', datos: msgImpresora({}).datos },
      { tipo: 'impresora' },
      { tipo: 'impresora', datos: null },
      { tipo: 'impresora', datos: 'descartado' },
      msgImpresora({ estado: 'roto' }),
      msgImpresora({ objeto: 'balanza' }),
      msgImpresora({ mensaje: '' }),
      msgImpresora({ mensaje: 5 }),
      msgImpresora({ numero_ticket: '123' }),
      msgImpresora({ numero_ticket: 1.5 }),
      msgImpresora({ dispositivo_id: null }),
    ]
    for (const m of invalidos) {
      expect(() => leerAvisoImpresora(m), JSON.stringify(m)).not.toThrow()
      expect(leerAvisoImpresora(m), JSON.stringify(m)).toBeNull()
    }
  })
})

// RF-47 RF-39: el aviso de la impresora no bloquea (no es un modal: solo
// queda en el estado para mostrarse); solo los de este dispositivo.
describe('impresora store: avisos por WS (RF-47, RF-39)', () => {
  function store() {
    const audio = crearAudioFalso()
    const cliente: ClienteImpresora = { reimprimirUltimo: vi.fn(async () => ({ numeroTicket: 1 })), avisos: async () => [] }
    return { s: crearEstadoImpresora(cliente, audio), audio, cliente }
  }

  it('descartado del ticket → aviso con el mensaje del backend', () => {
    const { s, cliente } = store()
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'descartado', objeto: 'ticket', numeroTicket: 123, mensaje: MSG_DESCARTADO_TICKET })
    expect(s.estado.avisos.cajon).toBeNull()
    expect(cliente.reimprimirUltimo).not.toHaveBeenCalled()
    expect(s.estado.enviando).toBe(false)
  })

  it('descartado del cajón → aviso del cajón', () => {
    const { s } = store()
    s.alMensajeWS(msgImpresora({ objeto: 'cajon', mensaje: MSG_DESCARTADO_CAJON }), DISPOSITIVO)
    expect(s.estado.avisos.cajon).toMatchObject({ objeto: 'cajon', mensaje: MSG_DESCARTADO_CAJON })
    expect(s.estado.avisos.ticket).toBeNull()
  })

  it('reintentando también se muestra', () => {
    const { s } = store()
    const texto = 'No se pudo imprimir el ticket Nº 123. Reintentando…'
    s.alMensajeWS(msgImpresora({ estado: 'reintentando', mensaje: texto }), DISPOSITIVO)
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'reintentando', mensaje: texto })
  })

  it('ok del mismo objeto borra el aviso; ok de otro objeto no', () => {
    const { s } = store()
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    s.alMensajeWS(msgImpresora({ estado: 'ok', objeto: 'cajon', mensaje: 'Se abrió el cajón.' }), DISPOSITIVO)
    expect(s.estado.avisos.ticket).toMatchObject({ objeto: 'ticket', estado: 'descartado' })
    s.alMensajeWS(msgImpresora({ estado: 'ok', numero_ticket: 124, mensaje: 'Se imprimió el ticket Nº 124.' }), DISPOSITIVO)
    expect(s.estado.avisos.ticket).toBeNull()
  })

  it('ok sin aviso previo no muestra nada', () => {
    const { s } = store()
    s.alMensajeWS(msgImpresora({ estado: 'ok', mensaje: 'Se imprimió el ticket Nº 123.' }), DISPOSITIVO)
    expect(s.estado.avisos).toEqual({ ticket: null, cajon: null, caja: null })
  })

  // Revisión ronda 1 (revisor-caja): un aviso por objeto; uno no pisa al otro.
  it('ticket descartado y después cajón reintentando: quedan los dos; el ok de cada uno limpia solo el suyo', () => {
    const { s, audio } = store()
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    const textoCajon = 'No se pudo abrir el cajón. Reintentando…'
    s.alMensajeWS(msgImpresora({ estado: 'reintentando', objeto: 'cajon', numero_ticket: 124, mensaje: textoCajon }), DISPOSITIVO)
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'descartado', mensaje: MSG_DESCARTADO_TICKET })
    expect(s.estado.avisos.cajon).toMatchObject({ estado: 'reintentando', mensaje: textoCajon })
    expect(audio.llamadas).toEqual(['error', 'error'])
    s.alMensajeWS(msgImpresora({ estado: 'ok', objeto: 'cajon', numero_ticket: 124, mensaje: 'Se abrió el cajón.' }), DISPOSITIVO)
    expect(s.estado.avisos.cajon).toBeNull()
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'descartado' })
    expect(audio.llamadas).toEqual(['error', 'error'])
  })

  it('un aviso nuevo del mismo objeto reemplaza al anterior', () => {
    const { s } = store()
    s.alMensajeWS(msgImpresora({ estado: 'reintentando', mensaje: 'Reintentando…' }), DISPOSITIVO)
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'descartado', mensaje: MSG_DESCARTADO_TICKET })
  })

  // Revisión ronda 1 (revisor-caja), RF-31: la falla suena una vez.
  it('descartado suena error una vez; el mismo estado repetido no vuelve a sonar', () => {
    const { s, audio } = store()
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error'])
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error'])
  })

  it('el primer reintentando de un objeto suena; los siguientes no; el descartado posterior sí', () => {
    const { s, audio } = store()
    const r = (n: number) => msgImpresora({ estado: 'reintentando', mensaje: `Reintentando ${n}` })
    s.alMensajeWS(r(1), DISPOSITIVO)
    s.alMensajeWS(r(2), DISPOSITIVO)
    s.alMensajeWS(r(3), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error'])
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error', 'error'])
  })

  it('después de un ok, una falla nueva vuelve a sonar; el ok no suena', () => {
    const { s, audio } = store()
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    s.alMensajeWS(msgImpresora({ estado: 'ok', mensaje: 'Se imprimió el ticket Nº 123.' }), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error'])
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error', 'error'])
  })

  it('descartado de otro ticket del mismo objeto vuelve a sonar', () => {
    const { s, audio } = store()
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    s.alMensajeWS(msgImpresora({ numero_ticket: 124, mensaje: 'No se imprimió el ticket Nº 124.' }), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error', 'error'])
    expect(s.estado.avisos.ticket).toMatchObject({ numeroTicket: 124 })
  })

  it('de otro dispositivo, sin dispositivo propio, de otro tipo o inválido → se ignora', () => {
    const { s, audio } = store()
    s.alMensajeWS(msgImpresora({ dispositivo_id: DISPOSITIVO + 1 }), DISPOSITIVO)
    s.alMensajeWS(msgImpresora({}), null)
    s.alMensajeWS({ tipo: 'turno', datos: {} }, DISPOSITIVO)
    s.alMensajeWS(msgImpresora({ estado: 'roto' }), DISPOSITIVO)
    expect(s.estado.avisos).toEqual({ ticket: null, cajon: null, caja: null })
    expect(audio.llamadas).toEqual([])
  })

  it('cerrarAviso borra solo el de su objeto; el aviso no toca el mensaje de P', async () => {
    const { s } = store()
    await s.reimprimirUltimo()
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    s.alMensajeWS(msgImpresora({ objeto: 'cajon', mensaje: MSG_DESCARTADO_CAJON }), DISPOSITIVO)
    expect(s.estado.mensaje).toEqual({ texto: 'Reimprimiendo ticket Nº 1', error: false })
    s.cerrarAviso('ticket')
    expect(s.estado.avisos.ticket).toBeNull()
    expect(s.estado.avisos.cajon).toMatchObject({ objeto: 'cajon' })
    s.cerrarAviso('cajon')
    expect(s.estado.avisos.cajon).toBeNull()
    expect(s.estado.mensaje).not.toBeNull()
  })
})

// ---------------------------------------------------------------------------
// T-PC1-18: avisos de la impresora con objeto 'caja' (ticket interno de R,
// Alt+I e Y; Cierre X; Cierre Z y su reimpresión con F6). RN-13, ADR 0018:
// ventana corta y aviso que no bloquea; los textos los arma el backend
// (hardware/servicio, tanda 2). numero_ticket llega en 0.
// ---------------------------------------------------------------------------
const MSG_CAJA_RETIRO = 'No se imprimió el retiro. Revisá la impresora.'
const MSG_CAJA_Z = 'No se imprimió el Cierre Z Nº 12. Revisá la impresora y apretá F6 para reimprimir.'

describe('impresora: leerAvisoImpresora con objeto caja (T-PC1-18)', () => {
  it('objeto caja con numero_ticket 0 → aviso', () => {
    expect(leerAvisoImpresora(msgImpresora({ objeto: 'caja', numero_ticket: 0, mensaje: MSG_CAJA_Z }))).toEqual({
      estado: 'descartado',
      objeto: 'caja',
      numeroTicket: 0,
      dispositivoId: DISPOSITIVO,
      mensaje: MSG_CAJA_Z,
    })
  })
})

// L9 (FIX-20261229-simulacion-3): un aviso que se perdió con la conexión cortada se pregunta al volver.
describe('impresora store: al volver la conexión (RF-39, RF-47, RF-31, L9)', () => {
  type Vigente = { aviso: Record<string, unknown>; hace: number }
  function store(alPreguntar: () => Vigente[] | Promise<Vigente[]>) {
    const audio = crearAudioFalso()
    let ahora = 0
    const avisos = vi.fn(async () =>
      (await alPreguntar()).map((v) => ({ aviso: leerAvisoImpresora(msgImpresora(v.aviso))!, haceSegundos: v.hace })),
    )
    const s = crearEstadoImpresora({ reimprimirUltimo: vi.fn(async () => ({ numeroTicket: 1 })), avisos }, audio, () => ahora)
    const corte = async (segundos: number) => {
      s.alCambiarConexion('sin_conexion', DISPOSITIVO)
      ahora += segundos * 1000
      s.alCambiarConexion('conectado', DISPOSITIVO)
      await vi.waitFor(() => expect(avisos).toHaveBeenCalled())
      await new Promise((r) => setTimeout(r))
    }
    return { s, audio, avisos, corte }
  }
  const REINTENTANDO = { estado: 'reintentando', mensaje: 'No se pudo imprimir el ticket Nº 123. Reintentando…' }

  it('salió mientras no había conexión: se va el «Reintentando…»', async () => {
    const { s, audio, corte } = store(() => [])
    s.alMensajeWS(msgImpresora(REINTENTANDO), DISPOSITIVO)
    await corte(30)
    expect(s.estado.avisos.ticket).toBeNull()
    expect(audio.llamadas).toEqual(['error'])
  })

  it('no salió: el «Reintentando…» pasa al aviso final y suena una vez', async () => {
    const { s, audio, corte } = store(() => [{ aviso: {}, hace: 5 }])
    s.alMensajeWS(msgImpresora(REINTENTANDO), DISPOSITIVO)
    await corte(30)
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'descartado', mensaje: MSG_DESCARTADO_TICKET })
    expect(audio.llamadas).toEqual(['error', 'error'])
  })

  it('la falla empezó sin conexión: se avisa al volver', async () => {
    const { s, audio, corte } = store(() => [{ aviso: { objeto: 'cajon', mensaje: MSG_DESCARTADO_CAJON }, hace: 10 }])
    await corte(30)
    expect(s.estado.avisos.cajon).toMatchObject({ mensaje: MSG_DESCARTADO_CAJON })
    expect(audio.llamadas).toEqual(['error'])
  })

  it('un aviso de antes del corte que ya se cerró no vuelve, y el que sigue a la vista no vuelve a sonar', async () => {
    const { s, audio, corte } = store(() => [{ aviso: {}, hace: 600 }, { aviso: { objeto: 'cajon', mensaje: MSG_DESCARTADO_CAJON }, hace: 600 }])
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    s.alMensajeWS(msgImpresora({ objeto: 'cajon', mensaje: MSG_DESCARTADO_CAJON }), DISPOSITIVO)
    s.cerrarAviso('ticket')
    await corte(30)
    expect(s.estado.avisos.ticket).toBeNull()
    expect(s.estado.avisos.cajon).toMatchObject({ mensaje: MSG_DESCARTADO_CAJON })
    expect(audio.llamadas).toEqual(['error', 'error'])
  })

  it('uno que se cierra durante el corte no vuelve; uno nuevo de ese mismo objeto, sí', async () => {
    let hace = 32
    const { s, audio, corte } = store(() => [{ aviso: {}, hace }])
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    s.alCambiarConexion('sin_conexion', DISPOSITIVO)
    s.cerrarAviso('ticket')
    await corte(30)
    expect(s.estado.avisos.ticket).toBeNull()
    expect(audio.llamadas).toEqual(['error'])
    hace = 10
    await corte(30)
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'descartado' })
  })

  it('un aviso final a la vista queda aunque el sistema se haya reiniciado y no lo recuerde', async () => {
    const { s, corte } = store(() => [])
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    await corte(30)
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'descartado' })
  })

  it('lo que llega por /ws mientras se pregunta es más nuevo que la respuesta', async () => {
    let soltar: (v: Vigente[]) => void = () => {}
    const { s, corte } = store(() => new Promise((r) => (soltar = r)))
    s.alMensajeWS(msgImpresora(REINTENTANDO), DISPOSITIVO)
    await corte(30)
    s.alMensajeWS(msgImpresora({ estado: 'ok', mensaje: 'Se imprimió el ticket Nº 123.' }), DISPOSITIVO)
    soltar([{ aviso: REINTENTANDO, hace: 5 }])
    await new Promise((r) => setTimeout(r))
    expect(s.estado.avisos.ticket).toBeNull()
  })

  it('la primera conexión no pregunta; si preguntar falla queda como estaba y se vuelve a preguntar en la próxima', async () => {
    let falla = true
    const { s, avisos, corte } = store(() => {
      if (falla) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 500)
      return []
    })
    s.alCambiarConexion('conectando', DISPOSITIVO)
    s.alCambiarConexion('conectado', DISPOSITIVO)
    expect(avisos).not.toHaveBeenCalled()
    s.alMensajeWS(msgImpresora(REINTENTANDO), DISPOSITIVO)
    await corte(30)
    expect(s.estado.avisos.ticket).toMatchObject({ estado: 'reintentando' })
    falla = false
    await corte(1)
    await vi.waitFor(() => expect(s.estado.avisos.ticket).toBeNull())
  })

  it('el cliente lee la lista y saltea lo que no entiende', async () => {
    const { cliente, llamadas } = clienteReal({
      estado: 200,
      cuerpo: { avisos: [{ estado: 'descartado', objeto: 'ticket', numero_ticket: 123, dispositivo_id: DISPOSITIVO, mensaje: MSG_DESCARTADO_TICKET, hace_segundos: 4 }, { objeto: 'x' }] },
    })
    expect(await cliente.avisos()).toEqual([
      { aviso: { estado: 'descartado', objeto: 'ticket', numeroTicket: 123, dispositivoId: DISPOSITIVO, mensaje: MSG_DESCARTADO_TICKET }, haceSegundos: 4 },
    ])
    expect(llamadas[0].ruta).toBe('/api/impresora/avisos')
  })
})

describe('impresora store: avisos de caja (RN-13, ADR 0018, T-PC1-18)', () => {
  function store() {
    const audio = crearAudioFalso()
    const cliente: ClienteImpresora = { reimprimirUltimo: vi.fn(async () => ({ numeroTicket: 1 })), avisos: async () => [] }
    return { s: crearEstadoImpresora(cliente, audio), audio, cliente }
  }
  const caja = (datos: Record<string, unknown>) => msgImpresora({ objeto: 'caja', numero_ticket: 0, ...datos })

  it('descartado del Cierre Z → aviso de caja con el mensaje del backend; no toca ticket ni cajón; no bloquea', async () => {
    const { s, audio, cliente } = store()
    s.alMensajeWS(caja({ mensaje: MSG_CAJA_Z }), DISPOSITIVO)
    expect(s.estado.avisos.caja).toMatchObject({ estado: 'descartado', objeto: 'caja', mensaje: MSG_CAJA_Z })
    expect(s.estado.avisos.ticket).toBeNull()
    expect(s.estado.avisos.cajon).toBeNull()
    expect(s.estado.enviando).toBe(false)
    expect(audio.llamadas).toEqual(['error'])
    // No bloquea: P sigue reimprimiendo con el aviso a la vista.
    await expect(s.reimprimirUltimo()).resolves.toBe(true)
    expect(cliente.reimprimirUltimo).toHaveBeenCalledTimes(1)
    expect(s.estado.avisos.caja).toMatchObject({ mensaje: MSG_CAJA_Z })
  })

  it('ok de caja borra el aviso de caja y no los otros', () => {
    const { s } = store()
    s.alMensajeWS(msgImpresora({}), DISPOSITIVO)
    s.alMensajeWS(caja({ mensaje: MSG_CAJA_RETIRO }), DISPOSITIVO)
    s.alMensajeWS(caja({ estado: 'ok', mensaje: 'Se imprimió el retiro.' }), DISPOSITIVO)
    expect(s.estado.avisos.caja).toBeNull()
    expect(s.estado.avisos.ticket).toMatchObject({ objeto: 'ticket' })
  })

  it('dos fallas distintas de caja (retiro y después Cierre Z) suenan las dos aunque las dos traigan numero_ticket 0', () => {
    const { s, audio } = store()
    s.alMensajeWS(caja({ mensaje: MSG_CAJA_RETIRO }), DISPOSITIVO)
    s.alMensajeWS(caja({ mensaje: MSG_CAJA_Z }), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error', 'error'])
    expect(s.estado.avisos.caja).toMatchObject({ mensaje: MSG_CAJA_Z })
    // La misma falla repetida no vuelve a sonar.
    s.alMensajeWS(caja({ mensaje: MSG_CAJA_Z }), DISPOSITIVO)
    expect(audio.llamadas).toEqual(['error', 'error'])
  })

  it('cerrarAviso("caja") borra solo el de caja', () => {
    const { s } = store()
    s.alMensajeWS(caja({ mensaje: MSG_CAJA_Z }), DISPOSITIVO)
    s.alMensajeWS(msgImpresora({ objeto: 'cajon', mensaje: MSG_DESCARTADO_CAJON }), DISPOSITIVO)
    s.cerrarAviso('caja')
    expect(s.estado.avisos.caja).toBeNull()
    expect(s.estado.avisos.cajon).toMatchObject({ objeto: 'cajon' })
  })

  it('de otro dispositivo se ignora', () => {
    const { s, audio } = store()
    s.alMensajeWS(caja({ mensaje: MSG_CAJA_Z, dispositivo_id: DISPOSITIVO + 1 }), DISPOSITIVO)
    expect(s.estado.avisos.caja).toBeNull()
    expect(audio.llamadas).toEqual([])
  })
})
