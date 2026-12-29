// Alertas de costo (HU-20, HU-12, RF-72; plan T-PC5-09, tandas 3 y 4). Textos puros: la pantalla no calcula
// porcentajes («Subió 15%» sale de variacion_pb) y los importes salen de formatearPantalla.
//
// Contrato que asumen estas pruebas (frontend/src/lib/costoVista.ts):
//   alertaVisible(rev): boolean                              // (alertaCosto || margenBajo) y costo nuevo > 0
//   detalleAlerta(rev, pesable): string                      // «Costo $1.150 · antes $1.000 · Precio $1.300 · Sugerido $1.500»
//   textoPreciosVistaPrevia(rev, pesable): string | null     // «Precio $1.300 · Sugerido $1.500»
//   alertasDesdeRevisiones(revs: (RevisionCosto | null)[]): { alertas: RevisionCosto[]; noDisponibles: boolean }
import { describe, expect, it } from 'vitest'
import { mapearRevision, type RevisionCosto } from './comprasApi'
import { textoVariacion } from './boletaVista'
import fixture from './fixtures/boletaLectura.json'
import { alertaVisible, avisoCostoCompra, hayPrecioParaRevisar, alertasDesdeRevisiones, margenConPrecio, sugeridoSube, textoPrecioSugerido } from './costoVista'

const rev = (o: Partial<RevisionCosto> = {}): RevisionCosto => ({
  productoId: 13, costoAnteriorCentavos: 100000, costoNuevoCentavos: 115000, subaPb: 1500, variacionPb: 1500, variacionGrande: true,
  factorSospechoso: false, alertaCosto: true, margenActualPb: 1500, margenObjetivoPb: 3000, margenBajo: false,
  precioVigenteCentavos: 130000, precioSugeridoCentavos: 150000, ...o,
})

describe('alertaVisible', () => {
  it('es visible con alerta de costo, con margen bajo o con las dos', () => {
    expect(alertaVisible(rev())).toBe(true)
    expect(alertaVisible(rev({ alertaCosto: false, margenBajo: true }))).toBe(true)
    expect(alertaVisible(rev({ margenBajo: true }))).toBe(true)
  })
  it('sin alerta ni margen bajo no se ve', () => {
    expect(alertaVisible(rev({ alertaCosto: false, margenBajo: false }))).toBe(false)
  })
  it('con costo nuevo 0 no se ve, aunque diga alerta', () => {
    expect(alertaVisible(rev({ costoNuevoCentavos: 0 }))).toBe(false)
    expect(alertaVisible(rev({ costoNuevoCentavos: 0, alertaCosto: false, margenBajo: true }))).toBe(false)
  })
})

describe('textos de la alerta', () => {
  it('HU-20: con el fixture 100000→115000 la insignia dice «Subió 15%»', () => {
    const r = mapearRevision(fixture.lectura.lineas[2].revision)
    expect(r.costoAnteriorCentavos).toBe(100000)
    expect(r.costoNuevoCentavos).toBe(115000)
    expect(textoVariacion(r.variacionPb)).toBe('Subió 15 %')
  })
})

describe('alertasDesdeRevisiones (AdD 2: un 200 de repetición no trae las alertas)', () => {
  it('con todas las revisiones al día arma las tarjetas de las que se ven', () => {
    const buena = rev({ productoId: 1, alertaCosto: false, margenBajo: false })
    const r = alertasDesdeRevisiones([buena, rev({ productoId: 2 }), rev({ productoId: 3, alertaCosto: false, margenBajo: true })])
    expect(r.noDisponibles).toBe(false)
    expect(r.alertas.map((a) => a.productoId)).toEqual([2, 3])
  })
  it('con una revisión que falta avisa que no están disponibles y no arma tarjetas sueltas', () => {
    const r = alertasDesdeRevisiones([rev({ productoId: 2 }), null])
    expect(r.noDisponibles).toBe(true)
    expect(r.alertas).toEqual([])
  })
  it('sin líneas no hay nada que mostrar ni aviso', () => {
    expect(alertasDesdeRevisiones([])).toEqual({ alertas: [], noDisponibles: false })
  })
})

// I7 (HU-20, RF-72): el sugerido sale del margen de la categoría; si no supera el precio de hoy, no es una suba.
describe('sugerido contra el precio de hoy', () => {
  const coca = (hoy: number | null, o: Partial<RevisionCosto> = {}) =>
    rev({ costoAnteriorCentavos: 150000, costoNuevoCentavos: 180000, precioVigenteCentavos: hoy, precioSugeridoCentavos: 235000, ...o })
  it('sugeridoSube: solo si supera el precio de hoy, o si no hay precio de hoy', () => {
    expect(sugeridoSube(coca(220000))).toBe(true)
    expect(sugeridoSube(coca(null))).toBe(true)
    expect(sugeridoSube(coca(235000))).toBe(false)
    expect(sugeridoSube(coca(250000))).toBe(false)
    expect(sugeridoSube(coca(250000, { precioSugeridoCentavos: null }))).toBe(false)
  })
  it('una suba dice el precio sugerido', () => {
    expect(textoPrecioSugerido(coca(220000), false)).toBe('Para mantener tu margen, el precio sugerido es $2.350 (hoy $2.200).')
    expect(textoPrecioSugerido(coca(220000), true)).toBe('Para mantener tu margen, el precio sugerido es $2.350 el kilo (hoy $2.200 el kilo).')
  })
  it('si el sugerido no supera el de hoy, no propone bajar', () => {
    expect(textoPrecioSugerido(coca(250000), false)).toBe('Tu precio de hoy ya cubre el margen de la categoría.')
    expect(textoPrecioSugerido(coca(235000), false)).toBe('Tu precio de hoy ya cubre el margen de la categoría.')
  })
  it('con margen bajo por el redondeo no dice que lo cubre', () => {
    expect(textoPrecioSugerido(coca(235000, { margenBajo: true }), false)).toBe('')
  })
  it('sin precio de hoy o sin sugerido no dice nada', () => {
    expect(textoPrecioSugerido(coca(null), false)).toBe('')
    expect(textoPrecioSugerido(coca(250000, { precioSugeridoCentavos: null }), false)).toBe('')
  })
})

// U-057 ($): la compra guardada proponía $150 para un producto que ya vale $150.
describe('hayPrecioParaRevisar (U-057)', () => {
  it('con el sugerido igual al precio de hoy no hay nada para revisar', () => {
    expect(hayPrecioParaRevisar(rev({ precioVigenteCentavos: 15000, precioSugeridoCentavos: 15000, margenBajo: false }))).toBe(false)
  })
  it('con margen bajo se muestra igual (ADR 0057)', () => {
    expect(hayPrecioParaRevisar(rev({ precioVigenteCentavos: 15000, precioSugeridoCentavos: 15000, margenBajo: true }))).toBe(true)
  })
  it.each([
    [15000, 15001],
    [15000, 14999],
    [null, 15000],
    [15000, null],
    [null, null],
  ])('hoy %s, sugerido %s: se muestra', (hoy, sugerido) => {
    expect(hayPrecioParaRevisar(rev({ precioVigenteCentavos: hoy, precioSugeridoCentavos: sugerido, margenBajo: false }))).toBe(true)
  })
})

// RF-72 (M8): la columna «Margen» de «Precios para revisar» muestra el que deja el precio escrito.
describe('margenConPrecio', () => {
  const r = rev({ costoNuevoCentavos: 150_000, margenObjetivoPb: 3000, precioSugeridoCentavos: 195_000 })
  it.each([
    [195_000, 3000],
    [90_000, -4000], // $900 con costo $1.500: pierde
    [150_000, 0],
    [300_000, 10_000],
    [null, null], // vacío o mal escrito
    [0, null],
  ])('con %s da %s', (precio, margen) => {
    expect(margenConPrecio(r, precio)).toBe(margen)
  })
  it('con el sugerido redondeado a $50, el que deja de verdad y no el objetivo', () => {
    expect(margenConPrecio(rev({ costoNuevoCentavos: 10_000, margenObjetivoPb: 3000, precioSugeridoCentavos: 15_000 }), 15_000)).toBe(5000)
  })
  it('sin sugerido, el del precio escrito', () => {
    expect(margenConPrecio(rev({ costoNuevoCentavos: 150_000, precioSugeridoCentavos: null }), 180_000)).toBe(2000)
  })
})

// 0161 punto 18 (U-019): la franja dice solo lo que el renglón no dice (no repite «subió 15 % (de … a …)»).
describe('avisoCostoCompra', () => {
  const lineas = [{ productoId: 13, descripcion: 'Fanta 1,5 L' }]
  const fanta = rev({ costoAnteriorCentavos: 172000, costoNuevoCentavos: 198000, precioVigenteCentavos: 290000, precioSugeridoCentavos: 335000 })
  it('el nombre y el precio sugerido, con los importes exactos', () => {
    expect(avisoCostoCompra(lineas, { 13: fanta }, [])).toEqual({
      productoId: 13,
      titulo: 'Fanta 1,5 L',
      texto: 'Para mantener tu margen, el precio sugerido es $3.350 (hoy $2.900).',
    })
  })
  it('en los pesables, con /kg', () => {
    expect(avisoCostoCompra([{ ...lineas[0], pesable: true }], { 13: fanta }, [])?.texto).toBe('Para mantener tu margen, el precio sugerido es $3.350 el kilo (hoy $2.900 el kilo).')
  })
  it('visto, sin revisión o sin nada que decir del precio: no hay franja', () => {
    expect(avisoCostoCompra(lineas, { 13: fanta }, [13])).toBeNull()
    expect(avisoCostoCompra(lineas, {}, [])).toBeNull()
    expect(avisoCostoCompra(lineas, { 13: rev({ precioSugeridoCentavos: null }) }, [])).toBeNull()
  })
})
