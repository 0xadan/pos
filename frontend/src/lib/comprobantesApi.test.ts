// T-PC3-06. RF-55, RN-13, 11.1: cliente de los comprobantes de una venta, su impresión y su entrega.
// Contrato HTTP: backend/internal/fiscal/adaptadores/http/comprobantes_test.go y
// backend/internal/pos/adaptadores/http/reimpresion_comprobante_test.go.
//
// Contrato (lib/comprobantesApi.ts):
//   export type Entrega = 'IMPRESO' | 'DIGITAL' | 'RECHAZADO'
//   export interface ComprobanteVenta {
//     id; tipoCbte; puntoVenta; numero: number | null; fechaCbte: string | null; montoCentavos;
//     estado: 'PendienteCAE' | 'FacturadaCAE' | 'RechazadaARCA' | 'ConNCParcial' | 'AnuladaConNC' | 'Descartado';
//     cae: string | null; caeVto: string | null; entrega: Entrega | null; cuit; razonSocial; urlQr: string | null
//   }
//   crearClienteComprobantes(api): {
//     listar(ventaId): Promise<ComprobanteVenta[]>                  // GET /api/fiscal/comprobantes?venta_id=N
//     imprimir(ventaId, comprobanteId): Promise<{ numeroTicket }>   // POST /api/ventas/{v}/comprobantes/{c}/imprimir
//     registrarEntrega(comprobanteId, 'DIGITAL' | 'RECHAZADO'): Promise<ComprobanteVenta>  // PUT /api/fiscal/comprobantes/{id}/entrega {entrega}
//   }
//   ids no enteros positivos: ErrorApi datos_invalidos sin llamar a la red; IMPRESO no se puede registrar a mano.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteComprobantes } from './comprobantesApi'

const FILA = {
  id: 501, tipo_cbte: 11, punto_venta: 2, numero: 123, fecha_cbte: '2026-12-05', monto_centavos: 495_000,
  estado: 'FacturadaCAE', cae: '70123456789012', cae_vto: '2026-12-15', entrega: null, cuit: '20123456786',
  razon_social: 'Pérez Juan Carlos', url_qr: 'https://www.arca.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9',
}
const PENDIENTE = { ...FILA, id: 502, numero: null, fecha_cbte: null, estado: 'PendienteCAE', cae: null, cae_vto: null, url_qr: null }

function armar(estado: number, cuerpo: unknown) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) =>
    new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } }),
  )
  const api = crearApi({ fetch: f as unknown as typeof fetch })
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { cliente: crearClienteComprobantes(api), f, llamada }
}

describe('cliente de comprobantes (RF-55)', () => {
  it('lista los comprobantes de la venta y mapea a camelCase con null donde falta', async () => {
    const { cliente, llamada } = armar(200, [FILA, PENDIENTE])
    const r = await cliente.listar(77)
    expect(llamada()).toMatchObject({ url: '/api/fiscal/comprobantes?venta_id=77', metodo: 'GET' })
    expect(r[0]).toEqual({
      id: 501, tipoCbte: 11, puntoVenta: 2, numero: 123, fechaCbte: '2026-12-05', montoCentavos: 495_000,
      estado: 'FacturadaCAE', cae: '70123456789012', caeVto: '2026-12-15', entrega: null, cuit: '20123456786',
      razonSocial: 'Pérez Juan Carlos', urlQr: 'https://www.arca.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9',
      // T-PC3-07: sin los campos nuevos en el JSON, quedan en su valor neutro.
      medio: null, pagoId: null, cbteAsociadoId: null, asociado: null, ncConCaeCentavos: 0, saldoCentavos: null,
    })
    expect(r[1]).toMatchObject({ id: 502, numero: null, fechaCbte: null, cae: null, caeVto: null, urlQr: null, estado: 'PendienteCAE' })
  })

  it('conCobro pide también la factura del cobro recibido unido a la venta (I28)', async () => {
    const { cliente, llamada } = armar(200, [{ ...FILA, del_cobro_recibido: true }])
    const r = await cliente.listar(77, { conCobro: true })
    expect(llamada().url).toBe('/api/fiscal/comprobantes?venta_id=77&con_cobro=1')
    expect(r[0].delCobroRecibido).toBe(true)
  })

  it('una venta sin comprobantes da lista vacía', async () => {
    const { cliente } = armar(200, [])
    expect(await cliente.listar(77)).toEqual([])
  })

  it('pide imprimir una factura (POST, sin cuerpo) y devuelve el número de ticket', async () => {
    const { cliente, llamada } = armar(202, { numero_ticket: 123 })
    expect(await cliente.imprimir(77, 501)).toEqual({ numeroTicket: 123 })
    expect(llamada()).toMatchObject({ url: '/api/ventas/77/comprobantes/501/imprimir', metodo: 'POST' })
  })

  it('registra la entrega DIGITAL y RECHAZADO (PUT) y devuelve el comprobante', async () => {
    for (const e of ['DIGITAL', 'RECHAZADO'] as const) {
      const { cliente, llamada } = armar(200, { ...FILA, entrega: e })
      const c = await cliente.registrarEntrega(501, e)
      expect(llamada()).toEqual({ url: '/api/fiscal/comprobantes/501/entrega', metodo: 'PUT', cuerpo: { entrega: e } })
      expect(c.entrega).toBe(e)
    }
  })

  it('IMPRESO no se registra a mano: no llama a la red', async () => {
    const { cliente, f } = armar(200, FILA)
    const e = await cliente.registrarEntrega(501, 'IMPRESO' as never).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('datos_invalidos')
    expect(f).not.toHaveBeenCalled()
  })

  it('ids inválidos no llaman a la red', async () => {
    const { cliente, f } = armar(200, [])
    for (const malo of [0, -1, 1.5, Number.NaN]) {
      expect(await cliente.listar(malo).catch((x: unknown) => (x as ErrorApi).codigo)).toBe('datos_invalidos')
      expect(await cliente.imprimir(77, malo).catch((x: unknown) => (x as ErrorApi).codigo)).toBe('datos_invalidos')
      expect(await cliente.registrarEntrega(malo, 'DIGITAL').catch((x: unknown) => (x as ErrorApi).codigo)).toBe('datos_invalidos')
    }
    expect(f).not.toHaveBeenCalled()
  })

  it('sin CAE llega el mensaje del backend', async () => {
    const { cliente } = armar(409, { error: { codigo: 'sin_cae', mensaje: 'Esa factura todavía no tiene CAE.' } })
    const e = await cliente.imprimir(77, 502).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('sin_cae')
    expect((e as ErrorApi).message).toBe('Esa factura todavía no tiene CAE.')
    expect((e as ErrorApi).estado).toBe(409)
  })

  it('no expone el documento del receptor aunque el backend lo mande por error', async () => {
    const { cliente } = armar(200, [{ ...FILA, doc_nro: '30123456' }])
    expect(JSON.stringify(await cliente.listar(77))).not.toContain('30123456')
  })
})

// RF-38 CP-11 T-PC3-07: campos nuevos de la lista (medio, pago, asociado, NC con CAE y saldo) y errores de la devolución.
describe('comprobantes con nota de crédito (RF-38, CP-11)', () => {
  const FACTURA_QR = {
    ...FILA, id: 601, numero: 124, monto_centavos: 1_000_000, estado: 'ConNCParcial', medio: 'QR', pago_id: 31,
    cbte_asociado_id: null, asociado: null, nc_con_cae_centavos: 300_000, saldo_centavos: 700_000,
  }
  const NC = {
    ...FILA, id: 602, tipo_cbte: 13, numero: 7, monto_centavos: 300_000, estado: 'FacturadaCAE', medio: null, pago_id: null,
    cbte_asociado_id: 601, asociado: { tipo_cbte: 11, punto_venta: 2, numero: 124 }, nc_con_cae_centavos: 0, saldo_centavos: null,
  }

  it('mapea medio, pago, asociado, NC con CAE y saldo de una factura y de su nota de crédito', async () => {
    const { cliente } = armar(200, [FACTURA_QR, NC])
    const [f, nc] = await cliente.listar(77)
    expect(f).toMatchObject({
      id: 601, tipoCbte: 11, medio: 'QR', pagoId: 31, cbteAsociadoId: null, asociado: null,
      montoCentavos: 1_000_000, ncConCaeCentavos: 300_000, saldoCentavos: 700_000, estado: 'ConNCParcial',
    })
    expect(nc).toMatchObject({
      id: 602, tipoCbte: 13, medio: null, pagoId: null, cbteAsociadoId: 601,
      asociado: { tipoCbte: 11, puntoVenta: 2, numero: 124 }, ncConCaeCentavos: 0, saldoCentavos: null,
    })
  })

  it('el saldo null de una NC no se confunde con cero', async () => {
    const { cliente } = armar(200, [NC, { ...FACTURA_QR, id: 603, estado: 'AnuladaConNC', nc_con_cae_centavos: 1_000_000, saldo_centavos: 0 }])
    const [nc, anulada] = await cliente.listar(77)
    expect(nc.saldoCentavos).toBeNull()
    expect(anulada.saldoCentavos).toBe(0)
  })

  it('una NC pendiente de CAE llega sin número ni CAE', async () => {
    const { cliente } = armar(200, [{ ...NC, id: 604, numero: null, fecha_cbte: null, estado: 'PendienteCAE', cae: null, cae_vto: null, url_qr: null }])
    const [nc] = await cliente.listar(77)
    expect(nc).toMatchObject({ tipoCbte: 13, estado: 'PendienteCAE', numero: null, cae: null, cbteAsociadoId: 601 })
  })

  it('imprimir una NC sin CAE muestra el mensaje del backend tal cual', async () => {
    const { cliente } = armar(409, { error: { codigo: 'comprobante_sin_cae', mensaje: 'Ese comprobante todavía no tiene CAE.' } })
    const e = await cliente.imprimir(77, 604).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('comprobante_sin_cae')
    expect((e as ErrorApi).message).toBe('Ese comprobante todavía no tiene CAE.')
  })
})
