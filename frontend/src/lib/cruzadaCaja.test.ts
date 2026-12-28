// RF-84 RN-25 CP-59 CP-61 @PC-5 HU-11 «Venta cruzada con piso de margen» (T-PC5-01, tanda 3): cliente del aviso de venta
// cruzada y lógica pura de la tarjeta (AD-2, AD-3 de la Parada 1). fetch falso, sin red ni DOM.
//
// Contrato que asumen estas pruebas (frontend/src/lib/cruzadaCaja.ts, plan «Tanda 3: caja»):
//
//   export interface ComplementoAviso { productoId: number; nombre: string; tipo: 'NORMAL' | 'PESABLE'; plu: number | null; cantidadMilesimas: number }
//   export interface AvisoCruzada { ofertaId: number; titulo: string; texto: string; descuentoCentavos: number; yaMostrado: boolean; complemento: ComplementoAviso }
//   export function crearClienteCruzada(api: Api): { aviso(signal?: AbortSignal): Promise<AvisoCruzada | null>; mostrado(ofertaId: number): Promise<void>; aceptado(ofertaId: number): Promise<void> }
//   export function claveAviso(ventaId: number, ofertaId: number): string                 // `${ventaId}:${ofertaId}`
//   export function tarjetaVisible(aviso: AvisoCruzada | null, ventaId: number, cerradas: ReadonlySet<string>, cobroAbierto: boolean): boolean
//   export function debeMarcarMostrado(aviso: AvisoCruzada | null, ventaId: number, mostradas: ReadonlySet<string>): boolean
//   export function crearConsultaAviso(pedir: (signal: AbortSignal) => Promise<AvisoCruzada | null>): { consultar(): Promise<{ vigente: boolean; aviso: AvisoCruzada | null }> }
//   export function multiplicadorComplemento(cantidadMilesimas: number): number            // entero >= 1 o lanza Error
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { cerradasDe, claveAviso, crearClienteCruzada, crearConsultaAviso, debeMarcarMostrado, guardarCerradas, leerCerradas, multiplicadorComplemento, tarjetaVisible, type AvisoCruzada } from './cruzadaCaja'
import fixture from './fixtures/avisoCruzada.json'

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
const cliente = (f: ReturnType<typeof fetchFalso>) => crearClienteCruzada(crearApi({ fetch: f as unknown as typeof fetch }))

const AVISO: AvisoCruzada = {
  ofertaId: 21,
  titulo: 'Hamburguesa + pan: 100 g de cheddar con $300 menos',
  texto: 'Con 4 hamburguesas y pan, 100 g de cheddar con $300 menos.',
  motivo: null,
  descuentoCentavos: 30_000,
  yaMostrado: false,
  faltaUna: false,
  complemento: { productoId: 33, nombre: 'Cheddar', tipo: 'PESABLE', plu: 101, cantidadMilesimas: 100 },
}
const VENTA = 40
const vacio = new Set<string>()

describe('cliente de la venta cruzada (RF-84)', () => {
  // RF-84: contrato del backend (avisoSalida)
  it('GET /api/caja/ofertas/aviso mapea el aviso en centavos y milésimas', async () => {
    const f = fetchFalso(respuesta(200, { aviso: fixture.aviso }))
    expect(await cliente(f).aviso()).toEqual(AVISO)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ofertas/aviso')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
  })
  // RF-84 CP-101: a una oferta por cantidad le falta una
  it('mapea falta_una y manda las cerradas en omitir', async () => {
    const f = fetchFalso(respuesta(200, { aviso: { ...fixture.aviso, falta_una: true } }))
    expect((await cliente(f).aviso(undefined, [21, 30]))?.faltaUna).toBe(true)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ofertas/aviso?omitir=21,30')
  })
  it('cerradasDe: solo las de esa venta', () => {
    expect(cerradasDe(4, new Set(['4:21', '40:22', '4:30']))).toEqual([21, 30])
  })
  it('{aviso: null} es null', async () => {
    expect(await cliente(fetchFalso(respuesta(200, { aviso: null }))).aviso()).toBeNull()
  })
  it('mostrado y aceptado hacen POST con oferta_id', async () => {
    const f = fetchFalso(respuesta(200, { aviso_id: 5 }), respuesta(200, { aviso_id: 5 }))
    const c = cliente(f)
    await c.mostrado(21)
    await c.aceptado(21)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ofertas/aviso/mostrado')
    expect(f.mock.calls[1][0]).toBe('/api/caja/ofertas/aviso/aceptado')
    for (const llamada of f.mock.calls) {
      expect(llamada[1]?.method).toBe('POST')
      expect(JSON.parse(String(llamada[1]?.body))).toEqual({ oferta_id: 21 })
    }
  })
  // CP-61: sin reintento a ciegas
  it('un error de red en aceptado se informa y no reintenta', async () => {
    const f = fetchFalso(new Error('red'))
    await expect(cliente(f).aceptado(21)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    expect(f).toHaveBeenCalledTimes(1)
  })
  it('el 409 aviso_no_corresponde llega con su mensaje', async () => {
    const f = fetchFalso(respuesta(409, { error: { codigo: 'aviso_no_corresponde', mensaje: 'Esa oferta ya no corresponde a este ticket.' } }))
    await expect(cliente(f).aceptado(21)).rejects.toMatchObject({ codigo: 'aviso_no_corresponde', estado: 409, message: 'Esa oferta ya no corresponde a este ticket.' })
  })
})

// RF-84 CP-101: solo la saca cerrarla; haberse mostrado antes (recargar, retomar el ticket) no la esconde.
describe('tarjetaVisible', () => {
  const cerrada = new Set([claveAviso(VENTA, AVISO.ofertaId)])
  it('se ve con aviso y sin cobro abierto, también si ya se había mostrado', () => {
    expect(tarjetaVisible(AVISO, VENTA, vacio, false)).toBe(true)
    expect(tarjetaVisible({ ...AVISO, yaMostrado: true }, VENTA, vacio, false)).toBe(true)
  })
  it('no se ve sin aviso, cerrada o con el cobro abierto', () => {
    expect(tarjetaVisible(null, VENTA, vacio, false)).toBe(false)
    expect(tarjetaVisible(AVISO, VENTA, cerrada, false)).toBe(false)
    expect(tarjetaVisible(AVISO, VENTA, vacio, true)).toBe(false)
  })
  it('cerrarla en la venta 40 no la cierra en la 41', () => {
    expect(tarjetaVisible(AVISO, 41, cerrada, false)).toBe(true)
  })
  it('las cerradas se guardan; lo guardado roto no rompe la caja', () => {
    let guardado: string | null = null
    guardarCerradas(cerrada, { setItem: (_k, v) => (guardado = v) })
    expect([...leerCerradas({ getItem: () => guardado })]).toEqual([...cerrada])
    for (const roto of [null, '{', '5', '[1]']) expect(leerCerradas({ getItem: () => roto }).size).toBe(0)
  })
})

describe('debeMarcarMostrado (una vez por venta y oferta)', () => {
  it('aviso nuevo: marca', () => {
    expect(debeMarcarMostrado(AVISO, VENTA, vacio)).toBe(true)
  })
  it('ya marcada por esta pantalla: no marca de nuevo', () => {
    expect(debeMarcarMostrado(AVISO, VENTA, new Set([claveAviso(VENTA, AVISO.ofertaId)]))).toBe(false)
  })
  it('ya_mostrado del backend: no marca', () => {
    expect(debeMarcarMostrado({ ...AVISO, yaMostrado: true }, VENTA, vacio)).toBe(false)
  })
  it('sin aviso: no marca', () => {
    expect(debeMarcarMostrado(null, VENTA, vacio)).toBe(false)
  })
})

describe('respuesta vieja del aviso (cambió el ticket mientras volaba)', () => {
  it('solo la última consulta es vigente: la anterior se descarta aunque llegue después', async () => {
    let soltarPrimera: (a: AvisoCruzada | null) => void = () => {}
    const pedidos: Array<Promise<AvisoCruzada | null>> = [new Promise((r) => (soltarPrimera = r)), Promise.resolve(null)]
    const consulta = crearConsultaAviso(() => pedidos.shift() as Promise<AvisoCruzada | null>)
    const primera = consulta.consultar()
    const segunda = consulta.consultar()
    expect(await segunda).toEqual({ vigente: true, aviso: null })
    soltarPrimera(AVISO)
    expect(await primera).toMatchObject({ vigente: false })
  })
  it('una consulta sin otra después es vigente y trae el aviso', async () => {
    const consulta = crearConsultaAviso(async () => AVISO)
    expect(await consulta.consultar()).toEqual({ vigente: true, aviso: AVISO })
  })
  // RF-84 T-NUE-111 (I22): los pedidos viejos no se acumulan en el backend
  it('una consulta nueva corta el pedido anterior y no el suyo', async () => {
    const cortes: AbortSignal[] = []
    const consulta = crearConsultaAviso(async (signal) => {
      cortes.push(signal)
      return AVISO
    })
    const primera = consulta.consultar()
    expect(cortes[0].aborted).toBe(false)
    const segunda = consulta.consultar()
    expect(cortes.map((s) => s.aborted)).toEqual([true, false])
    expect(await primera).toMatchObject({ vigente: false })
    expect(await segunda).toEqual({ vigente: true, aviso: AVISO })
  })
  it('el corte llega al pedido HTTP', async () => {
    const f = fetchFalso(respuesta(200, { aviso: null }))
    const corte = new AbortController()
    await cliente(f).aviso(corte.signal)
    expect(f.mock.calls[0][1]?.signal).toBe(corte.signal)
  })
  // RF-84: si falla no hay tarjeta (y no suena)
  it('si el pedido falla, el resultado vigente es sin aviso', async () => {
    const consulta = crearConsultaAviso(async () => {
      throw new Error('red')
    })
    expect(await consulta.consultar()).toEqual({ vigente: true, aviso: null })
  })
})

// RF-84 AD-3 (H3): el multiplicador de un complemento NORMAL sale de la cantidad en milésimas
describe('multiplicadorComplemento', () => {
  it('1000 milésimas = 1 unidad; 3000 = 3', () => {
    expect(multiplicadorComplemento(1000)).toBe(1)
    expect(multiplicadorComplemento(3000)).toBe(3)
  })
  it('1500, 0, negativos y menos de una unidad dan error', () => {
    for (const m of [1500, 0, -1000, 100]) expect(() => multiplicadorComplemento(m), String(m)).toThrow()
  })
})
