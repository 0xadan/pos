// T-PC3-09 tanda 3. RF-11, RF-70, RN-21: cliente de /api/fiscal/tope y /api/fiscal/topes.
// Contrato HTTP: docs/tareas/T-PC3-09/02-plan.md «Diseño → API».
//
// Exports esperados de lib/topeApi.ts:
//   crearClienteTope(api): {
//     resumen(): Promise<ResumenTope>                                   // GET /api/fiscal/tope
//     listarTopes(): Promise<TopeCategoria[]>                           // GET /api/fiscal/topes
//     crearTope(d: DatosTope, pin: string): Promise<void>               // POST /api/fiscal/topes
//     editarTope(id: number, d: {topeAnualCentavos, vigenciaDesde}, pin: string): Promise<void>  // PUT /api/fiscal/topes/{id}
//   }
//   DatosTope { categoria: string; topeAnualCentavos: number; vigenciaDesde: string }
//   TopeCategoria { id; categoria; topeAnualCentavos; vigenciaDesde }
//   ResumenTope { aclaracion; ventana:{desde,hasta}; cuits: CuitTope[]; cuitSugerido: string|null; recordatorio: {vence: string}|null }
//   CuitTope { cuit; razonSocial; categoria; topeAnualCentavos: number|null; facturadoCentavos; enTramiteCentavos;
//              categoriaInvalida: boolean; porcentajePB: number|null; nivel: NivelTope; margenCentavos: number|null;
//              proyeccion: ProyeccionTope }
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteTope } from './topeApi'

const PIN = '7391'

function armar(estado: number, cuerpo: unknown) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) =>
    new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } }),
  )
  const api = crearApi({ fetch: f as unknown as typeof fetch })
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { tope: crearClienteTope(api), llamada }
}

const RESUMEN_JSON = {
  aclaracion: 'Mide lo facturado desde el POS, no los ingresos brutos que usa ARCA.',
  ventana: { desde: '2026-07-01', hasta: '2027-07-01' },
  cuits: [
    {
      cuit: '20300000011', razon_social: 'Almacén', categoria: 'C', tope_anual_centavos: 1_000_000_000,
      facturado_centavos: 600_000_000, en_tramite_centavos: 5_000_000, categoria_invalida: false,
      porcentaje_pb: 6000, nivel: 'normal', margen_centavos: 395_000_000, proyeccion: { tipo: 'meses', meses: 5 },
    },
    {
      cuit: '27300000024', razon_social: 'Sin tope', categoria: 'Z', tope_anual_centavos: null,
      facturado_centavos: 0, en_tramite_centavos: 0, categoria_invalida: true,
      porcentaje_pb: null, nivel: 'sin_tope', margen_centavos: null, proyeccion: { tipo: 'sin_tope' },
    },
  ],
  cuit_sugerido: '20300000011',
  recordatorio: { vence: '2027-08-05' },
}

describe('cliente de tope anual (RF-11, RF-70)', () => {
  it('resumen: GET, importes en centavos y campos en camelCase', async () => {
    const { tope, llamada } = armar(200, RESUMEN_JSON)
    const r = await tope.resumen()
    expect(llamada()).toMatchObject({ url: '/api/fiscal/tope', metodo: 'GET' })
    expect(r.aclaracion).toContain('ARCA')
    expect(r.ventana).toEqual({ desde: '2026-07-01', hasta: '2027-07-01' })
    expect(r.cuitSugerido).toBe('20300000011')
    expect(r.recordatorio).toEqual({ vence: '2027-08-05' })
    expect(r.cuits[0]).toEqual({
      cuit: '20300000011', razonSocial: 'Almacén', categoria: 'C', topeAnualCentavos: 1_000_000_000,
      facturadoCentavos: 600_000_000, facturadoSistemaCentavos: 600_000_000, facturadoAfueraCentavos: 0, enTramiteCentavos: 5_000_000, categoriaInvalida: false,
      porcentajePB: 6000, nivel: 'normal', margenCentavos: 395_000_000, proyeccion: { tipo: 'meses', meses: 5 },
    })
  })

  it('CUIT sin tope: nulls, categoría inválida y proyección sin_tope', async () => {
    const { tope } = armar(200, RESUMEN_JSON)
    const c = (await tope.resumen()).cuits[1]
    expect(c.topeAnualCentavos).toBeNull()
    expect(c.porcentajePB).toBeNull()
    expect(c.margenCentavos).toBeNull()
    expect(c.categoriaInvalida).toBe(true)
    expect(c.nivel).toBe('sin_tope')
    expect(c.proyeccion).toEqual({ tipo: 'sin_tope' })
  })

  it('sin sugerido ni recordatorio llegan null', async () => {
    const { tope } = armar(200, { ...RESUMEN_JSON, cuits: [], cuit_sugerido: null, recordatorio: null })
    const r = await tope.resumen()
    expect(r.cuits).toEqual([])
    expect(r.cuitSugerido).toBeNull()
    expect(r.recordatorio).toBeNull()
  })

  it('listarTopes: GET y camelCase', async () => {
    const { tope, llamada } = armar(200, [{ id: 3, categoria: 'C', tope_anual_centavos: 1_000_000_000, vigencia_desde: '2026-08-01' }])
    expect(await tope.listarTopes()).toEqual([{ id: 3, categoria: 'C', topeAnualCentavos: 1_000_000_000, vigenciaDesde: '2026-08-01' }])
    expect(llamada()).toMatchObject({ url: '/api/fiscal/topes', metodo: 'GET' })
  })

  it('crearTope: POST con PIN y cuerpo en snake_case (RN-21)', async () => {
    const { tope, llamada } = armar(201, { id: 4 })
    await tope.crearTope({ categoria: 'C', topeAnualCentavos: 1_000_000_000, vigenciaDesde: '2026-08-01' }, PIN)
    expect(llamada()).toEqual({
      url: '/api/fiscal/topes', metodo: 'POST',
      cuerpo: { categoria: 'C', tope_anual_centavos: 1_000_000_000, vigencia_desde: '2026-08-01', pin: PIN },
    })
  })

  it('editarTope: PUT por id, sin categoría', async () => {
    const { tope, llamada } = armar(200, { id: 4 })
    await tope.editarTope(4, { topeAnualCentavos: 1_100_000_000, vigenciaDesde: '2027-02-01' }, PIN)
    expect(llamada()).toEqual({
      url: '/api/fiscal/topes/4', metodo: 'PUT',
      cuerpo: { tope_anual_centavos: 1_100_000_000, vigencia_desde: '2027-02-01', pin: PIN },
    })
  })

  it('409 tope_duplicado y 403 de PIN llegan como ErrorApi sin el PIN', async () => {
    const dup = armar(409, { error: { codigo: 'tope_duplicado', mensaje: 'Ya hay un tope para esa categoría y fecha.' } })
    const e = await dup.tope.crearTope({ categoria: 'C', topeAnualCentavos: 1, vigenciaDesde: '2026-08-01' }, PIN).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('tope_duplicado')
    expect((e as ErrorApi).estado).toBe(409)
    expect(JSON.stringify(e)).not.toContain(PIN)
    const malo = armar(403, { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } })
    const e2 = await malo.tope.editarTope(4, { topeAnualCentavos: 1, vigenciaDesde: '2026-08-01' }, '0000').catch((x: unknown) => x)
    expect((e2 as ErrorApi).estado).toBe(403)
  })
})
