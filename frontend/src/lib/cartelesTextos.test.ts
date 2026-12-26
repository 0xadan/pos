// RF-16 (ADR 0068): textos de los carteles. Sin cuentas: solo dar forma a lo que trae el backend.
import { describe, expect, it } from 'vitest'
import { rangoFechas, unidadPrecio, cantidadPesable, diaYFecha, diasDeSemana, fechaCorta, importeConEspacio, partirPrecio, porcentajeDePB, lineaFiambre, cantidadDeBanda } from './cartelesTextos'
import type { ProductoCartel, VigenciaCartel } from './cartelesApi'

describe('partirPrecio', () => {
  it.each([
    [399000, '3.990', '00'],
    [166667, '1.666', '67'],
    [5, '0', '05'],
    [100, '1', '00'],
    [123456789, '1.234.567', '89'],
  ])('%i → %s / %s', (c, entero, centavos) => {
    expect(partirPrecio(c)).toEqual({ entero, centavos })
  })
})

describe('fechas de Buenos Aires', () => {
  it('2026-12-14T03:00:00Z → 14/12/26', () => {
    expect(fechaCorta('2026-12-14T03:00:00Z')).toBe('14/12/26')
  })
  it('un minuto antes todavía es el día anterior', () => {
    expect(fechaCorta('2026-12-14T02:59:00Z')).toBe('13/12/26')
  })
  const v: VigenciaCartel = { desde: '2026-12-14T03:00:00Z', hasta: '2026-12-20T03:00:00Z', dias: 6, dias_semana: [], solo_hoy: false, texto: 'Del 14/12/2026 al 19/12/2026' }
  it('último día de la vigencia con su día de la semana', () => {
    expect(diaYFecha(v)).toBe('SÁBADO 19/12')
  })
  it('días de la semana cubiertos (lunes a sábado)', () => {
    expect(diasDeSemana(v)).toEqual([true, true, true, true, true, true, false])
  })
  // RF-14 RF-16 (I55)
  it('con días elegidos marca solo esos, dentro de la vigencia', () => {
    const dosSemanas = { ...v, hasta: '2026-12-29T03:00:00Z', dias: 15 }
    expect(diasDeSemana({ ...dosSemanas, dias_semana: [5] })).toEqual([false, false, false, false, true, false, false])
    expect(diasDeSemana({ ...v, dias_semana: [1, 7] })).toEqual([true, false, false, false, false, false, false])
  })
})

describe('rango y unidad', () => {
  const v = (desde: string, hasta: string): VigenciaCartel => ({ desde, hasta, dias: 1, dias_semana: [], solo_hoy: false, texto: '' })
  it('rango de una lista', () => {
    expect(rangoFechas([v('2026-12-14T03:00:00Z', '2026-12-18T03:00:00Z'), v('2026-12-15T03:00:00Z', '2026-12-20T03:00:00Z')])).toBe('DEL 14/12 AL 19/12')
    expect(rangoFechas([])).toBeNull()
  })
  it('unidad del precio', () => {
    const base = { banda: 'OFERTA', tipo: 'PRECIO', productos: [{ pesable: false }] } as unknown as Parameters<typeof unidadPrecio>[0]
    expect(unidadPrecio(base)).toBe('c/u')
    expect(unidadPrecio({ ...base, banda: 'LLEVANDO 3' })).toBe('los 3')
    expect(unidadPrecio({ ...base, productos: [{ pesable: true }] } as unknown as Parameters<typeof unidadPrecio>[0])).toBe('el kilo')
    expect(unidadPrecio({ ...base, tipo: 'COMBO' })).toBe('el combo')
  })
})

describe('formatos', () => {
  it('importe con espacio', () => expect(importeConEspacio(1200000)).toBe('$ 12.000'))
  it('puntos básicos', () => {
    expect(porcentajeDePB(2000)).toBe('20')
    expect(porcentajeDePB(1250)).toBe('12,5')
    expect(porcentajeDePB(1205)).toBe('12,05')
    expect(porcentajeDePB(-1250)).toBe('-12,5')
    expect(porcentajeDePB(-50)).toBe('-0,5')
    expect(porcentajeDePB(-2000)).toBe('-20')
    expect(porcentajeDePB(0)).toBe('0')
  })
  it('cantidades pesables', () => {
    expect(cantidadPesable(100)).toBe('100 g')
    expect(cantidadPesable(1500)).toBe('1,5 kg')
    expect(cantidadPesable(2000)).toBe('2 kg')
  })
  it('banda LLEVANDO N', () => {
    expect(cantidadDeBanda('LLEVANDO 3')).toBe(3)
    expect(cantidadDeBanda('OFERTA')).toBeNull()
  })
  it('línea de fiambrería solo para pesables', () => {
    const p: ProductoCartel = { producto_id: 1, nombre: 'Jamón', cantidad_milesimas: 100, pesable: true, presentacion: null, codigo_barras: null, precio_normal_centavos: 1200000, importe_centavos: 120000 }
    expect(lineaFiambre(p)).toBe('$ 12.000 el kilo · 100 g = $ 1.200')
    expect(lineaFiambre({ ...p, pesable: false })).toBeNull()
  })
})
