// T-DIS-05 tanda 2: textos de la línea del ticket como el diseño (RF-60).
import { describe, expect, it, vi } from 'vitest'
import { cantidadVisible, controlesLinea, detalleLinea, esAjusteOferta, nombreDeLinea, ordenarTicket, pasoDeRenglon, puedeSumar } from './lineaTicket'
import { mapearVenta, type ItemTicket } from './ticket'
import fixtureTicketOferta from './fixtures/ticketOferta.json'

const base = { tipo: 'PRODUCTO', cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 110_000, productoId: 7 } as const

describe('lineaTicket', () => {
  it('cantidad: siempre el número, sin «×»; pesables en kilos con 3 decimales', () => {
    expect(cantidadVisible(base)).toBe('1')
    expect(cantidadVisible({ ...base, cantidadMilesimas: 3000 })).toBe('3')
    expect(cantidadVisible({ ...base, tipo: 'PESABLE', cantidadMilesimas: 250 })).toBe('0,250')
    expect(cantidadVisible({ ...base, tipo: 'PESABLE', cantidadMilesimas: 1500 })).toBe('1,500')
  })
  it('detalle: solo cuando aporta', () => {
    expect(detalleLinea(base)).toBe('')
    expect(detalleLinea({ ...base, cantidadMilesimas: 3000 })).toBe('$1.100 c/u')
    expect(detalleLinea({ ...base, unidadesPorPack: 6, precioUnitarioCentavos: 400_000 })).toBe('Pack de 6')
    expect(detalleLinea({ ...base, tipo: 'GENERICO', productoId: null })).toBe('Importe libre')
    expect(detalleLinea({ ...base, tipo: 'PESABLE', cantidadMilesimas: 250, precioUnitarioCentavos: 1_200_000 })).toBe('0,250 kg × $12.000 el kilo')
  })
  it('+ solo en productos comunes y packs', () => {
    expect(puedeSumar(base)).toBe(true)
    expect(puedeSumar({ ...base, unidadesPorPack: 6 })).toBe(true)
    for (const tipo of ['PESABLE', 'GENERICO', 'AJUSTE', 'SENA', 'ENVASE'] as const) expect(puedeSumar({ ...base, tipo })).toBe(false)
  })
  // T-DIS-07 tanda 2, D5, RF-60, RN-15: común y pack con «− cantidad +»; el resto con «Quitar».
  it('controles del renglón elegido: pasos en común y pack, quitar en el resto (D5)', () => {
    expect(controlesLinea(base)).toBe('pasos')
    expect(controlesLinea({ ...base, unidadesPorPack: 6, precioUnitarioCentavos: 400_000 })).toBe('pasos')
    for (const tipo of ['PESABLE', 'AJUSTE', 'SENA', 'ENVASE'] as const) expect(controlesLinea({ ...base, tipo }), tipo).toBe('quitar')
    expect(controlesLinea({ ...base, tipo: 'GENERICO', productoId: null })).toBe('quitar')
    expect(controlesLinea({ ...base, productoId: null })).toBe('quitar')
  })
})

// RF-84 RN-25 CP-26 CP-59 @PC-5 HU-11 (T-PC5-01, tanda 3 y AD-7/AD-8 de la Parada 1): el ajuste de una oferta va pegado
// debajo de su línea, no se quita a mano y el ajuste anulado (cantidad 0) no se dibuja.
function it_(id: number, extra: Partial<ItemTicket> = {}): ItemTicket {
  return { id, productoId: id, tipo: 'PRODUCTO', descripcion: `ítem ${id}`, cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 100_000, importeCentavos: 100_000, ...extra }
}
const ajusteOferta = (id: number, de: number, ofertaId = 9): ItemTicket =>
  it_(id, { tipo: 'AJUSTE', productoId: null, itemAjustadoId: de, ofertaId, importeCentavos: -30_000, precioUnitarioCentavos: -30_000 })
const ajusteCajero = (id: number, de: number): ItemTicket =>
  it_(id, { tipo: 'AJUSTE', productoId: null, itemAjustadoId: de, ofertaId: null, importeCentavos: -10_000, precioUnitarioCentavos: -10_000 })
const ids = (xs: ItemTicket[]): number[] => xs.map((x) => x.id)

describe('esAjusteOferta (RF-84)', () => {
  it('solo es de oferta el AJUSTE con ofertaId', () => {
    expect(esAjusteOferta(ajusteOferta(2, 1))).toBe(true)
    expect(esAjusteOferta(ajusteCajero(2, 1))).toBe(false)
    expect(esAjusteOferta(it_(1, { ofertaId: 9 }))).toBe(false) // la línea con oferta no es un ajuste
    expect(esAjusteOferta(it_(1))).toBe(false)
  })
})

describe('ordenarTicket (RF-84, AD-7)', () => {
  // CP-26: el ajuste sube debajo de su línea aunque haya filas en el medio
  it('sube el ajuste de oferta debajo de su línea aunque haya filas en el medio', () => {
    const items = [it_(1), it_(3), it_(4), ajusteOferta(5, 1)]
    expect(ids(ordenarTicket(items))).toEqual([1, 5, 3, 4])
  })
  it('sin ajustes de oferta conserva el orden y no muta la entrada', () => {
    const items = [it_(1), it_(2), it_(3)]
    const copia = ids(items)
    expect(ids(ordenarTicket(items))).toEqual([1, 2, 3])
    expect(ids(items)).toEqual(copia)
  })
  // RF-27: los ajustes del cajero no se mueven
  it('no mueve los ajustes del cajero', () => {
    const items = [it_(1), it_(2), ajusteCajero(3, 1), ajusteOferta(4, 2)]
    expect(ids(ordenarTicket(items))).toEqual([1, 2, 4, 3])
  })
  it('dos ofertas: cada ajuste queda bajo su propia línea', () => {
    const items = [it_(1), it_(2), it_(3), ajusteOferta(4, 2, 10), ajusteOferta(5, 1, 9)]
    expect(ids(ordenarTicket(items))).toEqual([1, 5, 2, 4, 3])
  })
  // AD-7: el ajuste de oferta ya no es el último de la lista, pero tampoco el «último agregado» (RF-68)
  it('un ajuste de oferta cuya línea no está queda al final sin perderse', () => {
    expect(ids(ordenarTicket([it_(1), ajusteOferta(2, 99)]))).toEqual([1, 2])
  })
  // AD-8: el ajuste anulado (cantidad 0) no se dibuja
  it('descarta los ajustes con cantidad 0 (fixture del backend con un ajuste anulado)', () => {
    const venta = mapearVenta(fixtureTicketOferta.venta as unknown as Parameters<typeof mapearVenta>[0])
    expect(venta.items.map((i) => i.id)).toContain(4) // el mapeo conserva lo que manda la API
    const dibujados = ordenarTicket(venta.items)
    expect(ids(dibujados)).toEqual([1, 2, 3])
    expect(dibujados.some((i) => i.cantidadMilesimas === 0)).toBe(false)
  })
})

describe('ordenarTicket: una oferta por cantidad en varias líneas (CP-100)', () => {
  const junto = (id: number, de: number, extra: Partial<ItemTicket> = {}): ItemTicket => ({ ...ajusteOferta(id, de), ofertaTipo: 'CANTIDAD', descripcion: 'Oferta: 2 Pepsi', ...extra })
  it('junta las líneas y muestra el descuento una vez, sumado', () => {
    const orden = ordenarTicket([it_(1), it_(2), it_(3), junto(4, 1, { ofertaVeces: 2 }), junto(5, 3, { ofertaVeces: 2 })])
    expect(ids(orden)).toEqual([1, 3, 4, 2])
    expect(orden[2]).toMatchObject({ descripcion: 'Oferta: 2 Pepsi (2 veces)', importeCentavos: -60_000 })
  })
  it('una sola vez no lo dice', () => {
    expect(ordenarTicket([it_(1), junto(2, 1, { ofertaVeces: 1 })])[1].descripcion).toBe('Oferta: 2 Pepsi')
  })
  it('una oferta de precio sigue debajo de cada línea', () => {
    expect(ids(ordenarTicket([it_(1), it_(2), junto(3, 1, { ofertaTipo: 'PRECIO' }), junto(4, 2, { ofertaTipo: 'PRECIO' })]))).toEqual([1, 3, 2, 4])
  })
})

describe('ordenarTicket: AD-8 solo para el AJUSTE anulado', () => {
  it('un ítem que no es AJUSTE con cantidad 0 se sigue dibujando', () => {
    expect(ids(ordenarTicket([it_(1, { cantidadMilesimas: 0 }), it_(2, { tipo: 'AJUSTE', cantidadMilesimas: 0, productoId: null })]))).toEqual([1])
  })
})

describe('controlesLinea de un ajuste de oferta (CP-59)', () => {
  // CP-59: sin ✕ ni «Quitar»: el descuento se quita solo al sacar el producto que lo da
  it('da «ninguno» para el ajuste de oferta y deja «quitar» para el del cajero', () => {
    expect(controlesLinea(ajusteOferta(2, 1))).toBe('ninguno')
    expect(controlesLinea(ajusteCajero(2, 1))).toBe('quitar')
    expect(controlesLinea(it_(1, { ofertaId: 9 }))).toBe('pasos') // la línea con oferta sigue con «− cantidad +»
  })
})

// Auditoría 2026-12-26, U-041 y U-036: el descuento del cajero decía «1 Descuento AJUSTE», igual para un producto que
// para todo el ticket. Ahora dice a qué se le hizo, sin el «1» ni la palabra del sistema.
describe('nombreDeLinea de un descuento o recargo del cajero', () => {
  const leche = it_(1, { descripcion: 'Leche La Serenísima 1 L' })
  it('a un producto dice a cuál', () => {
    const d = it_(2, { tipo: 'AJUSTE', productoId: null, descripcion: 'Descuento', itemAjustadoId: 1, importeCentavos: -50000 })
    expect(nombreDeLinea(d, [leche, d])).toBe('Descuento en Leche La Serenísima 1 L')
    const r = it_(3, { tipo: 'AJUSTE', productoId: null, descripcion: 'Recargo', itemAjustadoId: 1, importeCentavos: 50000 })
    expect(nombreDeLinea(r, [leche, r])).toBe('Recargo en Leche La Serenísima 1 L')
  })
  it('a todo el ticket dice «al ticket»', () => {
    const d = it_(2, { tipo: 'AJUSTE', productoId: null, descripcion: 'Descuento', itemAjustadoId: null })
    expect(nombreDeLinea(d, [leche, d])).toBe('Descuento al ticket')
    const r = it_(3, { tipo: 'AJUSTE', productoId: null, descripcion: 'Recargo' })
    expect(nombreDeLinea(r, [leche, r])).toBe('Recargo al ticket')
  })
  it('si el producto ya no está en la lista, queda la palabra sola', () => {
    const d = it_(2, { tipo: 'AJUSTE', productoId: null, descripcion: 'Descuento', itemAjustadoId: 99 })
    expect(nombreDeLinea(d, [leche, d])).toBe('Descuento')
  })
  it('lo demás queda como viene: productos, ofertas y el recargo de cuotas', () => {
    expect(nombreDeLinea(leche, [leche])).toBe('Leche La Serenísima 1 L')
    const cuotas = it_(4, { tipo: 'AJUSTE', productoId: null, descripcion: 'Recargo tarjeta 3 cuotas' })
    expect(nombreDeLinea(cuotas, [leche, cuotas])).toBe('Recargo tarjeta 3 cuotas')
    const oferta = ajusteOferta(5, 1)
    expect(nombreDeLinea(oferta, [leche, oferta])).toBe(oferta.descripcion)
  })
  it('un ajuste no lleva cantidad', () => {
    expect(cantidadVisible(it_(2, { tipo: 'AJUSTE', productoId: null, cantidadMilesimas: 1000 }))).toBe('')
    expect(cantidadVisible(it_(1, { cantidadMilesimas: 3000 }))).toBe('3')
  })
})

// Auditoría 2026-12-26: `+` y `-` donde no hay botones suenan a error, como las demás teclas que no aplican.
describe('pasoDeRenglon', () => {
  const items = [
    { id: 1, tipo: 'PRODUCTO', cantidadMilesimas: 1000 },
    { id: 2, tipo: 'GENERICO', cantidadMilesimas: 1000 },
    { id: 3, tipo: 'AJUSTE', cantidadMilesimas: 1000 },
  ] as never[]
  it.each<[number | null, string]>([
    [2, 'generico'],
    [3, 'ajuste'],
    [null, 'ticket vacío o sin elegido'],
  ])('%s (%s): error y no hace nada', (id) => {
    const paso = vi.fn()
    const error = vi.fn()
    pasoDeRenglon(items, id, paso, error)
    expect(paso).not.toHaveBeenCalled()
    expect(error).toHaveBeenCalledTimes(1)
  })
  it('un producto suma sin sonido', () => {
    const paso = vi.fn()
    const error = vi.fn()
    pasoDeRenglon(items, 1, paso, error)
    expect(paso).toHaveBeenCalledWith(1)
    expect(error).not.toHaveBeenCalled()
  })
})
