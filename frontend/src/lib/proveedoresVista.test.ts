// Lista de Proveedores (lienzo 00f4, ProvListaPanel; RF-66, RF-43): deudas, chip, detalle y filtros.
import { describe, expect, it } from 'vitest'
import type { PagoPendiente } from './agendaApi'
import type { FichaProveedor } from './proveedores'
import {
  centavosDePedidoMinimo,
  chipDeuda,
  detalleProductoDeProveedor,
  deudasPorProveedor,
  filtrarProveedores,
  stockProductoDeProveedor,
  subDeuda,
  subProveedor,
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
    expect(chipDeuda(x)).toBe('! Vencido $160.000')
    expect(subDeuda(x).texto).toContain('Le debés $160.000 vencido')
  })

  it('chips de hoy y mañana, y vacío sin urgencia', () => {
    expect(chipDeuda(deudasPorProveedor([pago({ montoCentavos: 6_230_000, situacion: 'VENCE_HOY' })]).get(1))).toBe('! Vence hoy $62.300')
    expect(chipDeuda(deudasPorProveedor([pago({ montoCentavos: 8_450_000, situacion: 'VENCE_MANANA' })]).get(1))).toBe('Vence mañana $84.500')
    expect(chipDeuda(deudasPorProveedor([pago({})]).get(1))).toBe('')
    expect(chipDeuda(undefined)).toBe('')
  })

  it('detalle de la fila y filtros', () => {
    expect(subProveedor(prov({}))).toBe('Martes · Carlos')
    expect(subProveedor(prov({ diasVisita: null, contacto: null }))).toBe('011 5555')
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

  // RF-66: «Lo que le comprás» de la ficha del proveedor.
  it('detalle y stock de lo que se le compra', () => {
    const p = { cadaDias: 20, ultimaCompra: '2026-11-26', costoCentavos: 89_000 }
    expect(detalleProductoDeProveedor(p, '2026-12-20')).toBe('Cada 20 días · última hace 24 días · $890')
    expect(detalleProductoDeProveedor({ ...p, cadaDias: null, ultimaCompra: '2026-12-20' }, '2026-12-20')).toBe('última hoy · $890')
    expect(detalleProductoDeProveedor({ ...p, cadaDias: 1, ultimaCompra: '2026-12-19' }, '2026-12-20')).toBe('Todos los días · última ayer · $890')
    expect(stockProductoDeProveedor(4000)).toBe('Quedan 4')
    expect(stockProductoDeProveedor(2500)).toBe('Quedan 2,5')
    expect(stockProductoDeProveedor(1000)).toBe('Queda 1')
    expect(stockProductoDeProveedor(0)).toBe('Sin stock')
    expect(stockProductoDeProveedor(null)).toBe('—')
  })
})
