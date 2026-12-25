// RF-19, RN-05 (T-PC6-04): cliente estricto de POST /api/productos/{id}/stock/ajuste y errores por código.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION, crearApi } from './api'
import { crearClienteStock, errorAjuste, nuevaClaveSolicitud, type PedidoAjusteStock } from './stockApi'

const CLAVE = '3f2b8c1e-6a4d-4e0b-9f57-0c1d2e3a4b5c'
const PEDIDO: PedidoAjusteStock = { claveSolicitud: CLAVE, stockAnteriorMilesimas: 3_000, stockNuevoMilesimas: 12_000, motivo: 'Conteo de góndola' }
const OK = {
  movimiento_id: 9, producto_id: 5, stock_anterior_milesimas: 3_000, stock_nuevo_milesimas: 12_000, delta_milesimas: 9_000,
  motivo: 'Conteo de góndola', created_at: '2026-12-18T12:00:00Z',
}

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}
function fetchFalso(...rs: Array<Response | Error>) {
  return vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = rs.shift()
    if (r === undefined) throw new Error('sin respuestas')
    if (r instanceof Error) throw r
    return r
  })
}
const cliente = (f: ReturnType<typeof fetchFalso>) => crearClienteStock(crearApi({ fetch: f as unknown as typeof fetch }))
const error = (codigo: string, mensaje: string, estado: number) => respuesta(estado, { error: { codigo, mensaje } })

describe('stockApi.ajustar (RF-19)', () => {
  it('POST con el cuerpo exacto; 201 = nuevo', async () => {
    const f = fetchFalso(respuesta(201, OK))
    const r = await cliente(f).ajustar(5, { ...PEDIDO, motivo: '  Conteo de góndola ' })
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toBe('/api/productos/5/stock/ajuste')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({
      clave_solicitud: CLAVE, stock_anterior_milesimas: 3_000, stock_nuevo_milesimas: 12_000, motivo: 'Conteo de góndola',
    })
    expect(r).toEqual({
      movimientoId: 9, productoId: 5, stockAnteriorMilesimas: 3_000, stockNuevoMilesimas: 12_000, deltaMilesimas: 9_000,
      motivo: 'Conteo de góndola', createdAt: '2026-12-18T12:00:00Z', repetido: false,
    })
  })

  it('200 = clave repetida con el mismo cuerpo', async () => {
    expect((await cliente(fetchFalso(respuesta(200, OK))).ajustar(5, PEDIDO)).repetido).toBe(true)
  })

  it('no manda nada si el pedido no sirve (sin red)', async () => {
    const f = fetchFalso()
    const c = cliente(f)
    const malos: Array<[number, Partial<PedidoAjusteStock>]> = [
      [0, {}], [-1, {}], [1.5, {}],
      [5, { claveSolicitud: 'no-es-uuid' }], [5, { claveSolicitud: '' }],
      [5, { stockNuevoMilesimas: -1 }], [5, { stockNuevoMilesimas: 1.5 }], [5, { stockNuevoMilesimas: 1_000_000_001 }],
      [5, { stockAnteriorMilesimas: 0.5 }], [5, { stockNuevoMilesimas: 3_000 }],
      [5, { motivo: '  ' }], [5, { motivo: 'x'.repeat(201) }],
    ]
    for (const [id, p] of malos) await expect(c.ajustar(id, { ...PEDIDO, ...p })).rejects.toBeInstanceOf(ErrorApi)
    expect(f).not.toHaveBeenCalled()
  })

  it('el stock anterior puede ser negativo', async () => {
    const f = fetchFalso(respuesta(201, { ...OK, stock_anterior_milesimas: -2_000, delta_milesimas: 14_000 }))
    expect((await cliente(f).ajustar(5, { ...PEDIDO, stockAnteriorMilesimas: -2_000 })).deltaMilesimas).toBe(14_000)
  })

  it('dato hostil: tipos o delta inconsistente → ErrorApi', async () => {
    const malas = [
      { ...OK, movimiento_id: '9' }, { ...OK, producto_id: 5.5 }, { ...OK, stock_nuevo_milesimas: null }, { ...OK, delta_milesimas: 1 },
      { ...OK, motivo: 7 }, { ...OK, created_at: undefined }, [], null, 'x',
    ]
    for (const m of malas) await expect(cliente(fetchFalso(respuesta(201, m))).ajustar(5, PEDIDO)).rejects.toBeInstanceOf(ErrorApi)
  })

  it('nunca reintenta: un 409 pasa tal cual y hace una sola llamada', async () => {
    const f = fetchFalso(error('stock_cambio', 'x', 409), respuesta(201, OK))
    await expect(cliente(f).ajustar(5, PEDIDO)).rejects.toMatchObject({ codigo: 'stock_cambio', estado: 409 })
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('claves nuevas distintas y con forma de UUID', () => {
    const a = nuevaClaveSolicitud()
    expect(a).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/)
    expect(nuevaClaveSolicitud()).not.toBe(a)
  })
})

describe('errorAjuste: un caso por código (contrato de T-PC6-04)', () => {
  const e = (codigo: string, mensaje = 'x', estado = 409) => new ErrorApi(codigo, mensaje, estado)

  it('datos_invalidos: stock y motivo van bajo su campo', () => {
    expect(errorAjuste(e('datos_invalidos', 'Ese stock no es válido.', 400))).toEqual({ donde: 'stock', texto: 'Ese stock no es válido.', releer: false })
    expect(errorAjuste(e('datos_invalidos', 'El stock nuevo es igual al actual.', 400))).toMatchObject({ donde: 'stock' })
    expect(errorAjuste(e('datos_invalidos', 'Escribí el motivo del ajuste.', 400))).toMatchObject({ donde: 'motivo' })
    expect(errorAjuste(e('datos_invalidos', 'El motivo puede tener hasta 200 letras.', 400))).toMatchObject({ donde: 'motivo' })
    expect(errorAjuste(e('datos_invalidos', 'Falta la clave de la solicitud.', 400))).toMatchObject({ donde: 'aviso', texto: 'Falta la clave de la solicitud.' })
    expect(errorAjuste(e('datos_invalidos', 'texto raro del servidor', 400))).toMatchObject({ donde: 'aviso', texto: 'Los datos enviados no son válidos.' })
  })

  it.each([
    ['sin_permiso', 'Esto lo puede hacer solo el Dueño.'],
    ['dueno_sin_verificar', 'Entrá como Dueño con tu PIN para ajustar el stock.'],
    ['no_existe', 'Eso no existe.'],
    ['padre_inactivo', 'El producto está dado de baja.'],
    ['stock_no_controlado', 'Este producto no controla stock. Activá el control primero.'],
    ['solicitud_repetida', 'Esa carga ya se hizo con otros datos. Actualizá la pantalla.'],
  ])('%s → aviso con el texto del contrato, sin releer', (codigo, texto) => {
    expect(errorAjuste(e(codigo, 'otro texto'))).toEqual({ donde: 'aviso', texto, releer: false })
  })

  it('stock_cambio → aviso y hay que releer (clave nueva al reintentar)', () => {
    expect(errorAjuste(e('stock_cambio'))).toEqual({
      donde: 'aviso', texto: 'El stock cambió mientras lo editabas. Revisalo y probá de nuevo.', releer: true,
    })
  })

  it('sin conexión, código desconocido y errores que no son de la API: textos genéricos', () => {
    expect(errorAjuste(e('sin_conexion', 'x', 0))).toEqual({ donde: 'aviso', texto: MENSAJE_SIN_CONEXION, releer: false })
    expect(errorAjuste(e('algo_raro', 'x', 500))).toEqual({ donde: 'aviso', texto: MENSAJE_GENERICO, releer: false })
    expect(errorAjuste(e('constructor', 'x', 500))).toMatchObject({ texto: MENSAJE_GENERICO })
    expect(errorAjuste(new Error('boom'))).toEqual({ donde: 'aviso', texto: MENSAJE_GENERICO, releer: false })
    expect(errorAjuste(null)).toMatchObject({ texto: MENSAJE_GENERICO })
  })
})

// RF-19 (T-NUE-137): GET /api/productos/{id}/stock/movimientos.
describe('stockApi.movimientos', () => {
  const M = {
    id: 40, fecha_hora: '2026-12-24T23:15:00Z', tipo: 'VENTA', delta_milesimas: -2_000, stock_anterior_milesimas: 30_000, stock_nuevo_milesimas: 28_000,
    usuario: 'Marta', venta_id: 3, numero_ticket: 1532, compra_id: null, compra_numero: null, proveedor: null, merma_id: null, motivo: null,
  }
  const P = { producto_id: 5, nombre: 'Yerba 1kg', tipo: 'NORMAL', stock_milesimas: 28_000, movimientos: [M], siguiente_antes_de_id: 40 }

  it('pide todo, o sin las ventas y desde un id, y mapea la página', async () => {
    const f = fetchFalso(respuesta(200, P), respuesta(200, { ...P, tipo: 'PESABLE', stock_milesimas: null, movimientos: [], siguiente_antes_de_id: null }))
    const c = cliente(f)
    expect(await c.movimientos(5, { sinVentas: false })).toEqual({
      nombre: 'Yerba 1kg', pesable: false, stockMilesimas: 28_000, siguienteAntesDeId: 40,
      movimientos: [{
        id: 40, fechaHora: '2026-12-24T23:15:00Z', tipo: 'VENTA', deltaMilesimas: -2_000, stockNuevoMilesimas: 28_000,
        usuario: 'Marta', numeroTicket: 1532, compraNumero: null, proveedor: null, motivo: null,
      }],
    })
    expect(await c.movimientos(5, { sinVentas: true, antesDeId: 40 })).toMatchObject({ pesable: true, stockMilesimas: null, movimientos: [], siguienteAntesDeId: null })
    expect(f.mock.calls.map(([u]) => String(u))).toEqual(['/api/productos/5/stock/movimientos', '/api/productos/5/stock/movimientos?sin_ventas=true&antes_de_id=40'])
  })

  it('una respuesta con números que no cierran es un error', async () => {
    for (const malo of [{ ...P, movimientos: null }, { ...P, movimientos: [{ ...M, delta_milesimas: 1.5 }] }, { ...P, movimientos: [{ ...M, stock_nuevo_milesimas: 27_000 }] }])
      await expect(cliente(fetchFalso(respuesta(200, malo))).movimientos(5, { sinVentas: false })).rejects.toMatchObject({ message: MENSAJE_GENERICO })
  })
})
