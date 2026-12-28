// RF-43, RF-90, HU-14, CP-71: lógica pura de la agenda de proveedores. Plan de pantalla T-PC6-03, tanda 1.
import { describe, expect, it } from 'vitest'
import type { PagoPendiente } from './agendaApi'
import {
  accionErrorPago,
  textoSiguiente,
  accionErrorPedido,
  esErrorDePedidoElegido,
  fechaDiaMes,
  insigniaComparacion,
  mezclarCerrados,
  opcionesCambioPedido,
  textoAviso,
  textoAvisosPagos,
  textoCambioPedido,
  textoCompraPedido,
  textoDetallePago,
  textoFaltantes,
  textoOpcionPedido,
} from './agendaVista'

const pago = (id: number, proveedorId: number, o: Partial<PagoPendiente> = {}): PagoPendiente => ({
  id, proveedorId, proveedorNombre: `P${proveedorId}`, concepto: 'Factura', montoCentavos: 15000000, vence: '2026-12-20', estado: 'PENDIENTE',
  situacion: 'AL_DIA', diasParaVencer: 2, usuarioId: 1, usuarioNombre: 'D', cerradoPorUsuarioId: null, cerradoEn: null, createdAt: '2026-12-10T10:00:00Z', repite: null, compraId: null, reabrePagoId: null, reabiertoComoId: null, ...o,
})

describe('textoAvisosPagos: la pestaña «Pagos» dice qué cuenta (RF-43)', () => {
  const a = (vence: string) => ({ datos: { vence } })
  it('los vencidos, o los que están por vencer', () => {
    expect(textoAvisosPagos([a('2026-12-19'), a('2026-12-20'), a('2026-12-21')], '2026-12-20')).toBe('1 vencido')
    expect(textoAvisosPagos([a('2026-12-01'), a('2026-12-02')], '2026-12-20')).toBe('2 vencidos')
    expect(textoAvisosPagos([a('2026-12-20'), a('2026-12-21')], '2026-12-20')).toBe('2 por vencer')
  })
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
    expect(accionErrorPago('clave_repetida')).toBe('aviso')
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
    expect(esErrorDePedidoElegido('clave_repetida', 409)).toBe(false)
  })
})

describe('textoSiguiente', () => {
  it('RF-43: dice el mes y el vencimiento del pago que se anotó solo', () => {
    expect(textoSiguiente('2027-01-31')).toBe('Se anotó el de enero, vence el 31/01.')
  })
})

// RF-90, CP-97 (propuesta 0136): cambiar el pedido de una compra ya guardada.
describe('cambiar el pedido de una compra', () => {
  const pedido = (id: number, dia: number, cantidadItems: number) => ({ id, enviadoEn: `2026-12-${dia}T15:00:00Z`, createdAt: '2026-12-01T10:00:00Z', cantidadItems })
  const del = (dia: number, estado: 'ENVIADO' | 'RECIBIDO', reabierto = false) => ({ id: dia, enviadoEn: `2026-12-${dia}T15:00:00Z`, estado, reabierto })

  it('ofrece los enviados con fecha y productos, sin el de ahora, y «Sin pedido» al final', () => {
    expect(opcionesCambioPedido([pedido(3, 10, 1), pedido(4, 17, 2)], 3)).toEqual([
      { id: '4', nombre: 'Pedido del 17/12', detalle: '2 productos' },
      { id: 'ninguno', nombre: 'Sin pedido' },
    ])
  })
  it('sin pedido hoy no ofrece «Sin pedido»; sin otros enviados, solo «Sin pedido» si tiene uno', () => {
    expect(opcionesCambioPedido([pedido(3, 10, 1)], null)).toEqual([{ id: '3', nombre: 'Pedido del 10/12', detalle: '1 producto' }])
    expect(opcionesCambioPedido([], null)).toEqual([])
    expect(opcionesCambioPedido([pedido(3, 10, 1)], 3)).toEqual([{ id: 'ninguno', nombre: 'Sin pedido' }])
  })
  it('el aviso dice cómo quedó cada pedido', () => {
    const texto = (anterior: ReturnType<typeof del> | null, nuevo: ReturnType<typeof del> | null) => textoCambioPedido({ anterior, nuevo })
    expect(texto(del(10, 'ENVIADO', true), del(17, 'RECIBIDO'))).toBe('Listo. El pedido del 17/12 quedó recibido y el del 10/12 volvió a enviado.')
    expect(texto(del(10, 'ENVIADO'), del(17, 'RECIBIDO'))).toBe('Listo. El pedido del 17/12 quedó recibido.')
    expect(texto(del(10, 'ENVIADO', true), del(17, 'ENVIADO'))).toBe('Listo. La compra quedó en el pedido del 17/12 y el del 10/12 volvió a enviado.')
    expect(texto(null, del(17, 'ENVIADO'))).toBe('Listo. La compra quedó en el pedido del 17/12.')
    expect(texto(del(10, 'ENVIADO', true), null)).toBe('Listo. La compra quedó sin pedido y el pedido del 10/12 volvió a enviado.')
    expect(texto(del(10, 'RECIBIDO'), null)).toBe('Listo. La compra quedó sin pedido.')
  })
})
