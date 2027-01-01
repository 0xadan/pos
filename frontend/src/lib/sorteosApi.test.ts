// T-NUE-161, tanda 3: el contrato del sorteo con cupones en la pantalla. RF-100, RN-32, RN-21, CP-141.
//
// Módulo que asumen estas pruebas, `lib/sorteosApi.ts` (como ofertasApi):
//   crearClienteSorteosApi(api: Api): ClienteSorteosApi
//     listar(): Promise<FilaSorteo[]>
//     enMarcha(): Promise<EnMarcha>                      // {sorteo: SorteoEnMarcha|null, gratisHoy, gratisTope}
//     obtener(id): Promise<FichaSorteo>
//     cupones(id, antesDe?): Promise<PaginaCupones>      // {cupones: Cupon[], total: number|null}
//     simular(cuerpo): Promise<CostoSorteo>              // {costoCentavos, margenPb|null, ventasDeMasCentavos|null, ejemplos:[{compraCentavos,numeros}]}
//     crear(cuerpo) / modificar(id, cuerpo): Promise<FichaSorteo>
//     suspender(id, {motivo, pin}) / reanudar(id, {pin}): Promise<FichaSorteo>
//     cuponGratis(id, {claveSolicitud, pin?}): Promise<{cupon: Cupon, gratisHoy: number}>
//     reimprimir(cuponId, {claveSolicitud, pin?}): Promise<Cupon>
//     elegirGanador(id, {claveSolicitud, pin, reemplazaA?}): Promise<void>   // reemplazaA = id del resultado vigente
//     retirar(id, {claveSolicitud, resultadoId}): Promise<void>
//   mapearFicha(v), mapearFilas(v), mapearEnMarcha(v), mapearCupones(v)
import { describe, expect, it } from 'vitest'
import type { Api } from './api'
import { CUPONES_WIRE, EN_MARCHA_WIRE, FICHA_WIRE, LISTA_WIRE, SORTEADO_WIRE } from './fixtures/sorteo'
import { crearClienteSorteosApi, mapearCupones, mapearEnMarcha, mapearFicha, mapearFilas } from './sorteosApi'

interface Pedido {
  metodo: string
  ruta: string
  cuerpo: unknown
}
function apiFalsa(respuesta: unknown): { api: Api; pedidos: Pedido[] } {
  const pedidos: Pedido[] = []
  const api = {
    pedir: async (metodo: string, ruta: string, cuerpo?: unknown) => {
      pedidos.push({ metodo, ruta, cuerpo })
      return respuesta
    },
  } as unknown as Api
  return { api, pedidos }
}

describe('RF-100: lo que llega de la API', () => {
  it('la lista trae la situación, las fechas, los números, el costo del premio y el ganador', () => {
    const filas = mapearFilas(LISTA_WIRE)
    expect(filas).toHaveLength(4)
    expect(filas[0]).toMatchObject({ id: 7, situacion: 'EN_MARCHA', fechaSorteo: '2027-01-06', enJuego: 211, premioCentavos: 2_250_160, ganador: null })
    expect(filas[3]).toMatchObject({ situacion: 'BORRADOR', desde: null, hasta: null, fechaSorteo: null })
    expect(filas[1].ganador).toBe(93)
  })

  it('la ficha trae premio, costo, conteos, resultado y desde cuándo se elige otro', () => {
    const f = mapearFicha(SORTEADO_WIRE)
    expect(f).toMatchObject({
      montoPorNumeroCentavos: 1_000_000,
      tope: 5,
      plazoDias: 7,
      costoCentavos: 2_250_160,
      margenPb: 2100,
      ventasDeMasCentavos: 10_715_100,
      enJuego: 211,
      anulados: 3,
      otroDesde: '2027-01-14',
    })
    expect(f.premio[1]).toEqual({ productoId: 12, nombre: 'Coca-Cola 2,25 L', cantidadMilesimas: 2000, costoCentavos: 300_080 })
    expect(f.resultado).toMatchObject({ id: 31, numero: 147, numeroTicket: 4655, ventaTotalCentavos: 4_230_000, retiraHasta: '2027-01-13', anuladoEn: null })
  })

  it('un importe con decimales se rechaza, no se redondea (RNF-12)', () => {
    expect(() => mapearFicha({ ...FICHA_WIRE, costo_centavos: 1.5 })).toThrow()
    expect(() => mapearFicha({ ...FICHA_WIRE, monto_por_numero_centavos: 10.5 })).toThrow()
  })

  it('en marcha: sin sorteo llega null; con sorteo, premio sin costo', () => {
    expect(mapearEnMarcha({ sorteo: null, gratis_hoy: 0, gratis_tope: 10 }).sorteo).toBeNull()
    const m = mapearEnMarcha(EN_MARCHA_WIRE)
    expect(m).toMatchObject({ gratisHoy: 2, gratisTope: 10 })
    expect(m.sorteo!.premio[1]).toMatchObject({ nombre: 'Coca-Cola 2,25 L', cantidadMilesimas: 2000 })
  })

  it('los cupones del Dueño traen el total de la lista; los del Cajero no traen total ni plata', () => {
    const dueno = mapearCupones({ cupones: CUPONES_WIRE, total: 94 })
    expect(dueno.total).toBe(94)
    expect(dueno.cupones[3]).toMatchObject({ numeroTicket: 4861, sinImprimir: true })
    const soloCajero = { id: 1, cuando: '2027-01-02T15:14:00Z', numero_ticket: 4871, gratis: false, numeros: [{ numero: 212, anulado: false }], tope_aplicado: false, sin_imprimir: false, venta_anulada: false }
    const cajero = mapearCupones({ cupones: [soloCajero] })
    expect(cajero.total).toBeNull()
    expect(cajero.cupones[0].totalCentavos ?? null).toBeNull()
  })
})

describe('RN-32 RN-21: lo que se manda', () => {
  it('las lecturas van a sus rutas, y los cupones paginan con antes_de', async () => {
    const lista = apiFalsa(LISTA_WIRE)
    await crearClienteSorteosApi(lista.api).listar()
    const marcha = apiFalsa(EN_MARCHA_WIRE)
    await crearClienteSorteosApi(marcha.api).enMarcha()
    const cup = apiFalsa({ cupones: [], total: 0 })
    await crearClienteSorteosApi(cup.api).cupones(7)
    await crearClienteSorteosApi(cup.api).cupones(7, 103)
    expect(lista.pedidos[0]).toMatchObject({ metodo: 'GET', ruta: '/api/sorteos' })
    expect(marcha.pedidos[0]).toMatchObject({ metodo: 'GET', ruta: '/api/sorteos/en-marcha' })
    expect(cup.pedidos.map((p) => p.ruta)).toEqual(['/api/sorteos/7/cupones', '/api/sorteos/7/cupones?antes_de=103'])
  })

  it('CP-141: elegir manda la clave y el PIN; elegir otro suma a quién reemplaza', async () => {
    const { api, pedidos } = apiFalsa({ resultado: {} })
    const c = crearClienteSorteosApi(api)
    await c.elegirGanador(7, { claveSolicitud: 'k1', pin: '1234' })
    await c.elegirGanador(7, { claveSolicitud: 'k2', pin: '1234', reemplazaA: 31 })
    expect(pedidos[0]).toMatchObject({ metodo: 'POST', ruta: '/api/sorteos/7/ganador', cuerpo: { clave_solicitud: 'k1', pin: '1234' } })
    expect(pedidos[0].cuerpo).not.toHaveProperty('reemplaza_a')
    expect(pedidos[1].cuerpo).toMatchObject({ clave_solicitud: 'k2', reemplaza_a: 31 })
  })

  it('el retiro manda la clave y el resultado, sin PIN', async () => {
    const { api, pedidos } = apiFalsa({ retiro: {} })
    await crearClienteSorteosApi(api).retirar(7, { claveSolicitud: 'k3', resultadoId: 31 })
    expect(pedidos[0]).toEqual({ metodo: 'POST', ruta: '/api/sorteos/7/retiro', cuerpo: { clave_solicitud: 'k3', resultado_id: 31 } })
  })

  it('suspender, reanudar, cupón gratis y reimprimir', async () => {
    const ficha = apiFalsa({ sorteo: FICHA_WIRE })
    const c = crearClienteSorteosApi(ficha.api)
    await c.suspender(7, { motivo: 'Se rompió la heladera', pin: '1234' })
    await c.reanudar(7, { pin: '' })
    expect(ficha.pedidos[0]).toMatchObject({ metodo: 'POST', ruta: '/api/sorteos/7/suspender', cuerpo: { motivo: 'Se rompió la heladera', pin: '1234' } })
    expect(ficha.pedidos[1]).toMatchObject({ ruta: '/api/sorteos/7/reanudar', cuerpo: { pin: '' } })

    const cup = apiFalsa({ cupon: CUPONES_WIRE[1], gratis_hoy: 3 })
    const d = crearClienteSorteosApi(cup.api)
    const r = await d.cuponGratis(7, { claveSolicitud: 'g1' })
    await d.reimprimir(107, { claveSolicitud: 'r1', pin: '1234' })
    expect(r.gratisHoy).toBe(3)
    expect(cup.pedidos[0]).toMatchObject({ metodo: 'POST', ruta: '/api/sorteos/7/cupones-gratis', cuerpo: { clave_solicitud: 'g1' } })
    expect(cup.pedidos[1]).toMatchObject({ ruta: '/api/sorteos/cupones/107/reimprimir', cuerpo: { clave_solicitud: 'r1', pin: '1234' } })
  })

  it('crear y modificar devuelven la ficha que viene en `sorteo`', async () => {
    const { api, pedidos } = apiFalsa({ sorteo: FICHA_WIRE })
    const c = crearClienteSorteosApi(api)
    expect((await c.crear({ nombre: 'x' })).id).toBe(7)
    await c.modificar(7, { nombre: 'y' })
    expect(pedidos.map((p) => [p.metodo, p.ruta])).toEqual([
      ['POST', '/api/sorteos'],
      ['PUT', '/api/sorteos/7'],
    ])
  })
})
