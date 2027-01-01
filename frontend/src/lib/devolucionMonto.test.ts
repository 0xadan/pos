// T-NUE-160, tanda 3b: la devolución de una venta con descuento por monto. RF-38, RN-18, CP-144, CP-145.
// Láminas C-Devolucion-descuento-perdido, -monto-sin-plata y -monto-error.
//
// Contrato que asumen estas pruebas:
//   devolucionesApi: previaDevolucion(ventaId, {total, items:[{itemId,cantidadMilesimas}]}):
//     {montoCentavos,pagadoCentavos,descuentoPerdidoCentavos,medios:[{medio,montoCentavos}],notaCredito}
//   devolucionMonto (nuevo): usaPreviaDevolucion(items): boolean;
//     vistaDevolucionMonto(estado, montoMinimoCentavos): {seDevuelve, renglones:{rotulo,valor,nota?}[], aviso|null,
//       reintentar, boton, habilitado}; estado = {fase:'calculando'} | {fase:'lista', previa} | {fase:'error', error}
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { usaPreviaDevolucion, vistaDevolucionMonto } from './devolucionMonto'
import { crearClienteDevoluciones } from './devolucionesApi'
import { ITEMS_LAMINA, ventaMontoWire } from './fixtures/ofertaMonto'
import { mapearVenta } from './ticket'

const json = (cuerpo: unknown, status = 200): Response => new Response(JSON.stringify(cuerpo), { status, headers: { 'Content-Type': 'application/json' } })

const WIRE = {
  monto_centavos: 1_125_000,
  pagado_centavos: 1_200_000,
  descuento_perdido_centavos: 75_000,
  medios: [{ medio: 'EFECTIVO', monto_centavos: 1_125_000 }],
  nota_credito: false,
}
const PREVIA = {
  montoCentavos: 1_125_000,
  pagadoCentavos: 1_200_000,
  descuentoPerdidoCentavos: 75_000,
  medios: [{ medio: 'EFECTIVO', montoCentavos: 1_125_000 }],
  notaCredito: false,
}

describe('la ruta de la previa', () => {
  it('manda lo elegido y trae importe, reparto por medio y si sale nota de crédito', async () => {
    const f = vi.fn<typeof fetch>(async () => json(WIRE))
    const r = await crearClienteDevoluciones(crearApi({ fetch: f })).previaDevolucion(500, { total: false, items: [{ itemId: 3, cantidadMilesimas: 3000 }] })
    expect(String(f.mock.calls[0][0])).toBe('/api/ventas/500/devoluciones/previa')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ total: false, items: [{ item_id: 3, cantidad_milesimas: 3000 }] })
    expect(r).toEqual(PREVIA)
  })

  it('un importe con decimales se rechaza (RNF-12)', async () => {
    const f = vi.fn<typeof fetch>(async () => json({ ...WIRE, monto_centavos: 1.5 }))
    await expect(crearClienteDevoluciones(crearApi({ fetch: f })).previaDevolucion(500, { total: true, items: [] })).rejects.toThrow()
  })
})

describe('cuándo se pide la previa', () => {
  it('solo si la venta tuvo descuento por monto', () => {
    expect(usaPreviaDevolucion(mapearVenta(ventaMontoWire()).items)).toBe(true)
    const sin = ITEMS_LAMINA.filter((i) => (i as unknown as { tipo: string }).tipo !== 'AJUSTE')
    expect(usaPreviaDevolucion(mapearVenta(ventaMontoWire({ items: sin, descuento_monto: null })).items)).toBe(false)
  })
})

describe('CP-144: «Se devuelve»', () => {
  it('«Pagó por lo que devuelve», menos el descuento perdido, y «Devolver $11.250»', () => {
    const v = vistaDevolucionMonto({ fase: 'lista', previa: PREVIA }, 3_000_000)
    expect(v).toMatchObject({ seDevuelve: '$11.250', boton: 'Devolver $11.250', habilitado: true, aviso: null, reintentar: false })
    expect(v.renglones).toHaveLength(2)
    expect(v.renglones[0]).toMatchObject({ rotulo: 'Pagó por lo que devuelve', valor: '$12.000' })
    expect(v.renglones[1].rotulo).toBe('Menos el descuento que ya no corresponde')
    expect(v.renglones[1].valor).toMatch(/^[−-]\$750$/)
    expect(v.renglones[1].nota).toBe('Con lo que se queda ya no llega a $30.000.')
  })

  it('si lo que se queda todavía llega (o CP-145), los dos renglones no salen', () => {
    const v = vistaDevolucionMonto({ fase: 'lista', previa: { ...PREVIA, montoCentavos: 2_000_000, pagadoCentavos: 2_000_000, descuentoPerdidoCentavos: 0 } }, 3_000_000)
    expect(v).toMatchObject({ seDevuelve: '$20.000', boton: 'Devolver $20.000', habilitado: true, renglones: [] })
  })

  it('calculando: «Calculando…» y el botón apagado', () => {
    expect(vistaDevolucionMonto({ fase: 'calculando' }, 3_000_000)).toMatchObject({ seDevuelve: 'Calculando…', habilitado: false, renglones: [], aviso: null })
  })

  it('sin plata para devolver', () => {
    const error = new ErrorApi('sin_plata_para_devolver', 'x', 409)
    expect(vistaDevolucionMonto({ fase: 'error', error }, 3_000_000)).toEqual({
      seDevuelve: '—',
      renglones: [],
      aviso: 'Con esto no queda plata para devolver: devolvé más o hacé la devolución total.',
      reintentar: false,
      boton: 'Devolver',
      habilitado: false,
    })
  })

  it.each([new ErrorApi('sin_conexion', 'x', 0), new Error('sin red')])('si no hay respuesta, «Probar de nuevo»', (error) => {
    expect(vistaDevolucionMonto({ fase: 'error', error }, 3_000_000)).toMatchObject({
      seDevuelve: '—',
      aviso: 'No se pudo calcular cuánto devolver.',
      reintentar: true,
      boton: 'Devolver',
      habilitado: false,
    })
  })
})
