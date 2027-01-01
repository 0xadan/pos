// T-PC5-01 tanda 1 (pantalla de Ofertas del Dueño): cliente HTTP de ofertas. HU-11 @PC-5, RF-14, RF-85,
// RN-25 (piso de margen), CP-58 (descuento máximo seguro), CP-60 (alertas), RNF-12 (enteros en centavos).
//
// Contrato que asumen estas pruebas (frontend/src/lib/ofertasApi.ts, plan «Tanda 1»):
//   export type TipoOferta = 'PRECIO' | 'CANTIDAD' | 'COMBO' | 'CRUZADA'
//   export interface EvaluacionOferta { precioNormalCentavos, precioOfertaCentavos, descuentoCentavos,
//     costoTotalCentavos, costoEstimado: boolean, margenCentavos, margenPb: number | null,
//     margenSinOfertaCentavos, margenRequeridoCentavos, cumplePiso: boolean,
//     descuentoMaximoSeguroCentavos, ventasExtraCada100: number | null, noAlcanza: boolean }
//   export interface ItemOferta { productoId, nombre, tipoProducto: 'NORMAL' | 'PESABLE', cantidadMilesimas, rol }
//   export interface Oferta { id, titulo, tipo, estado, origen, precioCentavos: number | null,
//     cantidadMinima: number | null, descuentoCentavos: number | null, descuentoPb: number | null,
//     margenMinimoPb, vigenciaDesde, vigenciaHasta, vigente: boolean, items: ItemOferta[],
//     evaluacion: EvaluacionOferta, createdAt, updatedAt }
//   export function crearClienteOfertasApi(api: Api): ClienteOfertasApi con
//     listar(estado?) / obtener(id) / crear(cuerpo) / modificar(id, cuerpo) / activar(id, forzar?: { pin }) /
//     finalizar(id) / simular(cuerpo) → EvaluacionOferta / alertas() → { ofertaId, titulo, evaluacion }[] /
//     ventasAsociadas(id) → number (GET /api/ofertas/{id}/resultado → ventas_asociadas, H2)
//   `crear`, `modificar` y `simular` reciben el cuerpo del contrato (snake_case, lo que arma cuerpoOferta).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteOfertasApi } from './ofertasApi'
import fixture from './fixtures/oferta.json'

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

function ofertasApi(f: ReturnType<typeof fetchFalso>) {
  return crearClienteOfertasApi(crearApi({ fetch: f as unknown as typeof fetch }))
}

async function capturar(p: Promise<unknown>): Promise<ErrorApi> {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(ErrorApi)
    return e as ErrorApi
  }
  throw new Error('se esperaba un ErrorApi')
}

describe('ofertasApi: mapeo de la Oferta (fixture de salida.go)', () => {
  // RF-16 (propuesta 0134): para «Acordate de sacar el cartel.» al terminarla.
  it('cartel_colgado', async () => {
    const f = fetchFalso(respuesta(200, { ...fixture.oferta, cartel_colgado: true }), respuesta(200, { ...fixture.oferta, cartel_colgado: false }))
    const c = ofertasApi(f)
    expect((await c.obtener(12)).cartelColgado).toBe(true)
    expect((await c.obtener(12)).cartelColgado).toBe(false)
  })

  // HU-11, RF-14, RN-25, CP-58: la cruzada de $420 (el máximo seguro) se mapea completa.
  it('obtener(12) mapea todas las claves a camelCase y deja margen_pb en su valor', async () => {
    const f = fetchFalso(respuesta(200, fixture.oferta))
    const o = await ofertasApi(f).obtener(12)
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/12')
    expect(o).toMatchObject({
      id: 12,
      titulo: 'Hamburguesa + pan: $420 menos',
      tipo: 'CRUZADA',
      estado: 'ACTIVA',
      origen: 'MANUAL',
      precioCentavos: null,
      cantidadMinima: null,
      descuentoCentavos: 42_000,
      descuentoPb: null,
      margenMinimoPb: 1500,
      vigenciaDesde: '2026-12-12T03:00:00.000Z',
      vigenciaHasta: '2027-01-01T02:59:59.999Z',
      vigente: true,
    })
    expect(o.items).toEqual([
      { productoId: 3, nombre: 'Hamburguesa', tipoProducto: 'NORMAL', cantidadMilesimas: 1000, rol: 'DISPARADOR' },
      { productoId: 4, nombre: 'Pan', tipoProducto: 'NORMAL', cantidadMilesimas: 1000, rol: 'COMPLEMENTO' },
    ])
    expect(o.evaluacion).toEqual({
      precioNormalCentavos: 272_000,
      precioOfertaCentavos: 230_000,
      descuentoCentavos: 42_000,
      costoTotalCentavos: 200_000,
      costoEstimado: false,
      margenCentavos: 30_000,
      margenPb: 1500,
      margenSinOfertaCentavos: 72_000,
      margenRequeridoCentavos: 30_000,
      cumplePiso: true,
      descuentoMaximoSeguroCentavos: 42_000,
      ventasExtraCada100: 140,
      noAlcanza: false,
    })
  })

  // RF-85: sin margen calculable (costo 0) el backend manda null y la pantalla muestra «—»: no se inventa 0.
  it('margen_pb null y ventas_extra_cada_100 null llegan como null', async () => {
    const sinMargen = { ...fixture.oferta, evaluacion: { ...fixture.oferta.evaluacion, margen_pb: null, ventas_extra_cada_100: null, no_alcanza: true } }
    const f = fetchFalso(respuesta(200, sinMargen))
    const o = await ofertasApi(f).obtener(12)
    expect(o.evaluacion.margenPb).toBeNull()
    expect(o.evaluacion.ventasExtraCada100).toBeNull()
    expect(o.evaluacion.noAlcanza).toBe(true)
  })

  // RNF-12: un importe que no es entero seguro no se muestra ni se redondea: error.
  it('un importe con decimales o fuera de rango se rechaza', async () => {
    const roto = { ...fixture.oferta, evaluacion: { ...fixture.oferta.evaluacion, margen_centavos: 300.5 } }
    await expect(ofertasApi(fetchFalso(respuesta(200, roto))).obtener(12)).rejects.toBeTruthy()
    const grande = { ...fixture.oferta, descuento_centavos: Number.MAX_SAFE_INTEGER + 2 }
    await expect(ofertasApi(fetchFalso(respuesta(200, grande))).obtener(12)).rejects.toBeTruthy()
  })
})

describe('ofertasApi: endpoints', () => {
  // HU-11: la lista sin filtro pide GET /api/ofertas (el filtro de chips es de la pantalla).
  it('listar() pide GET /api/ofertas sin filtro y mapea {ofertas}', async () => {
    const f = fetchFalso(respuesta(200, { ofertas: [fixture.oferta] }))
    const l = await ofertasApi(f).listar()
    expect(f.mock.calls[0][0]).toBe('/api/ofertas')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
    expect(l).toHaveLength(1)
    expect(l[0].id).toBe(12)
  })

  // CP-60, RN-25: las alertas llevan la evaluación con el costo vigente (TestCP60_CostoSubeAlertaSinDesactivar).
  it('alertas() mapea {alertas:[{oferta_id, titulo, evaluacion}]}', async () => {
    const f = fetchFalso(respuesta(200, fixture.alertas))
    const a = await ofertasApi(f).alertas()
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/alertas')
    expect(a).toHaveLength(1)
    expect(a[0]).toMatchObject({ ofertaId: 12, titulo: 'Hamburguesa + pan: $420 menos' })
    expect(a[0].evaluacion).toMatchObject({
      cumplePiso: false,
      costoTotalCentavos: 210_000,
      margenCentavos: 20_000,
      margenRequeridoCentavos: 31_500,
      descuentoMaximoSeguroCentavos: 30_500,
    })
  })

  // HU-11 @PC-5: altas y cambios mandan el cuerpo del contrato tal cual; alta 201 {oferta}.
  it('crear (POST), modificar (PUT), activar, finalizar y simular usan las rutas del contrato', async () => {
    const cuerpo = { titulo: 'x', tipo: 'CRUZADA', descuento_centavos: 42_000, items: [] }
    const f = fetchFalso(
      respuesta(201, { oferta: fixture.oferta }),
      respuesta(200, { oferta: fixture.oferta }),
      respuesta(200, { oferta: fixture.oferta }),
      respuesta(200, { oferta: fixture.oferta }),
      respuesta(200, { oferta: { ...fixture.oferta, estado: 'FINALIZADA' } }),
      respuesta(200, { evaluacion: fixture.oferta.evaluacion }),
    )
    const api = ofertasApi(f)
    expect((await api.crear(cuerpo as never, 'o-1')).id).toBe(12)
    expect(f.mock.calls[0][0]).toBe('/api/ofertas')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ ...cuerpo, clave_solicitud: 'o-1' })

    await api.modificar(12, cuerpo as never)
    expect(f.mock.calls[1][0]).toBe('/api/ofertas/12')
    expect(f.mock.calls[1][1]?.method).toBe('PUT')

    await api.activar(12)
    expect(f.mock.calls[2][0]).toBe('/api/ofertas/12/activar')
    expect(f.mock.calls[2][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[2][1]?.body ?? '{}'))).toEqual({})

    await api.activar(12, { pin: '123456' })
    expect(JSON.parse(String(f.mock.calls[3][1]?.body))).toEqual({ forzar_bajo_piso: true, pin: '123456' })

    expect((await api.finalizar(12)).estado).toBe('FINALIZADA')
    expect(f.mock.calls[4][0]).toBe('/api/ofertas/12/finalizar')

    const ev = await api.simular(cuerpo as never)
    expect(f.mock.calls[5][0]).toBe('/api/ofertas/simular')
    expect(ev.descuentoMaximoSeguroCentavos).toBe(42_000)
  })

  // H2 (plan): la ficha de una ACTIVA pide el resultado para saber si ya tuvo ventas (AD-5, RN-18).
  it('ventasAsociadas(12) lee ventas_asociadas de GET /api/ofertas/12/resultado', async () => {
    const f = fetchFalso(respuesta(200, { ventas_asociadas: 3 }))
    expect(await ofertasApi(f).ventasAsociadas(12)).toBe(3)
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/12/resultado')
  })
})

describe('ofertasApi: errores con el mensaje del backend', () => {
  // CP-58, RN-25 @PC-5 HU-11 «No se guarda una oferta por debajo del piso»: el mensaje va tal cual (TestEscenarioNoSeGuardaBajoPiso).
  it('409 bajo_piso llega como ErrorApi con el mensaje exacto', async () => {
    const msg = 'La oferta queda por debajo del margen mínimo (15 %). El descuento máximo seguro es $420.'
    const f = fetchFalso(respuesta(409, { error: { codigo: 'bajo_piso', mensaje: msg } }))
    const e = await capturar(ofertasApi(f).crear({ titulo: 'x' } as never, 'o-1'))
    expect(e.codigo).toBe('bajo_piso')
    expect(e.message).toBe(msg)
  })

  // AD-4 / AD-5, RN-25: pin_requerido y oferta_solapada y oferta_con_ventas se distinguen por código y conservan el texto.
  it.each([
    ['pin_requerido', 409, 'Ingresá el PIN del Dueño para guardar la oferta bajo el margen mínimo.'],
    ['oferta_solapada', 409, 'Yogur ya está en la oferta "2 Yogures" en esas fechas. Terminala o cambiá las fechas.'],
    ['oferta_con_ventas', 409, 'Esa oferta ya tuvo ventas: solo se puede cambiar el título y el fin.'],
    ['oferta_finalizada', 409, 'Esa oferta ya terminó: no se puede editar.'],
  ])('%s conserva código y mensaje', async (codigo, estado, mensaje) => {
    const f = fetchFalso(respuesta(estado, { error: { codigo, mensaje } }))
    const e = await capturar(ofertasApi(f).modificar(12, {} as never))
    expect(e.codigo).toBe(codigo)
    expect(e.message).toBe(mensaje)
  })
})

// RF-83 (T-PC6-09): la oferta que armó el asistente trae su paso.
describe('origen de la oferta (RF-83)', () => {
  it('asistente_paso_id se mapea; sin el campo, null', async () => {
    const a = await ofertasApi(fetchFalso(respuesta(200, { ...fixture.oferta, origen: 'ASISTENTE', asistente_paso_id: 24 }))).obtener(12)
    expect(a).toMatchObject({ origen: 'ASISTENTE', asistentePasoId: 24 })
    const b = await ofertasApi(fetchFalso(respuesta(200, fixture.oferta))).obtener(12)
    expect(b.asistentePasoId).toBeNull()
  })
})
