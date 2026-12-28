// RF-02 (tickets en espera), RF-05 (offline y recarga al reconectar WS),
// RF-20 (sincronización con turno abierto), RF-31 (audio.error() en
// ticket_vacio o fallo), RF-68 (restaura destacado y unidades al retomar) y
// RNF-03: pruebas Vitest del store de espera con runas y dobles falsos.
// Importar el módulo no dispara pedidos HTTP. Plan T-PC1-14.
//
// Contrato que asumen estas pruebas (frontend/src/stores/espera.svelte.ts):
//
//   export interface EstadoEsperaDatos {
//     abierto: boolean
//     tickets: VentaTicket[]
//     cantidad: number
//     seleccion: number             // -1 si tickets está vacío; 0..tickets.length-1 si hay
//     cargando: boolean
//     enviando: boolean
//     error: string | null
//   }
//   export interface EstadoEspera {
//     readonly estado: EstadoEsperaDatos
//     cargar(): Promise<void>
//     limpiar(): void
//     alCambiarEstadoTurno(carga: CargaTurno): void
//     alCambiarConexion(e: EstadoConexion, turnoAbierto: boolean): void
//     abrir(): Promise<void>
//     cerrar(): void
//     moverSeleccion(delta: -1 | 1): void
//     seleccionar(indice: number): void
//     pausar(): Promise<boolean>
//     retomar(id: number): Promise<boolean>
//   }
//   export function crearEstadoEspera(
//     cliente: ClienteEspera,
//     ticket: Pick<EstadoTicket, 'establecerVenta'>,
//     audio: ReproductorAudio,
//   ): EstadoEspera
//   export const clienteEspera: ClienteEspera
//   export const espera: EstadoEspera
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearAudioFalso } from '../lib/audio'
import type { ClienteEspera, ResultadoListarEspera, ResultadoPausa, ResultadoRetoma } from '../lib/espera'
import type { VentaTicket } from '../lib/ticket'
import { crearEstadoEspera } from './espera.svelte'
import type { EstadoTicket } from './ticket.svelte'

function ventaPausada(id: number, numeroTicket: number, total: number, ultimoItemId = id * 10): VentaTicket {
  return {
    id,
    numeroTicket,
    turnoId: 1,
    estado: 'Pausada',
    fechaHora: '2026-12-02T01:30:00.000Z',
    totalBrutoCentavos: total,
    ajustesCentavos: 0,
    totalFinalCentavos: total,
    unidades: 1,
    ultimoItemId,
    items: [
      {
        id: ultimoItemId,
        productoId: 10,
        tipo: 'PRODUCTO',
        descripcion: `Producto ${numeroTicket}`,
        cantidadMilesimas: 1000,
        unidadesPorPack: 1,
        precioUnitarioCentavos: total,
        importeCentavos: total,
      },
    ],
  }
}

function ticketFalso() {
  return {
    establecerVenta: vi.fn(),
  } satisfies Pick<EstadoTicket, 'establecerVenta'>
}

function clienteFalso(op: {
  listar?: Array<ResultadoListarEspera | Error>
  pausar?: () => Promise<ResultadoPausa>
  retomar?: (ventaId: number) => Promise<ResultadoRetoma>
} = {}) {
  const listas = [...(op.listar ?? [{ tickets: [], cantidad: 0 }])]
  return {
    listar: vi.fn(async (): Promise<ResultadoListarEspera> => {
      const r = listas.length > 1 ? listas.shift() : listas[0]
      if (r === undefined) throw new Error('cliente falso sin respuesta')
      if (r instanceof Error) throw r
      return r
    }),
    pausar: vi.fn(
      op.pausar ??
        (async () => ({
          pausada: ventaPausada(1, 1, 150_000),
          enEspera: 1,
        })),
    ),
    retomar: vi.fn(
      op.retomar ??
        (async (ventaId) => ({
          venta: { ...ventaPausada(ventaId, 1, 150_000), estado: 'EnCurso' },
          autoPausada: null,
          enEspera: 0,
        })),
    ),
  } satisfies ClienteEspera
}

// RF-02, RF-05, RF-20, RNF-03: sincronización de cantidad con turno y reconexión WS.
describe('espera store: ciclo de turno y reconexión WS', () => {
  it('no pide sin turno; sincroniza cantidad al abrir, al reconectar WS y limpia al cerrar turno', async () => {
    const v1 = ventaPausada(10, 4, 300_000)
    const v2 = ventaPausada(11, 5, 450_000)
    const c = clienteFalso({
      listar: [
        { tickets: [v1], cantidad: 1 },
        { tickets: [v2, v1], cantidad: 2 },
      ],
    })
    const s = crearEstadoEspera(c, ticketFalso(), crearAudioFalso())

    expect(s.estado.abierto).toBe(false)
    expect(s.estado.cantidad).toBe(0)
    expect(s.estado.seleccion).toBe(-1)

    s.alCambiarEstadoTurno('cargando')
    s.alCambiarEstadoTurno('sin_turno')
    s.alCambiarEstadoTurno('error')
    s.alCambiarConexion('conectado', false)
    expect(c.listar).not.toHaveBeenCalled()

    s.alCambiarEstadoTurno('abierto')
    await vi.waitFor(() => expect(s.estado.cantidad).toBe(1))
    expect(c.listar).toHaveBeenCalledTimes(1)

    // Repetir conectado o abierto no vuelve a pedir; tras corte y reconexión sí.
    s.alCambiarEstadoTurno('abierto')
    s.alCambiarConexion('conectado', true)
    expect(c.listar).toHaveBeenCalledTimes(1)

    s.alCambiarConexion('sin_conexion', true)
    s.alCambiarConexion('conectado', true)
    await vi.waitFor(() => expect(s.estado.cantidad).toBe(2))
    expect(c.listar).toHaveBeenCalledTimes(2)

    s.alCambiarEstadoTurno('sin_turno')
    expect(s.estado.cantidad).toBe(0)
    expect(s.estado.tickets).toEqual([])
    expect(s.estado.abierto).toBe(false)
    expect(s.estado.seleccion).toBe(-1)
  })
})

// RF-02, RF-31: abrir con lista/vacío, descarte si se cierra en vuelo y navegación ↑/↓.
describe('espera store: abrir, descarte al cerrar y navegación ↑/↓', () => {
  it('abrir con lista selecciona el último; con vacía selecciona -1; moverSeleccion respeta topes', async () => {
    const t1 = ventaPausada(2, 8, 200_000)
    const t2 = ventaPausada(1, 7, 100_000)
    const c = clienteFalso({
      listar: [
        { tickets: [], cantidad: 0 },
        { tickets: [t1, t2], cantidad: 2 },
      ],
    })
    const s = crearEstadoEspera(c, ticketFalso(), crearAudioFalso())

    await s.abrir()
    expect(s.estado.abierto).toBe(true)
    expect(s.estado.tickets).toEqual([])
    expect(s.estado.cantidad).toBe(0)
    expect(s.estado.seleccion).toBe(-1)
    s.moverSeleccion(1)
    s.moverSeleccion(-1)
    expect(s.estado.seleccion).toBe(-1)

    s.cerrar()
    expect(s.estado.abierto).toBe(false)

    await s.abrir()
    expect(s.estado.abierto).toBe(true)
    expect(s.estado.tickets).toEqual([t1, t2])
    expect(s.estado.cantidad).toBe(2)
    // Arranca en el último guardado (C-En-espera: los más viejos arriba).
    expect(s.estado.seleccion).toBe(1)

    s.moverSeleccion(1)
    expect(s.estado.seleccion).toBe(1)
    s.moverSeleccion(-1)
    expect(s.estado.seleccion).toBe(0)
    s.moverSeleccion(-1)
    expect(s.estado.seleccion).toBe(0)
    s.moverSeleccion(1)
    expect(s.estado.seleccion).toBe(1)
    s.moverSeleccion(-1)

    s.seleccionar(1)
    expect(s.estado.seleccion).toBe(1)
    for (const malo of [-1, 2, 1.5, Number.NaN]) {
      s.seleccionar(malo)
      expect(s.estado.seleccion, String(malo)).toBe(1)
    }
  })

  it('descarta respuesta de abrir() si se llama cerrar() mientras estaba en vuelo', async () => {
    let resolver!: (r: ResultadoListarEspera) => void
    const c = {
      ...clienteFalso(),
      listar: vi.fn(
        () =>
          new Promise<ResultadoListarEspera>((r) => {
            resolver = r
          }),
      ),
    } satisfies ClienteEspera
    const s = crearEstadoEspera(c, ticketFalso(), crearAudioFalso())

    const p = s.abrir()
    expect(s.estado.abierto).toBe(true)
    expect(s.estado.cargando).toBe(true)

    s.cerrar()
    expect(s.estado.abierto).toBe(false)
    expect(s.estado.cargando).toBe(false)

    resolver({ tickets: [ventaPausada(9, 1, 150_000)], cantidad: 1 })
    await p
    expect(s.estado.abierto).toBe(false)
    expect(s.estado.tickets).toEqual([])
    expect(s.estado.cantidad).toBe(0)
  })
})

// RF-02, RF-05, RF-31, RF-68, RNF-03: pausar, retomar, bloqueo de
// doble envío y errores con audio.error().
describe('espera store: pausar y retomar', () => {
  it('pausar limpia ticket en curso, actualiza cantidad y bloquea doble envío', async () => {
    let resolverPausa!: (r: ResultadoPausa) => void
    const c = clienteFalso({
      pausar: () =>
        new Promise<ResultadoPausa>((r) => {
          resolverPausa = r
        }),
    })
    const t = ticketFalso()
    const audio = crearAudioFalso()
    const s = crearEstadoEspera(c, t, audio)

    const p1 = s.pausar()
    expect(s.estado.enviando).toBe(true)
    const p2 = s.pausar() // doble envío mientras espera
    expect(await p2).toBe(false)
    expect(c.pausar).toHaveBeenCalledTimes(1)

    resolverPausa({ pausada: ventaPausada(5, 2, 300_000), enEspera: 3 })
    expect(await p1).toBe(true)
    expect(s.estado.enviando).toBe(false)
    expect(s.estado.cantidad).toBe(3)
    expect(s.estado.error).toBeNull()
    expect(t.establecerVenta).toHaveBeenCalledWith(null)
    expect(audio.errores).toBe(0)
  })

  it('pausar con ticket_vacio o sin conexión suena audio.error() y devuelve false', async () => {
    const audio = crearAudioFalso()
    const t = ticketFalso()
    const cVacio = clienteFalso({
      pausar: async () => {
        throw new ErrorApi('ticket_vacio', 'No hay ítems en el ticket para enviar a espera.', 409)
      },
    })
    const s1 = crearEstadoEspera(cVacio, t, audio)
    expect(await s1.pausar()).toBe(false)
    expect(audio.errores).toBe(1)
    expect(s1.estado.error).toBe('No hay ítems en el ticket para enviar a espera.')
    expect(t.establecerVenta).not.toHaveBeenCalled()

    const cRed = clienteFalso({
      pausar: async () => {
        throw new ErrorApi('sin_conexion', 'x', 0)
      },
    })
    const s2 = crearEstadoEspera(cRed, t, audio)
    expect(await s2.pausar()).toBe(false)
    expect(audio.errores).toBe(2)
    expect(s2.estado.error).toBe(MENSAJE_SIN_CONEXION)
  })

  it('retomar actualiza ticket, actualiza cantidad, cierra modal y bloquea doble envío', async () => {
    const t1 = ventaPausada(10, 4, 750_000, 44)
    const t2 = ventaPausada(9, 3, 150_000, 33)
    const t2EnCurso: VentaTicket = { ...t2, estado: 'EnCurso' }
    let resolverRetoma!: (r: ResultadoRetoma) => void

    const c = clienteFalso({
      listar: [{ tickets: [t1, t2], cantidad: 2 }],
      retomar: () =>
        new Promise<ResultadoRetoma>((r) => {
          resolverRetoma = r
        }),
    })
    const t = ticketFalso()
    const audio = crearAudioFalso()
    const s = crearEstadoEspera(c, t, audio)

    await s.abrir()
    expect(s.objetivo()).toEqual({ tipo: 'ticket', id: 9 }) // t2, el último

    const p1 = s.retomar(9)
    expect(s.estado.enviando).toBe(true)
    expect(await s.retomar(9)).toBe(false) // bloquea doble envío
    expect(c.retomar).toHaveBeenCalledTimes(1)
    expect(c.retomar).toHaveBeenCalledWith(9)

    resolverRetoma({ venta: t2EnCurso, autoPausada: t1, enEspera: 1 })
    expect(await p1).toBe(true)
    expect(s.estado.enviando).toBe(false)
    expect(s.estado.abierto).toBe(false)
    expect(s.estado.cantidad).toBe(1)
    expect(s.estado.error).toBeNull()
    expect(t.establecerVenta).toHaveBeenCalledWith(t2EnCurso)
    expect(audio.errores).toBe(0)
  })

  it('retomar en fallo suena audio.error(), conserva modal abierto y sin un ticket válido no llama API', async () => {
    const t1 = ventaPausada(10, 4, 750_000)
    const cVacio = clienteFalso({ listar: [{ tickets: [], cantidad: 0 }] })
    const sVacio = crearEstadoEspera(cVacio, ticketFalso(), crearAudioFalso())
    await sVacio.abrir()
    expect(sVacio.objetivo()).toBeNull()
    for (const malo of [0, -1, 1.5, Number.NaN]) expect(await sVacio.retomar(malo), String(malo)).toBe(false)
    expect(cVacio.retomar).not.toHaveBeenCalled()

    const audio = crearAudioFalso()
    const t = ticketFalso()
    const cFalla = clienteFalso({
      listar: [{ tickets: [t1], cantidad: 1 }],
      retomar: async () => {
        throw new ErrorApi('transicion_invalida', 'No se puede hacer ese cambio en el estado actual de la venta.', 409)
      },
    })
    const sFalla = crearEstadoEspera(cFalla, t, audio)
    await sFalla.abrir()
    expect(await sFalla.retomar(10)).toBe(false)
    expect(audio.errores).toBe(1)
    expect(sFalla.estado.abierto).toBe(true)
    expect(sFalla.estado.error).toBe('No se puede hacer ese cambio en el estado actual de la venta.')
    expect(t.establecerVenta).not.toHaveBeenCalled()
  })
})
