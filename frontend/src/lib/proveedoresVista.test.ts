// Lista de Proveedores (lienzo 00f4, ProvListaPanel; RF-66, RF-43): deudas, chip, detalle y filtros.
import { describe, expect, it } from 'vitest'
import type { PagoPendiente } from './agendaApi'
import type { FichaProveedor } from './proveedores'
import {
  centavosDePedidoMinimo,
  deudasPorProveedor,
  filtrarProveedores,
  textoPedidoMinimo,
} from './proveedoresVista'

const pago = (o: Partial<PagoPendiente>): PagoPendiente =>
  ({ id: 1, proveedorId: 1, proveedorNombre: 'A', concepto: 'x', montoCentavos: 100, vence: '2026-12-19', estado: 'PENDIENTE', situacion: 'AL_DIA', diasParaVencer: 5, ...o }) as PagoPendiente
const prov = (o: Partial<FichaProveedor>): FichaProveedor => ({ id: 1, nombre: 'Distribuidora Sur', activo: true, telefono: '011 5555', contacto: 'Carlos', diasVisita: 'Martes', cuit: null, notas: null, ...o }) as FichaProveedor

describe('proveedoresVista', () => {
  it('suma lo urgente de la peor situación y deja el resto como pendiente', () => {
    const d = deudasPorProveedor([
      pago({ montoCentavos: 15_000_000, situacion: 'VENCIDO' }),
      pago({ montoCentavos: 5_000_000, situacion: 'VENCE_HOY' }),
      pago({ montoCentavos: 1_000_000, situacion: 'VENCIDO' }),
      pago({ montoCentavos: 700, estado: 'PAGADO', situacion: null }),
    ])
    const x = d.get(1)!
    expect(x.situacion).toBe('VENCIDO')
    expect(x.urgenteCentavos).toBe(16_000_000)
    expect(x.cantidad).toBe(3)
  })

  it('detalle de la fila y filtros', () => {
    const deudas = deudasPorProveedor([pago({ proveedorId: 2, situacion: 'VENCIDO' })])
    const lista = [prov({ id: 1 }), prov({ id: 2, nombre: 'Lácteos del Oeste', telefono: '011 9988-7766' }), prov({ id: 3, nombre: 'Baja', activo: false })]
    expect(filtrarProveedores(lista, 'todos', '', deudas).map((p) => p.id)).toEqual([1, 2])
    expect(filtrarProveedores(lista, 'por-pagar', '', deudas).map((p) => p.id)).toEqual([2])
    expect(filtrarProveedores(lista, 'bajas', '', deudas).map((p) => p.id)).toEqual([3])
    expect(filtrarProveedores(lista, 'todos', 'lacteos', deudas).map((p) => p.id)).toEqual([2])
    expect(filtrarProveedores(lista, 'todos', '9988', deudas).map((p) => p.id)).toEqual([2])
  })

  it('pedido mínimo en pesos enteros', () => {
    expect(centavosDePedidoMinimo('$80.000')).toBe(8_000_000)
    expect(centavosDePedidoMinimo('')).toBeNull()
    expect(centavosDePedidoMinimo('abc')).toBeUndefined()
    // El punto es solo de miles: «80000.50» no se lee como $8.000.050.
    expect(centavosDePedidoMinimo('80000.50')).toBeUndefined()
    expect(centavosDePedidoMinimo('80000')).toBe(8_000_000)
    expect(centavosDePedidoMinimo('80.000,5')).toBe(8_000_050)
    expect(centavosDePedidoMinimo('1.00')).toBeUndefined()
    // RF-66: lo guardado vuelve al campo tal como se lee.
    expect(textoPedidoMinimo(null)).toBe('')
    expect(centavosDePedidoMinimo(textoPedidoMinimo(8_000_000))).toBe(8_000_000)
  })
})
