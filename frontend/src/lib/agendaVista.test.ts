// RF-43, RF-90, HU-14, CP-71: lógica pura de la agenda de proveedores. Plan de pantalla T-PC6-03, tanda 1.
import { describe, expect, it } from 'vitest'
import type { PagoPendiente } from './agendaApi'
import {
  accionErrorPago,
  accionErrorPedido,
  armarAgenda,
  esErrorDePedidoElegido,
  fechaDiaMes,
  insigniaComparacion,
  insigniaPago,
  lineaProveedor,
  mezclarCerrados,
  textoAviso,
  textoCompraPedido,
  textoDetallePago,
  textoFaltantes,
  textoOpcionPedido,
} from './agendaVista'
import type { FichaProveedor } from './proveedores'
import type { ResumenPedido } from './reposicionApi'

const ficha = (id: number, o: Partial<FichaProveedor> = {}): FichaProveedor => ({
  id, nombre: `P${id}`, activo: true, cuit: null, telefono: null, contacto: null, diasVisita: null, notas: null, costoSinImpuestos: false, ivaPb: 2100, otrosImpuestosPb: 0, ...o,
})
const resumen = (id: number, proveedorId: number, o: Partial<ResumenPedido> = {}): ResumenPedido => ({
  id, proveedorId, proveedorNombre: `P${proveedorId}`, telefonoValido: true, usuarioId: 1, usuarioNombre: 'D', estado: 'ENVIADO',
  incluyeCostos: false, cantidadItems: 2, enviadoEn: '2026-12-16T15:00:00Z', cerradoEn: null, createdAt: '2026-12-16T14:00:00Z', updatedAt: '2026-12-16T15:00:00Z', ...o,
})
const pago = (id: number, proveedorId: number, o: Partial<PagoPendiente> = {}): PagoPendiente => ({
  id, proveedorId, proveedorNombre: `P${proveedorId}`, concepto: 'Factura', montoCentavos: 15000000, vence: '2026-12-20', estado: 'PENDIENTE',
  situacion: 'AL_DIA', diasParaVencer: 2, usuarioId: 1, usuarioNombre: 'D', cerradoPorUsuarioId: null, cerradoEn: null, createdAt: '2026-12-10T10:00:00Z', ...o,
})

describe('insigniaPago (RF-43): la situación la da el backend', () => {
  it.each([
    ['VENCIDO', '✕ Vencido', 'error'],
    ['VENCE_HOY', '! Vence hoy', 'aviso'],
    ['VENCE_MANANA', '! Vence mañana', 'aviso'],
    ['AL_DIA', 'Pendiente', 'neutra'],
  ] as const)('%s', (s, texto, tono) => expect(insigniaPago(s)).toEqual({ texto, tono }))
})

describe('insigniaComparacion (HU-14, CP-71)', () => {
  const r = (situacion: 'COMPLETO' | 'FALTA' | 'DE_MENOS' | 'DE_MAS' | 'NO_PEDIDO', faltanteMilesimas = 0, sobranteMilesimas = 0) => ({ situacion, faltanteMilesimas, sobranteMilesimas })
  it('las cinco situaciones', () => {
    expect(insigniaComparacion(r('COMPLETO'))).toEqual({ texto: '✓ Completo', tono: 'exito' })
    expect(insigniaComparacion(r('FALTA', 12000))).toEqual({ texto: '✕ Faltan 12', tono: 'error' })
    expect(insigniaComparacion(r('DE_MENOS', 6000))).toEqual({ texto: '! Faltan 6', tono: 'aviso' })
    expect(insigniaComparacion(r('DE_MAS', 0, 3000))).toEqual({ texto: '+ 3 de más', tono: 'info' })
    expect(insigniaComparacion(r('NO_PEDIDO'))).toEqual({ texto: 'No pedido', tono: 'neutra' })
  })
  it('pesable: kilos con coma, o gramos si es menos de 1 kg (mismo texto que el pedido)', () => {
    expect(insigniaComparacion(r('DE_MENOS', 500), 'PESABLE').texto).toBe('! Faltan 500 g')
    expect(insigniaComparacion(r('DE_MENOS', 1500), 'PESABLE').texto).toBe('! Faltan 1,5 kg')
    expect(insigniaComparacion(r('DE_MAS', 0, 2000), 'PESABLE').texto).toBe('+ 2 kg de más')
  })
})

describe('textoFaltantes', () => {
  it('cuenta FALTA y DE_MENOS', () => {
    expect(textoFaltantes([])).toBeNull()
    expect(textoFaltantes([{ situacion: 'COMPLETO' }, { situacion: 'DE_MAS' }, { situacion: 'NO_PEDIDO' }])).toBeNull()
    expect(textoFaltantes([{ situacion: 'FALTA' }, { situacion: 'COMPLETO' }])).toBe('Queda 1 producto con faltantes.')
    expect(textoFaltantes([{ situacion: 'FALTA' }, { situacion: 'DE_MENOS' }, { situacion: 'DE_MAS' }])).toBe('Quedan 2 productos con faltantes.')
  })
})

describe('textoAviso (RF-43)', () => {
  it('agrega el punto final una sola vez', () => {
    expect(textoAviso({ texto: 'Vence mañana el pago a Sur: $ 150.000,00 (Factura)' })).toBe('Vence mañana el pago a Sur: $ 150.000,00 (Factura).')
    expect(textoAviso({ texto: 'Ya tiene punto.' })).toBe('Ya tiene punto.')
    expect(textoAviso({ texto: '  Venció el pago a Sur  ' })).toBe('Venció el pago a Sur.')
  })
})

describe('armarAgenda', () => {
  it('orden de la API con los vacíos al final; pedidos por envío, pagos por vence e id', () => {
    const g = armarAgenda(
      [ficha(1), ficha(2), ficha(3)],
      [resumen(20, 3, { enviadoEn: '2026-12-17T10:00:00Z' }), resumen(10, 3, { enviadoEn: '2026-12-16T10:00:00Z' })],
      [pago(5, 3, { vence: '2026-12-22' }), pago(4, 3, { vence: '2026-12-20' }), pago(6, 2, { vence: '2026-12-21' })],
    )
    expect(g.map((x) => x.proveedor.id)).toEqual([2, 3, 1])
    expect(g[1].pedidos.map((p) => p.id)).toEqual([10, 20])
    expect(g[1].pagos.map((p) => p.id)).toEqual([4, 5])
  })

  it('un pedido sin envío se ordena por su creación; a igual instante, por id', () => {
    const g = armarAgenda(
      [ficha(1)],
      [
        resumen(3, 1, { enviadoEn: null, createdAt: '2026-12-16T09:00:00Z' }),
        resumen(2, 1, { enviadoEn: '2026-12-16T10:00:00Z' }),
        resumen(1, 1, { enviadoEn: '2026-12-16T10:00:00Z' }),
        resumen(4, 1, { enviadoEn: '2026-12-15T10:00:00Z' }),
      ],
      [],
    )
    expect(g[0].pedidos.map((p) => p.id)).toEqual([4, 3, 1, 2])
  })

  it('los dados de baja solo aparecen si tienen algo abierto', () => {
    const baja = ficha(9, { activo: false })
    expect(armarAgenda([ficha(1), baja], [], [])).toHaveLength(1)
    expect(armarAgenda([baja], [resumen(1, 9)], []).map((x) => x.proveedor.id)).toEqual([9])
    expect(armarAgenda([baja], [], [pago(1, 9)]).map((x) => x.proveedor.id)).toEqual([9])
  })
})

describe('lineaProveedor', () => {
  it('teléfono y días, solo uno o ninguno', () => {
    expect(lineaProveedor({ telefono: '011 1234-5678', diasVisita: 'Lunes y jueves' })).toEqual({ sinTelefono: false, texto: '011 1234-5678 · Lunes y jueves' })
    expect(lineaProveedor({ telefono: null, diasVisita: 'Martes' })).toEqual({ sinTelefono: true, texto: 'Martes' })
    expect(lineaProveedor({ telefono: '011 5', diasVisita: null })).toEqual({ sinTelefono: false, texto: '011 5' })
    expect(lineaProveedor({ telefono: ' ', diasVisita: ' ' })).toEqual({ sinTelefono: true, texto: '' })
  })
})

describe('textos cortos', () => {
  it('opción de pedido, con singular', () => {
    expect(textoOpcionPedido({ enviadoEn: '2026-12-16T15:00:00Z', createdAt: '2026-12-16T10:00:00Z', cantidadItems: 2 })).toBe('Pedido del 16/12 · 2 productos')
    expect(textoOpcionPedido({ enviadoEn: null, createdAt: '2026-12-16T10:00:00Z', cantidadItems: 1 })).toBe('Pedido del 16/12 · 1 producto')
  })
  it('el día se cuenta en Buenos Aires (00:30Z del 17 es el 16 a la noche)', () => {
    expect(textoOpcionPedido({ enviadoEn: '2026-12-17T00:30:00Z', createdAt: '', cantidadItems: 3 })).toBe('Pedido del 16/12 · 3 productos')
  })
  it('fecha, detalle del pago y compra', () => {
    expect(fechaDiaMes('2026-12-05')).toBe('05/12')
    expect(textoDetallePago({ concepto: 'Factura A-0001-123', vence: '2026-12-15' })).toBe('Factura A-0001-123 · vence 15/12')
    expect(textoCompraPedido({ fecha: '2026-12-16', numeroComprobante: 'A-0003-00012398' })).toBe('16/12 · A-0003-00012398')
    expect(textoCompraPedido({ fecha: '2026-12-16', numeroComprobante: null })).toBe('16/12')
  })
})

describe('mezclarCerrados', () => {
  it('une por cerradoEn e id descendentes y respeta el tope', () => {
    const a = pago(1, 1, { estado: 'PAGADO', cerradoEn: '2026-12-16T10:00:00Z' })
    const b = pago(2, 1, { estado: 'ANULADO', cerradoEn: '2026-12-17T10:00:00Z' })
    const c = pago(3, 1, { estado: 'PAGADO', cerradoEn: '2026-12-17T10:00:00Z' })
    expect(mezclarCerrados([a, c], [b]).map((p) => p.id)).toEqual([3, 2, 1])
    expect(mezclarCerrados([a, c], [b], 2).map((p) => p.id)).toEqual([3, 2])
  })
})

describe('acciones ante un error', () => {
  it('pagos', () => {
    expect(accionErrorPago('pago_cerrado')).toBe('recargar')
    expect(accionErrorPago('pago_repetido')).toBe('cargar_igual')
    expect(accionErrorPago('datos_invalidos')).toBe('campo')
    expect(accionErrorPago('padre_inactivo')).toBe('aviso')
    expect(accionErrorPago('solicitud_repetida')).toBe('aviso')
    expect(accionErrorPago('no_existe')).toBe('aviso')
  })
  it('pedidos', () => {
    for (const c of ['pedido_cerrado', 'pedido_con_compras', 'pedido_no_enviado']) expect(accionErrorPedido(c)).toBe('recargar')
    expect(accionErrorPedido('no_existe')).toBe('volver')
    expect(accionErrorPedido('error_interno')).toBe('aviso')
  })
  it('pedido elegido al guardar una compra', () => {
    for (const c of ['pedido_cerrado', 'pedido_no_enviado', 'pedido_otro_proveedor']) expect(esErrorDePedidoElegido(c, 409)).toBe(true)
    expect(esErrorDePedidoElegido('datos_invalidos', 400)).toBe(true)
    expect(esErrorDePedidoElegido('solicitud_repetida', 409)).toBe(false)
  })
})
