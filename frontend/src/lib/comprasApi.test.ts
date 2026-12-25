// RF-90, CP-97 (T-NUE-138): cliente de «Cambiar pedido» de una compra.
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { crearClienteCompras } from './comprasApi'

const compra = { id: 7, proveedor_id: 4, fecha: '2026-12-17', numero_comprobante: null, total_centavos: 100, pedido_id: 9, items: [] }

function clienteCon(cuerpo: unknown) {
  const fetch = vi.fn(async (_ruta: string, _init?: RequestInit) => new Response(JSON.stringify(cuerpo), { status: 200, headers: { 'Content-Type': 'application/json' } }))
  return { fetch, cliente: crearClienteCompras(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch })) }
}

describe('cambiarPedido', () => {
  it('manda el pedido elegido y trae la compra con cómo quedó cada pedido', async () => {
    const { fetch, cliente } = clienteCon({
      compra, cambiado: true,
      pedido_anterior: { id: 3, enviado_en: '2026-12-10T12:00:00Z', estado: 'ENVIADO', reabierto: true },
      pedido_nuevo: { id: 9, enviado_en: '2026-12-17T12:00:00Z', estado: 'RECIBIDO', reabierto: false },
    })
    const r = await cliente.cambiarPedido(7, 9)
    expect(fetch.mock.calls[0]![0]).toBe('/api/compras/7/pedido')
    expect(fetch.mock.calls[0]![1]).toMatchObject({ method: 'POST', body: '{"pedido_id":9}' })
    expect(r.compra.pedidoId).toBe(9)
    expect(r.anterior).toEqual({ id: 3, enviadoEn: '2026-12-10T12:00:00Z', estado: 'ENVIADO', reabierto: true })
    expect(r.nuevo?.estado).toBe('RECIBIDO')
  })
  it('«Sin pedido» viaja como null, no se omite', async () => {
    const { fetch, cliente } = clienteCon({ compra: { ...compra, pedido_id: null }, cambiado: false, pedido_anterior: null, pedido_nuevo: null })
    expect(await cliente.cambiarPedido(7, null)).toMatchObject({ compra: { pedidoId: null }, anterior: null, nuevo: null })
    expect(fetch.mock.calls[0]![1]!.body).toBe('{"pedido_id":null}')
  })
  it('una respuesta con otra forma no se da por buena', async () => {
    const { cliente } = clienteCon({ compra, pedido_anterior: null, pedido_nuevo: { id: 9, estado: 'RARO' } })
    await expect(cliente.cambiarPedido(7, 9)).rejects.toThrow()
  })
})
