// RF-52, HU-13, CP-16 (T-PC5-05): lógica pura del visor del cliente.
import { describe, expect, it } from 'vitest'
import {
  avisoQR,
  capacidadFilas,
  contarArticulos,
  detalleFila,
  filasVisibles,
  hayTicketVisible,
  qrDeJSON,
  textoArticulos,
  textoDescuento,
  textoPagaste,
  textoRecargo,
  ticketDeJSON,
  TICKET_VACIO,
  type VisorItem,
  type VisorTicket,
} from './visor'

const item = (cantidadMilesimas: number, precio: number, importe: number, descripcion = 'X'): VisorItem => ({
  descripcion, cantidadMilesimas, precioUnitarioCentavos: precio, importeCentavos: importe,
})

const conQR = (estado: string, monto: number, total = 1_230_000, medio = 'QR', destino = ''): VisorTicket => ({
  ...TICKET_VACIO,
  estado: 'esperando_pago',
  totalCentavos: total,
  cobroQR: { ventaId: 1, medio, destino, montoCentavos: monto, estado, venceEn: '2026-12-17T10:00:00Z' },
})

describe('detalleFila (RF-52)', () => {
  it('unidad suelta: «1» y sin detalle', () => {
    expect(detalleFila(item(1000, 150_000, 150_000))).toEqual({ cantidad: '1', detalle: null })
  })
  it('entera mayor a 1: cantidad y «$X c/u»', () => {
    expect(detalleFila(item(3000, 110_000, 330_000))).toEqual({ cantidad: '3', detalle: '$1.100 c/u' })
  })
  it('con fracción: «1» y «0,250 kg × $12.000 el kilo»', () => {
    expect(detalleFila(item(250, 1_200_000, 300_000))).toEqual({ cantidad: '1', detalle: '0,250 kg × $12.000 el kilo' })
  })
})

describe('artículos', () => {
  it('suma unidades enteras y cuenta 1 por pesable', () => {
    const items = [item(1000, 1, 1), item(1000, 1, 1), item(3000, 1, 3), item(250, 1, 1)]
    expect(contarArticulos(items)).toBe(6)
  })
  it('singular y plural', () => {
    expect(textoArticulos(1)).toBe('1 artículo')
    expect(textoArticulos(6)).toBe('6 artículos')
    expect(textoArticulos(0)).toBe('0 artículos')
  })
})

describe('avisoQR (CP-16)', () => {
  it('en espera y por el total: aviso sin monto', () => {
    for (const e of ['Creado', 'EsperandoPago', 'Timeout']) {
      expect(avisoQR(conQR(e, 1_230_000))).toEqual({ icono: 'qr', texto: 'Escaneá el QR de la caja', destino: null, monto: null })
    }
  })
  it('por una parte: muestra el monto', () => {
    expect(avisoQR(conQR('EsperandoPago', 730_000))).toMatchObject({ monto: '$7.300' })
  })
  // RF-52 (D24): el cartel del QR sale solo con QR.
  it('transferencia: el monto y el alias, sin repetir el monto', () => {
    expect(avisoQR(conQR('EsperandoPago', 530_000, 530_000, 'TRANSFERENCIA', 'almacen.mp'))).toEqual({
      icono: 'transferencia', texto: 'Transferí $5.300 a', destino: 'almacen.mp', monto: null,
    })
    expect(avisoQR(conQR('EsperandoPago', 530_000, 900_000, 'TRANSFERENCIA'))).toEqual({
      icono: 'transferencia', texto: 'Transferí $5.300', destino: null, monto: null,
    })
  })
  it('Point: «Pasá la tarjeta», con el monto solo si no es el total', () => {
    expect(avisoQR(conQR('EsperandoPago', 530_000, 530_000, 'POINT'))).toEqual({
      icono: 'tarjeta', texto: 'Pasá la tarjeta', destino: null, monto: null,
    })
    expect(avisoQR(conQR('EsperandoPago', 530_000, 900_000, 'POINT'))).toMatchObject({ monto: '$5.300' })
  })
  it('transferencia o Point ya cobrados o cancelados: sin aviso', () => {
    for (const m of ['TRANSFERENCIA', 'POINT']) {
      for (const e of ['Vencido', 'Cancelado', 'Rechazado', 'Aprobado']) expect(avisoQR(conQR(e, 530_000, 530_000, m, 'almacen.mp'))).toBeNull()
    }
  })
  it('Vencido, Cancelado, Rechazado y Aprobado no avisan; sin cobro tampoco', () => {
    for (const e of ['Vencido', 'Cancelado', 'Rechazado', 'Aprobado']) expect(avisoQR(conQR(e, 1_230_000))).toBeNull()
    expect(avisoQR(TICKET_VACIO)).toBeNull()
  })
})

describe('filas visibles', () => {
  it('capacidad: 9 en 1366×768 y 11 en 1920×1080 (alto de la lista)', () => {
    expect(capacidadFilas(704, 16)).toBe(9)
    expect(capacidadFilas(1000, 20)).toBe(11)
    expect(capacidadFilas(0, 16)).toBe(1)
  })
  it('deja las últimas filas enteras', () => {
    const f = Array.from({ length: 14 }, (_, i) => i + 1)
    expect(filasVisibles(f, 9)).toEqual([6, 7, 8, 9, 10, 11, 12, 13, 14])
    expect(filasVisibles(f.slice(0, 3), 9)).toEqual([1, 2, 3])
  })
})

describe('textos', () => {
  it('pagaste, descuento y recargo con formato de pesos', () => {
    expect(textoPagaste(1_230_000)).toBe('Pagaste $12.300')
    expect(textoDescuento(-50_000)).toBe('Descuento −$500')
    expect(textoRecargo(30_000)).toBe('Recargo $300')
  })
})

describe('ticketDeJSON', () => {
  it('lee el contrato del backend', () => {
    const t = ticketDeJSON({
      estado: 'esperando_pago',
      items: [{ descripcion: 'Leche', cantidad_milesimas: 3000, precio_unitario_centavos: 110_000, importe_centavos: 330_000 }],
      total_centavos: 280_000, descuento_centavos: -50_000, recargo_centavos: 0,
      cobro_qr: { venta_id: 4, medio: 'TRANSFERENCIA', destino: 'almacen.mp', monto_centavos: 280_000, estado: 'EsperandoPago', vence_en: '2026-12-17T10:00:00Z' },
    })
    expect(t.estado).toBe('esperando_pago')
    expect(t.items[0]).toEqual({ descripcion: 'Leche', cantidadMilesimas: 3000, precioUnitarioCentavos: 110_000, importeCentavos: 330_000 })
    expect(t.descuentoCentavos).toBe(-50_000)
    expect(t.cobroQR).toMatchObject({ ventaId: 4, medio: 'TRANSFERENCIA', destino: 'almacen.mp' })
  })
  it('lo malformado queda vacío', () => {
    expect(ticketDeJSON(null)).toEqual(TICKET_VACIO)
    expect(ticketDeJSON({ estado: 'otro', items: 'x', total_centavos: 1.5 })).toEqual(TICKET_VACIO)
    expect(qrDeJSON(5)).toBeNull()
  })
})

describe('hayTicketVisible (RF-52)', () => {
  it('venta abierta sin ítems ni importe: se ve el «¡Bienvenido!»', () => {
    expect(hayTicketVisible({ ...TICKET_VACIO, estado: 'en_curso' })).toBe(false)
    expect(hayTicketVisible(TICKET_VACIO)).toBe(false)
  })
  it('con ítems, con importe o con un cobro QR, se ve el ticket', () => {
    const leche = { descripcion: 'Leche', cantidadMilesimas: 1000, precioUnitarioCentavos: 110_000, importeCentavos: 110_000 }
    expect(hayTicketVisible({ ...TICKET_VACIO, estado: 'en_curso', items: [leche], totalCentavos: 110_000 })).toBe(true)
    expect(hayTicketVisible({ ...TICKET_VACIO, estado: 'en_curso', totalCentavos: 5_000, recargoCentavos: 5_000 })).toBe(true)
    expect(
      hayTicketVisible({ ...TICKET_VACIO, estado: 'esperando_pago', cobroQR: { ventaId: 1, medio: 'QR', destino: '', montoCentavos: 0, estado: 'Creado', venceEn: '' } }),
    ).toBe(true)
  })
})
