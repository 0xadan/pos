// C-Venta: el pie del pesable muestra $/kg y, en fiambrería, el precio cada 100 g. RF-63 RNF-12 CP-40 HU-02. Centavos enteros, sin float.
// Contrato esperado en frontend/src/lib/precioPanel.ts:
//   piePrecio(p: Pick<ProductoPanel,'tipo'|'precioKgCentavos'|'precioVentaCentavos'>): string
import { describe, expect, it } from 'vitest'
import type { ProductoPanel } from './panel'
import { piePrecio } from './precioPanel'

type P = Pick<ProductoPanel, 'tipo' | 'precioKgCentavos' | 'precioVentaCentavos'>
const pesable = (kg: number | null): P => ({ tipo: 'PESABLE', precioKgCentavos: kg, precioVentaCentavos: null })

describe('piePrecio (pie del botón de producto)', () => {
  it('Fiambrería: Jamón cocido $12.000 el kilo', () => {
    expect(piePrecio(pesable(1_200_000))).toBe('$12.000 el kilo')
  })

  it('Queso cremoso $9.800 el kilo; Salame milán $15.500 el kilo', () => {
    expect(piePrecio(pesable(980_000))).toBe('$9.800 el kilo')
    expect(piePrecio(pesable(1_550_000))).toBe('$15.500 el kilo')
  })

  it('Verdulería: $2.500 el kilo', () => {
    expect(piePrecio(pesable(250_000))).toBe('$2.500 el kilo')
  })

  it('centavos del $/kg tal cual, sin $/100 g', () => {
    expect(piePrecio(pesable(1_234_565))).toBe('$12.345,65 el kilo')
    expect(piePrecio(pesable(1_234_564))).toBe('$12.345,64 el kilo')
    expect(piePrecio(pesable(1))).toBe('$0,01 el kilo')
  })

  it('fiambrería: precio cada 100 g (RF-63)', () => {
    expect(piePrecio({ ...pesable(1_490_000), rubroNombre: 'Fiambrería' })).toBe('$1.490 los 100 g')
    expect(piePrecio({ ...pesable(250_000), rubroNombre: 'Verdulería' })).toBe('$2.500 el kilo')
  })

  it('pesable sin precio por kilo (null o 0) → «Sin precio por kilo»', () => {
    expect(piePrecio(pesable(null))).toBe('Sin precio por kilo')
    expect(piePrecio(pesable(0))).toBe('Sin precio por kilo')
  })

  it('precio libre → «Importe libre»', () => {
    expect(piePrecio({ tipo: 'PRECIO_LIBRE', precioKgCentavos: null, precioVentaCentavos: 0 })).toBe('Importe libre')
  })

  it('producto común → su precio; sin precio → vacío', () => {
    expect(piePrecio({ tipo: 'NORMAL', precioKgCentavos: null, precioVentaCentavos: 100_000 })).toBe('$1.000')
    expect(piePrecio({ tipo: 'NORMAL', precioKgCentavos: null, precioVentaCentavos: 110_050 })).toBe('$1.100,50')
    expect(piePrecio({ tipo: 'NORMAL', precioKgCentavos: null, precioVentaCentavos: null })).toBe('')
  })
})
