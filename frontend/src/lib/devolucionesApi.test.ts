// RF-38 CP-11 T-PC3-07: POST /api/ventas/{id}/devoluciones con comprobante_id / sin_nota_credito en los tramos y
// notas_credito / aviso en la respuesta. Contrato (lib/devolucionesApi.ts):
//   PedidoDevolucionVenta.tramos[]: { medio; montoCentavos; comprobanteId?: number; sinNotaCredito?: boolean }
//     -> cuerpo { medio, monto_centavos, comprobante_id?, sin_nota_credito? } (las claves opcionales solo si vienen)
//     -> los dos juntos: ErrorApi datos_invalidos sin llamar a la red; comprobanteId entero > 0.
//   ResultadoDevolucion suma: notasCredito: Array<{ id; comprobanteId; montoCentavos; estado }> ([] si falta) y aviso: string | null
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteDevoluciones } from './devolucionesApi'

const DEV = {
  id: 9, venta_id: 77, tipo: 'VENTA', usuario_id: 1, autorizado_por: 2, motivo: 'Producto fallado', total: false,
  monto_centavos: 300_000, fecha_hora: '2026-12-12T15:00:00Z', created_at: '2026-12-12T15:00:00Z',
}

function armar(estado: number, cuerpo: unknown) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) =>
    new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } }),
  )
  const cliente = crearClienteDevoluciones(crearApi({ fetch: f as unknown as typeof fetch }))
  const enviado = () => JSON.parse(String(f.mock.calls[0][1]?.body))
  return { cliente, f, enviado }
}

const base = { motivo: 'Producto fallado', total: false, items: [{ itemId: 1, cantidadMilesimas: 1000 }], pin: '1234' }

describe('devolución con nota de crédito (RF-38, CP-11)', () => {
  it('manda comprobante_id en el tramo elegido y nada más en los demás', async () => {
    const { cliente, enviado } = armar(201, { devolucion: DEV, abrir_cajon: false, notas_credito: [] })
    await cliente.registrarDevolucion(77, {
      ...base,
      tramos: [{ medio: 'QR', montoCentavos: 300_000, comprobanteId: 601 }, { medio: 'EFECTIVO', montoCentavos: 50_000 }],
    })
    expect(enviado().tramos).toEqual([
      { medio: 'QR', monto_centavos: 300_000, comprobante_id: 601 },
      { medio: 'EFECTIVO', monto_centavos: 50_000 },
    ])
  })

  it('manda sin_nota_credito: true cuando el cajero elige esa tarjeta', async () => {
    const { cliente, enviado } = armar(201, { devolucion: DEV, abrir_cajon: false })
    await cliente.registrarDevolucion(77, { ...base, tramos: [{ medio: 'QR', montoCentavos: 120_050, sinNotaCredito: true }] })
    expect(enviado().tramos).toEqual([{ medio: 'QR', monto_centavos: 120_050, sin_nota_credito: true }])
  })

  it('comprobanteId y sinNotaCredito juntos no salen a la red', async () => {
    const { cliente, f } = armar(201, { devolucion: DEV, abrir_cajon: false })
    const e = await cliente
      .registrarDevolucion(77, { ...base, tramos: [{ medio: 'QR', montoCentavos: 1000, comprobanteId: 601, sinNotaCredito: true }] })
      .catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('datos_invalidos')
    expect(f).not.toHaveBeenCalled()
  })

  it('un comprobanteId que no es entero positivo no sale a la red', async () => {
    for (const malo of [0, -3, 1.5, Number.NaN]) {
      const { cliente, f } = armar(201, { devolucion: DEV, abrir_cajon: false })
      const e = await cliente.registrarDevolucion(77, { ...base, tramos: [{ medio: 'QR', montoCentavos: 1000, comprobanteId: malo }] }).catch((x: unknown) => x)
      expect((e as ErrorApi).codigo).toBe('datos_invalidos')
      expect(f).not.toHaveBeenCalled()
    }
  })

  it('mapea notas_credito y el aviso de la respuesta', async () => {
    const { cliente } = armar(201, {
      devolucion: DEV, abrir_cajon: false,
      notas_credito: [{ id: 602, comprobante_id: 601, monto_centavos: 300_000, estado: 'PendienteCAE' }],
      aviso: 'La factura de esta venta quedó con error: la devolución sale sin nota de crédito. Avisá al Dueño.',
    })
    const r = await cliente.registrarDevolucion(77, base)
    expect(r.notasCredito).toEqual([{ id: 602, comprobanteId: 601, montoCentavos: 300_000, estado: 'PendienteCAE' }])
    expect(r.aviso).toBe('La factura de esta venta quedó con error: la devolución sale sin nota de crédito. Avisá al Dueño.')
  })

  it('sin notas_credito ni aviso en la respuesta: lista vacía y aviso null', async () => {
    const { cliente } = armar(201, { devolucion: DEV, abrir_cajon: true })
    const r = await cliente.registrarDevolucion(77, base)
    expect(r.notasCredito).toEqual([])
    expect(r.aviso).toBeNull()
    expect(r.abrirCajon).toBe(true)
  })

  it('los errores 409 y 400 del backend se muestran tal cual, con su código', async () => {
    const casos: Array<[number, string, string]> = [
      [409, 'comprobante_pendiente', 'Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada.'],
      [409, 'nc_supera_saldo', 'Esa factura admite hasta $7.000 de nota de crédito. Elegí otra o devolvé menos.'],
      [409, 'facturacion_en_curso', 'La factura de esta venta se está generando. Probá de nuevo en unos segundos.'],
      [400, 'elegir_comprobante', 'Esta venta tiene más de un pago con QR. Elegí la factura del pago que devolvés, o marcá "Sin nota de crédito" si ese pago no se facturó.'],
      [400, 'nota_credito_obligatoria', 'Todos los pagos con QR tienen factura. Elegí cuál anula la devolución.'],
    ]
    for (const [estado, codigo, mensaje] of casos) {
      const { cliente } = armar(estado, { error: { codigo, mensaje } })
      const e = await cliente.registrarDevolucion(77, base).catch((x: unknown) => x)
      expect(e).toBeInstanceOf(ErrorApi)
      expect((e as ErrorApi).codigo).toBe(codigo)
      expect((e as ErrorApi).message).toBe(mensaje)
      expect((e as ErrorApi).estado).toBe(estado)
    }
  })
})

describe('clave por envío (ADR 0084)', () => {
  const clavesDe = (f: { mock: { calls: unknown[][] } }) => f.mock.calls.map((c) => JSON.parse(String((c[1] as RequestInit).body)).clave_solicitud as string)

  it('sin respuesta, el reintento lleva la misma clave aunque se reabra la ventana; al resolverse nace otra', async () => {
    let cortado = true
    const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
      if (cortado) throw new TypeError('red')
      return new Response(JSON.stringify({ devolucion: DEV, abrir_cajon: false, repetida: true }), { status: 200, headers: { 'Content-Type': 'application/json' } })
    })
    const abrir = () => crearClienteDevoluciones(crearApi({ fetch: f as unknown as typeof fetch }))
    await expect(abrir().registrarDevolucion(501, base)).rejects.toBeInstanceOf(ErrorApi)
    cortado = false
    expect((await abrir().registrarDevolucion(501, base)).repetida).toBe(true)
    await abrir().registrarDevolucion(501, base)
    const [a, b, c] = clavesDe(f)
    expect(a).toMatch(/^[0-9a-f-]{36}$/)
    expect(b).toBe(a)
    expect(c).not.toBe(a)
  })

  it('cada venta y la seña llevan su propia clave, y clave_repetida la suelta', async () => {
    const { cliente, f } = armar(409, { error: { codigo: 'clave_repetida', mensaje: 'Esa devolución ya se registró con otros datos.' } })
    const sena = { tipo: 'SENA' as const, montoCentavos: 100, motivo: 'x', pin: '1234' }
    for (const enviar of [() => cliente.registrarDevolucion(601, base), () => cliente.registrarDevolucion(602, base), () => cliente.devolverSenaEnvase(sena), () => cliente.devolverSenaEnvase(sena)]) {
      await expect(enviar()).rejects.toMatchObject({ codigo: 'clave_repetida' })
    }
    expect(new Set(clavesDe(f)).size).toBe(4)
  })
})
