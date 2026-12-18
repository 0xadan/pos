// T-PC5-12 tanda 1: cliente de combos sugeridos y resultado. RF-85, RN-25, RN-17, HU-11 @PC-5, CP-61, RNF-12.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteCombosApi } from './combosApi'
import combos from './fixtures/combos.json'
import resultados from './fixtures/resultadoOferta.json'
import oferta from './fixtures/oferta.json'

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}
function fetchFalso(...rs: Array<Response | Error>) {
  return vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = rs.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return r
  })
}
const cliente = (f: ReturnType<typeof fetchFalso>) => crearClienteCombosApi(crearApi({ fetch: f as unknown as typeof fetch }))
const clon = <T>(v: T): T => JSON.parse(JSON.stringify(v)) as T

describe('combosApi: sugerencias (RF-85, HU-11 @PC-5)', () => {
  it('GET /api/ofertas/sugerencias mapea campo por campo', async () => {
    const f = fetchFalso(respuesta(200, combos))
    const r = await cliente(f).sugerencias()
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/sugerencias')
    expect(r).toMatchObject({ dias: 90, ticketsPeriodo: 2400, minimoTickets: 8, margenMinimoPb: 1500 })
    expect(r.sugerencias).toHaveLength(7)
    expect(r.sugerencias[0]).toEqual({
      titulo: 'Hamburguesas Paty x4 + Pan de hamburguesa x4 → Cheddar en fetas 150 g',
      disparadores: [
        { productoId: 3, nombre: 'Hamburguesas Paty x4', tickets: 120 },
        { productoId: 4, nombre: 'Pan de hamburguesa x4', tickets: 96 },
      ],
      complemento: { productoId: 5, nombre: 'Cheddar en fetas 150 g', tickets: 60 },
      ticketsGrupo: 35,
      ticketsDisparadores: 120,
      frecuenciaPb: 2916,
      precioNormalCentavos: 560000,
      costoTotalCentavos: 420000,
      costoEstimado: false,
      descuentoMaximoSeguroCentavos: 42000,
      descuentoPropuestoCentavos: 21000,
      aviso: null,
      aceptable: true,
      ofertaExistenteId: null,
      solapaConOfertaId: null,
    })
  })
  it('conserva aviso, oferta_existente_id y solapa_con_oferta_id cuando traen valor', async () => {
    const r = await cliente(fetchFalso(respuesta(200, combos))).sugerencias()
    expect(r.sugerencias[2]).toMatchObject({ solapaConOfertaId: 7, ofertaExistenteId: null, aviso: expect.stringContaining('Combo mate') })
    expect(r.sugerencias[4]).toMatchObject({ ofertaExistenteId: 9, solapaConOfertaId: null })
    expect(r.sugerencias[3].costoEstimado).toBe(true)
    expect(r.sugerencias[5]).toMatchObject({ aceptable: false, descuentoMaximoSeguroCentavos: 0, descuentoPropuestoCentavos: 0 })
  })
  it('un importe no entero tira el pedido (nada de float)', async () => {
    const j = clon(combos)
    ;(j.sugerencias[0] as { descuento_maximo_seguro_centavos: number }).descuento_maximo_seguro_centavos = 420.5
    await expect(cliente(fetchFalso(respuesta(200, j))).sugerencias()).rejects.toBeInstanceOf(ErrorApi)
  })
})

describe('combosApi: aceptar (RF-85, RN-25, CP-61)', () => {
  it('POST con el cuerpo exacto {"disparadores":[1,2],"complemento_id":3}, sin montos', async () => {
    const f = fetchFalso(respuesta(201, { oferta: { ...oferta.oferta, estado: 'BORRADOR', origen: 'SUGERIDA', tipo: 'CRUZADA' } }))
    const o = await cliente(f).aceptar({ disparadores: [1, 2], complementoId: 3 })
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/sugerencias/aceptar')
    const init = f.mock.calls[0][1]
    expect(init?.method).toBe('POST')
    expect(init?.body).toBe('{"disparadores":[1,2],"complemento_id":3}')
    expect(o).toMatchObject({ estado: 'BORRADOR', origen: 'SUGERIDA', tipo: 'CRUZADA' })
  })
  it('el 409 conserva codigo y mensaje', async () => {
    const f = fetchFalso(respuesta(409, { error: { codigo: 'sugerencia_vencida', mensaje: 'Esa sugerencia ya no sale de las ventas.' } }))
    const e = await cliente(f).aceptar({ disparadores: [1], complementoId: 2 }).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect(e).toMatchObject({ codigo: 'sugerencia_vencida', message: 'Esa sugerencia ya no sale de las ventas.', estado: 409 })
  })
})

describe('combosApi: resultado (RF-85 b, RN-26, RN-17)', () => {
  it('GET /api/ofertas/12/resultado mapea los totales y los avisos de comisión', async () => {
    const f = fetchFalso(respuesta(200, resultados.sinComision))
    const r = await cliente(f).resultado(16)
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/16/resultado')
    expect(r.tipo).toBe('CANTIDAD')
    expect(r.conjunto).toEqual({
      montoCentavos: 20300000,
      costoCentavos: 16820000,
      gananciaCentavos: 3480000,
      comisionCentavos: 124000,
      netaCentavos: 3356000,
      gananciaTipo: 'real',
      comisionTipo: 'real',
      margenRequeridoCentavos: 2523000,
      cumplePiso: true,
    })
    expect(r.avisosComision).toEqual([{ cuentaCobroId: 2, mensaje: 'La cuenta «Almacén MP» no tiene comisión de QR cargada: se toma como cero.' }])
  })
  it('un ganancia_tipo desconocido o un importe no entero tiran', async () => {
    const a = clon(resultados.parcial)
    a.conjunto.ganancia_tipo = 'rara'
    await expect(cliente(fetchFalso(respuesta(200, a))).resultado(12)).rejects.toBeInstanceOf(ErrorApi)
    const b = clon(resultados.parcial)
    b.conjunto.neta_centavos = 10.5
    await expect(cliente(fetchFalso(respuesta(200, b))).resultado(12)).rejects.toBeInstanceOf(ErrorApi)
  })
  it('el 409 oferta_sin_resultado llega tal cual', async () => {
    const f = fetchFalso(respuesta(409, { error: { codigo: 'oferta_sin_resultado', mensaje: 'Esa oferta todavía es un borrador: no tiene resultado.' } }))
    await expect(cliente(f).resultado(3)).rejects.toMatchObject({ codigo: 'oferta_sin_resultado', estado: 409 })
  })
})
