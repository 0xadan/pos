// RF-02 (tickets en espera), RF-05 (offline), RNF-03 (sin internet, sin
// reintentos), RNF-09 (cliente reutilizable en PWA), RNF-12 (enteros sin
// float) y RNF-15 (UTC → America/Argentina/Buenos_Aires): pruebas Vitest del
// cliente HTTP y helpers puros de espera. Plan T-PC1-14.
//
// Contrato que asumen estas pruebas (frontend/src/lib/espera.ts):
//
//   export interface ResultadoListarEspera {
//     tickets: VentaTicket[]
//     cantidad: number
//   }
//   export interface ResultadoPausa {
//     pausada: VentaTicket
//     enEspera: number
//   }
//   export interface ResultadoRetoma {
//     venta: VentaTicket
//     autoPausada: VentaTicket | null
//     enEspera: number
//   }
//   export interface ClienteEspera {
//     listar(): Promise<ResultadoListarEspera>
//     pausar(): Promise<ResultadoPausa>
//     retomar(ventaId: number): Promise<ResultadoRetoma>
//   }
//   export function crearClienteEspera(api: Api): ClienteEspera
//   // Hora en America/Argentina/Buenos_Aires: "HH:mm" si es el mismo día BA que
//   // ahora (default new Date()), o "dd/MM HH:mm" si es de otro día.
//   export function formatearHoraEspera(fechaHoraIso: string, ahora?: Date): string
//   // Resumen corto de ítems (sin floats, pesables en "0,250 kg") truncado con "+N más".
//   export function resumenItemsEspera(items: readonly ItemTicket[], max?: number): string
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteEspera, formatearHoraEspera, resumenItemsEspera } from './espera'
import type { ItemTicket } from './ticket'

const VENTA_PAUSADA_JSON = {
  id: 21,
  numero_ticket: 7,
  turno_id: 2,
  estado: 'Pausada',
  fecha_hora: '2026-12-02T01:30:00.000Z',
  total_bruto_centavos: 1_250_000,
  ajustes_centavos: 0,
  total_final_centavos: 1_250_000,
  unidades: 10,
  ultimo_item_id: 14,
  items: [
    {
      id: 11,
      producto_id: 7,
      tipo: 'PRODUCTO',
      descripcion: 'Coca-Cola 2.25L',
      cantidad_milesimas: 2000,
      unidades_por_pack: 1,
      precio_unitario_centavos: 150_000,
      importe_centavos: 300_000,
    },
    {
      id: 14,
      producto_id: 30,
      tipo: 'PESABLE',
      descripcion: 'Jamón cocido',
      cantidad_milesimas: 250,
      unidades_por_pack: 1,
      precio_unitario_centavos: 1_200_000,
      importe_centavos: 300_000,
    },
  ],
}

const VENTA_AUTOPAUSADA_JSON = {
  ...VENTA_PAUSADA_JSON,
  id: 22,
  numero_ticket: 8,
  total_bruto_centavos: 150_000,
  total_final_centavos: 150_000,
  unidades: 1,
  ultimo_item_id: 15,
  items: [
    {
      id: 15,
      producto_id: 7,
      tipo: 'PRODUCTO',
      descripcion: 'Coca-Cola 2.25L',
      cantidad_milesimas: 1000,
      unidades_por_pack: 1,
      precio_unitario_centavos: 150_000,
      importe_centavos: 150_000,
    },
  ],
}

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function fetchFalso(...respuestas: Array<Response | Error>) {
  return vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return r
  })
}

function cliente(f: ReturnType<typeof fetchFalso>) {
  return crearClienteEspera(crearApi({ fetch: f as unknown as typeof fetch }))
}

async function capturar(p: Promise<unknown>): Promise<ErrorApi> {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(ErrorApi)
    return e as ErrorApi
  }
  throw new Error('se esperaba un error')
}

// RF-02, RF-05, RNF-03, RNF-09, RNF-12: cliente HTTP de espera.
describe('espera API: crearClienteEspera', () => {
  it('listar, pausar y retomar mapean *_centavos/*_milesimas enteros sin cuerpo en POST', async () => {
    const ventaRetomada = { ...VENTA_PAUSADA_JSON, estado: 'EnCurso' }
    const f = fetchFalso(
      respuesta(200, { tickets: [VENTA_PAUSADA_JSON], cantidad: 1 }),
      respuesta(200, { venta: null, pausada: VENTA_PAUSADA_JSON, en_espera: 1 }),
      respuesta(200, { venta: ventaRetomada, auto_pausada: null, en_espera: 0 }),
      respuesta(200, { venta: ventaRetomada, auto_pausada: VENTA_AUTOPAUSADA_JSON, en_espera: 1 }),
    )
    const c = cliente(f)

    const lista = await c.listar()
    expect(f.mock.calls[0][0]).toBe('/api/caja/espera')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
    expect(lista.cantidad).toBe(1)
    expect(lista.tickets).toHaveLength(1)
    expect(lista.tickets[0]).toMatchObject({
      id: 21,
      numeroTicket: 7,
      estado: 'Pausada',
      totalFinalCentavos: 1_250_000,
      unidades: 10,
      ultimoItemId: 14,
    })
    expect(lista.tickets[0].items[1]).toMatchObject({
      tipo: 'PESABLE',
      cantidadMilesimas: 250,
      precioUnitarioCentavos: 1_200_000,
      importeCentavos: 300_000,
    })

    const pausa = await c.pausar()
    expect(f.mock.calls[1][0]).toBe('/api/caja/ticket/espera')
    expect(f.mock.calls[1][1]?.method).toBe('POST')
    expect(f.mock.calls[1][1]?.body).toBeUndefined()
    expect(pausa.enEspera).toBe(1)
    expect(pausa.pausada.id).toBe(21)

    const retSinAuto = await c.retomar(21)
    expect(f.mock.calls[2][0]).toBe('/api/caja/espera/21/retomar')
    expect(f.mock.calls[2][1]?.method).toBe('POST')
    expect(f.mock.calls[2][1]?.body).toBeUndefined()
    expect(retSinAuto.venta.estado).toBe('EnCurso')
    expect(retSinAuto.autoPausada).toBeNull()
    expect(retSinAuto.enEspera).toBe(0)

    const retConAuto = await c.retomar(21)
    expect(retConAuto.autoPausada?.id).toBe(22)
    expect(retConAuto.autoPausada?.estado).toBe('Pausada')
    expect(retConAuto.enEspera).toBe(1)
  })

  it('rechaza id inválido localmente sin llamar a fetch', async () => {
    const f = fetchFalso(respuesta(200, { tickets: [], cantidad: 0 }))
    const c = cliente(f)

    for (const malo of [0, -1, 1.5, Number.NaN, Infinity]) {
      const e = await capturar(c.retomar(malo))
      expect(e.codigo, String(malo)).toBe('datos_invalidos')
    }
    expect(f).not.toHaveBeenCalled()
  })

  it('traduce 409 ticket_vacio / sin_turno / 404 no_existe y nunca reintenta POST offline', async () => {
    const casos: Array<[number, string, string]> = [
      [409, 'ticket_vacio', 'No hay ítems en el ticket para enviar a espera.'],
      [409, 'sin_turno', 'Abrí la caja con F antes de vender.'],
      [409, 'transicion_invalida', 'No se puede hacer ese cambio en el estado actual de la venta.'],
    ]
    for (const [estado, codigo, mensaje] of casos) {
      const f = fetchFalso(respuesta(estado, { error: { codigo, mensaje } }))
      const e = await capturar(cliente(f).pausar())
      expect(e.codigo).toBe(codigo)
      expect(e.estado).toBe(estado)
      expect(e.message).toBe(mensaje)
    }

    const fNoExiste = fetchFalso(respuesta(404, { error: { codigo: 'no_existe', mensaje: 'Ese ticket no existe.' } }))
    const eNoExiste = await capturar(cliente(fNoExiste).retomar(999))
    expect(eNoExiste.codigo).toBe('no_existe')
    expect(eNoExiste.estado).toBe(404)

    // Offline: POST pausar y POST retomar no reintentan tras falla de red.
    const fRedPausar = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, { venta: null, pausada: VENTA_PAUSADA_JSON, en_espera: 1 }))
    const eRed1 = await capturar(cliente(fRedPausar).pausar())
    expect(eRed1.codigo).toBe('sin_conexion')
    expect(fRedPausar).toHaveBeenCalledTimes(1)

    const fRedRetomar = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, { venta: VENTA_PAUSADA_JSON, auto_pausada: null, en_espera: 0 }))
    const eRed2 = await capturar(cliente(fRedRetomar).retomar(21))
    expect(eRed2.codigo).toBe('sin_conexion')
    expect(fRedRetomar).toHaveBeenCalledTimes(1)
  })
})

// RF-02, RNF-15: formateo de hora UTC en America/Argentina/Buenos_Aires y
// cruce de medianoche UTC/BA (2026-12-02T01:30:00.000Z → 01/12 22:30).
describe('espera helpers: formatearHoraEspera', () => {
  it('muestra HH:mm cuando es el mismo día en Buenos Aires', () => {
    const ahoraMismoDiaBA = new Date('2026-12-02T02:00:00.000Z') // 01/12 23:00 BA (aunque UTC sea 02/12)
    expect(formatearHoraEspera('2026-12-02T01:30:00.000Z', ahoraMismoDiaBA)).toBe('22:30')

    const tarde = new Date('2026-12-02T20:15:00.000Z') // 02/12 17:15 BA
    expect(formatearHoraEspera('2026-12-02T12:05:00.000Z', tarde)).toBe('09:05')
  })

  it('muestra dd/MM HH:mm cuando en Buenos Aires pertenece a otro día', () => {
    const diaSiguienteBA = new Date('2026-12-02T12:00:00.000Z') // 02/12 09:00 BA
    expect(formatearHoraEspera('2026-12-02T01:30:00.000Z', diaSiguienteBA)).toBe('01/12 22:30')
  })
})

// RF-02, RNF-12: resumen corto de ítems sin floats, con pesables en kg y "+N más".
describe('espera helpers: resumenItemsEspera', () => {
  const item = (id: number, parcial: Partial<ItemTicket>): ItemTicket => ({
    id,
    productoId: id,
    tipo: 'PRODUCTO',
    descripcion: `Artículo ${id}`,
    cantidadMilesimas: 1000,
    unidadesPorPack: 1,
    precioUnitarioCentavos: 100_000,
    importeCentavos: 100_000,
    ...parcial,
  })

  it('devuelve vacío sin ítems y formatea cantidades/pesables sin floats', () => {
    expect(resumenItemsEspera([])).toBe('')

    const res = resumenItemsEspera([
      item(1, { descripcion: 'Coca-Cola 2.25L', cantidadMilesimas: 3000 }),
      item(2, { tipo: 'PESABLE', descripcion: 'Jamón cocido', cantidadMilesimas: 250 }),
    ])
    expect(res).toContain('Coca-Cola 2.25L')
    expect(res).toContain('3')
    expect(res).toContain('Jamón cocido')
    expect(res).toContain('0,250 kg')
    expect(res).not.toContain('0.25')
    expect(res).not.toContain('más')
  })

  it('trunca listas largas con "+N más"', () => {
    const items = [
      item(1, { descripcion: 'Coca-Cola 2.25L' }),
      item(2, { descripcion: 'Pan' }),
      item(3, { descripcion: 'Yerba Mate' }),
      item(4, { descripcion: 'Jamón cocido', tipo: 'PESABLE', cantidadMilesimas: 250 }),
      item(5, { descripcion: 'Azúcar' }),
    ]

    const conMax2 = resumenItemsEspera(items, 2)
    expect(conMax2).toContain('Coca-Cola 2.25L')
    expect(conMax2).toContain('Pan')
    expect(conMax2).not.toContain('Yerba Mate')
    expect(conMax2).toContain('+3 más')

    const porDefecto = resumenItemsEspera(items)
    expect(porDefecto).toMatch(/\+\d+ más$/)
  })
})
