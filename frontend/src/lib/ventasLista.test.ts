// RF-33 RF-47 HU-17 T-DIS-04 (carril D, lienzo Ventas): buscador «Número o importe», unión de las dos consultas,
// columnas Medio y Factura (siempre ícono + texto) y número con 4 dígitos.
import { describe, expect, it, vi } from 'vitest'
import type { VentaResumen } from './devolucionesApi'
import { crearBusquedaSola, ESPERA_VENTAS_MS, interpretarBusqueda, numeroComprobante, numeroVenta, textoArticulos, unirVentas } from './ventasLista'

describe('interpretarBusqueda', () => {
  it('vacío lista el período', () => {
    expect(interpretarBusqueda('  ')).toEqual({ tipo: 'vacia' })
  })
  it('un entero busca por número y por importe', () => {
    expect(interpretarBusqueda('87')).toEqual({ tipo: 'buscar', numero: 87, totalCentavos: 8_700 })
    expect(interpretarBusqueda('1500')).toEqual({ tipo: 'buscar', numero: 1500, totalCentavos: 150_000 })
  })
  it('con $, coma o punto es solo importe', () => {
    expect(interpretarBusqueda('$1.500')).toEqual({ tipo: 'buscar', numero: null, totalCentavos: 150_000 })
    expect(interpretarBusqueda('1.500')).toEqual({ tipo: 'buscar', numero: null, totalCentavos: 150_000 })
    expect(interpretarBusqueda('$ 23.200')).toEqual({ tipo: 'buscar', numero: null, totalCentavos: 2_320_000 })
    expect(interpretarBusqueda('1500,5')).toEqual({ tipo: 'buscar', numero: null, totalCentavos: 150_050 })
    expect(interpretarBusqueda('1.234.567,89')).toEqual({ tipo: 'buscar', numero: null, totalCentavos: 123_456_789 })
    expect(interpretarBusqueda('12.50')).toEqual({ tipo: 'buscar', numero: null, totalCentavos: 1_250 })
  })
  it('texto raro, cero o importe sobre el tope: inválido', () => {
    for (const t of ['abc', '0', '$0', '12,345', '1.50.0', '-5', '$200.000.000']) {
      expect(interpretarBusqueda(t), t).toEqual({ tipo: 'invalida' })
    }
  })
  it('número enorme: solo número (el importe se pasa del tope)', () => {
    expect(interpretarBusqueda('999999999999')).toEqual({ tipo: 'buscar', numero: 999_999_999_999, totalCentavos: null })
  })
})

const v = (id: number): VentaResumen => ({
  id, numeroTicket: id, turnoId: 1, dispositivoId: 1, clienteId: null, clienteNombre: null, fechaHora: '2026-12-14T13:00:00Z',
  totalFinalCentavos: 100, devueltoCentavos: 0, remanenteCentavos: 100, estado: 'Confirmada',
})

describe('lista', () => {
  it('une sin repetir, la más nueva primero', () => {
    expect(unirVentas([v(3), v(1)], [v(2), v(3)]).map((x) => x.id)).toEqual([3, 2, 1])
  })
  it('número de 4 dígitos', () => {
    expect(numeroVenta(86)).toBe('0086')
    expect(numeroVenta(12345)).toBe('12345')
  })
  it('artículos y comprobante', () => {
    expect(textoArticulos(1)).toBe('1 artículo')
    expect(textoArticulos(3)).toBe('3 artículos')
    expect(numeroComprobante(1, 412)).toBe('00001-00000412')
  })
})

describe('crearBusquedaSola', () => {
  it('busca al dejar de escribir, sin Enter; lo escrito a medias no busca y vaciar vuelve en el acto', () => {
    vi.useFakeTimers()
    const buscar = vi.fn()
    const invalida = vi.fn()
    const b = crearBusquedaSola({ buscar, invalida })
    b.escribir('9')
    b.escribir('99999')
    vi.advanceTimersByTime(ESPERA_VENTAS_MS - 1)
    expect(buscar).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1)
    expect(buscar).toHaveBeenCalledTimes(1)

    b.escribir('12,')
    vi.advanceTimersByTime(ESPERA_VENTAS_MS)
    expect(invalida).toHaveBeenCalledTimes(1)
    expect(buscar).toHaveBeenCalledTimes(1)

    b.escribir('')
    expect(buscar).toHaveBeenCalledTimes(2)

    b.escribir('15')
    b.dejar()
    vi.advanceTimersByTime(ESPERA_VENTAS_MS)
    expect(buscar).toHaveBeenCalledTimes(2)
    vi.useRealTimers()
  })
})
