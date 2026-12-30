// T-AND1-02 (T8): si el teléfono no puede guardar el cobro, no sale ningún pedido, con el mismo almacén que la app.
import { afterEach, describe, expect, it } from 'vitest'
import { crearApiCelular } from '../lib/apiCelular'
import { crearAlmacenes } from '../lib/almacenCelular'
import { crearCobrosApp } from './cobrosApp'

const AVISO = 'Este celular no puede guardar el cobro. Cobralo en la PC.'
const json = (cuerpo: unknown) => new Response(JSON.stringify(cuerpo))
const CUENTAS = [
  { id: 2, nombre: 'MP', admite_transferencia: true, busca_transferencia: true, admite_qr: true, busca_qr: true },
  { id: 3, nombre: 'Banco', admite_transferencia: true, busca_transferencia: false },
]
const TICKET = {
  id: 41, numero_ticket: 7, turno_id: 1, estado: 'EnCurso', fecha_hora: '2026-12-29T10:00:00Z', cliente_id: 3,
  total_bruto_centavos: 500, ajustes_centavos: 0, total_final_centavos: 500, unidades: 1, ultimo_item_id: 1,
  items: [{ id: 1, producto_id: 3, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidad_milesimas: 1000, unidades_por_pack: 1, precio_unitario_centavos: 500, importe_centavos: 500 }],
}

const lleno = () => ({
  getItem: () => null,
  setItem: () => {
    throw new Error('QuotaExceededError')
  },
  removeItem: () => {},
})

const limpiar: Array<() => void> = []
afterEach(() => limpiar.splice(0).forEach((f) => f()))

function armar() {
  const cobros: string[] = []
  const api = crearApiCelular({
    alNoVinculado: () => {},
    fetch: (async (url: RequestInfo | URL, init?: RequestInit) => {
      if ((init?.method ?? 'GET') !== 'GET') cobros.push(String(url))
      if (String(url) === '/api/celular/cuentas-cobro') return json(CUENTAS)
      if (String(url) === '/api/caja/ticket') return json({ venta: TICKET })
      return json({ turno_abierto: true })
    }) as typeof fetch,
  })
  return { api, cobros }
}

describe('sin poder guardar el cobro', () => {
  it.each([
    ['EFECTIVO', {}],
    ['TRANSFERENCIA', { cuentaId: 2 }],
    ['QR', { cuentaId: 2 }],
    ['FIADO', {}],
    ['TRANSFERENCIA', { cuentaId: 3 }],
  ] as const)('venta con %s %o: 0 pedidos y el aviso', async (medio, p) => {
    const { api, cobros } = armar()
    const { venta: v } = crearCobrosApp(api, lleno)
    limpiar.push(() => v.reiniciar())
    await v.entrar()
    v.medio = medio
    let r = await v.cobrar(p)
    if (v.manual) r = await v.cargarAMano()
    expect(r).toMatchObject({ ok: false, mensaje: AVISO })
    expect(v.error).toBe(AVISO)
    expect(cobros).toEqual([])
    expect([v.ocupado, v.fase, v.pendiente()]).toEqual([false, 'libre', null])
  })

  it.each([
    ['EFECTIVO', undefined],
    ['TRANSFERENCIA', 2],
    ['QR', 2],
    ['TRANSFERENCIA', 3],
  ] as const)('deuda con %s (cuenta %s): 0 pedidos y el aviso', async (medio, cuentaId) => {
    const { api, cobros } = armar()
    const { deuda: d } = crearCobrosApp(api, lleno)
    limpiar.push(() => d.reiniciar())
    await d.entrar(3)
    await d.cobrar({ clienteId: 3, montoCentavos: 500, medio, cuentaId })
    if (d.manual) await d.cargarAMano()
    expect(d.error).toBe(AVISO)
    expect(cobros).toEqual([])
    expect([d.ocupado, d.fase, d.pendiente(), d.manual]).toEqual([false, 'libre', null, null])
  })
})

describe('los avisos y el resto', () => {
  it('siguen sin fallar con el almacenamiento bloqueado', () => {
    const { almacen } = crearAlmacenes(() => {
      throw new Error('SecurityError')
    })
    expect(() => almacen.setItem('a', '1')).not.toThrow()
    expect(almacen.getItem('a')).toBeNull()
    expect(() => almacen.removeItem('a')).not.toThrow()
  })
})
