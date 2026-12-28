// T-DIS-21 (RF-40, RF-92, RF-56): precio del producto con «Calcular desde el costo». El backend calcula; acá se prueba
// el encadenado (costo → impuestos → precio), la espera corta, las carreras y la fórmula del margen informativo.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import type { ClienteCostoImpuestos, LineaCosto, ResultadoCosto } from './costoImpuestos'
import {
  crearCalculoPrecio,
  gananciaCentavos,
  gananciaVisible,
  margenImplicitoPb,
  margenExacto,
  margenPedidoDe,
  actuaPisoDeCosto,
  propuestaDePrecio,
  textoMargenImplicito,
  textoMargenReal,
  textoPropuesta,
  unDecimalPb,
  type EntradaPrecio,
  type EstadoPrecio,
} from './precioProducto'

const BASE: EntradaPrecio = { tipo: 'NORMAL', costo: '2250', modo: 'FINAL', ivaPb: 2100, otros: '0', margen: '30', categoriaId: 1 }

function resultado(l: LineaCosto): ResultadoCosto {
  const iva = Math.round((l.netoCentavos * l.ivaPb) / 10000)
  return { netoCentavos: l.netoCentavos, ivaCentavos: iva, otrosImpuestosCentavos: 0, finalCentavos: l.netoCentavos + iva }
}

function armar() {
  const costoApi: ClienteCostoImpuestos = { calcular: vi.fn(async (ls: LineaCosto[]) => ls.map(resultado)) }
  const precioSugerido = vi.fn(async (costo: number, _c: number | null, pb?: number | null) => ({
    precioCentavos: costo + Math.round((costo * (pb ?? 0)) / 10000),
    margenPb: pb ?? 0,
    multiploCentavos: 0,
  }))
  const estados: EstadoPrecio[] = []
  const calculo = crearCalculoPrecio({ costoApi, productosApi: { precioSugerido } }, (e) => estados.push(e), 250)
  return { costoApi, precioSugerido, estados, calculo }
}

describe('margenImplicitoPb (RF-40): margen informativo sobre el costo, mitad lejos de cero, sin float', () => {
  it.each([
    [225000, 354000, 5733], // 129000 * 10000 / 225000 = 5733,33
    [100, 150, 5000],
    [3, 4, 3333], // 3333,33
    [3, 5, 6667], // 6666,67
    [8, 9, 1250], // 1250 justo
    [16, 17, 625],
    [7, 8, 1429], // 1428,57
    [1, 1, 0],
    [200, 150, -2500],
  ])('costo %i, precio %i → %i pb', (costo, precio, pb) => {
    expect(margenImplicitoPb(costo, precio)).toBe(pb)
  })
  it('mitad exacta redondea lejos de cero (también en negativo)', () => {
    // (precio-costo)*10000/costo = 0,5 → 1 ; -0,5 → -1
    expect(margenImplicitoPb(20000, 20001)).toBe(1) // 10000/20000 = 0,5
    expect(margenImplicitoPb(20000, 19999)).toBe(-1)
  })
  it('sin costo final positivo o sin precio no hay margen', () => {
    expect(margenImplicitoPb(null, 100)).toBeNull()
    expect(margenImplicitoPb(0, 100)).toBeNull()
    expect(margenImplicitoPb(100, null)).toBeNull()
  })
  it('importes grandes no pierden precisión', () => {
    expect(margenImplicitoPb(9_000_000_000_000, 9_000_000_000_001)).toBe(0)
    expect(margenImplicitoPb(3_333_333_333, 10_000_000_000)).toBe(20000)
  })
  it('texto del recuadro: «57,33», vacío si es negativo', () => {
    expect(textoMargenImplicito(5733)).toBe('57,33')
    expect(textoMargenImplicito(3000)).toBe('30')
    expect(textoMargenImplicito(-2500)).toBe('')
    expect(textoMargenImplicito(null)).toBe('')
  })
  it('ganancia = precio − costo final', () => {
    expect(gananciaCentavos(225000, 354000)).toBe(129000)
    expect(gananciaCentavos(null, 354000)).toBeNull()
    expect(gananciaCentavos(225000, null)).toBeNull()
  })
})

describe('crearCalculoPrecio', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('espera corta: tres cambios seguidos hacen un solo pedido, con el último', async () => {
    const { calculo, precioSugerido, estados } = armar()
    calculo.programar({ ...BASE, costo: '1' })
    calculo.programar({ ...BASE, costo: '22' })
    calculo.programar(BASE)
    expect(precioSugerido).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(250)
    expect(precioSugerido).toHaveBeenCalledTimes(1)
    expect(precioSugerido).toHaveBeenCalledWith(225000, 1, 3000)
    expect(estados.at(-1)).toEqual({ fase: 'listo', costoFinalCentavos: 225000, precioCentavos: 292500, desglose: null, sugerido: { precioCentavos: 292500, margenPb: 3000, multiploCentavos: 0 } })
  })

  it('«Ya incluidos»: el costo es el final y no se pide costo-con-impuestos', async () => {
    const { calculo, costoApi } = armar()
    calculo.programar(BASE)
    await calculo.terminar()
    expect(costoApi.calcular).not.toHaveBeenCalled()
  })

  it('encadena: + IVA 21 % pide el costo final y con ese final pide el precio con el margen', async () => {
    const { calculo, costoApi, precioSugerido, estados } = armar()
    calculo.programar({ ...BASE, modo: 'SUMAR', ivaPb: 2100, otros: '3', costo: '1000' })
    await calculo.terminar()
    expect(costoApi.calcular).toHaveBeenCalledWith([{ netoCentavos: 100000, ivaPb: 2100, otrosImpuestosPb: 300 }])
    expect(precioSugerido).toHaveBeenCalledWith(121000, 1, 3000)
    const f = estados.at(-1)
    expect(f).toMatchObject({ fase: 'listo', costoFinalCentavos: 121000, precioCentavos: 157300 })
  })

  it('margen vacío con categoría: el backend usa el de la categoría (margen_pb ausente)', async () => {
    const { calculo, precioSugerido } = armar()
    calculo.programar({ ...BASE, margen: '' })
    await calculo.terminar()
    expect(precioSugerido).toHaveBeenCalledWith(225000, 1, null)
  })

  it('sin categoría ni margen no hay precio, pero sí costo final', async () => {
    const { calculo, precioSugerido, estados } = armar()
    calculo.programar({ ...BASE, margen: '', categoriaId: null })
    await calculo.terminar()
    expect(precioSugerido).not.toHaveBeenCalled()
    expect(estados.at(-1)).toEqual({ fase: 'listo', costoFinalCentavos: 225000, precioCentavos: null, desglose: null })
  })

  it('costo vacío es válido: sin pedidos, sin avisos, sin costo final', async () => {
    const { calculo, costoApi, precioSugerido, estados } = armar()
    calculo.programar({ ...BASE, costo: '', modo: 'SUMAR' })
    await calculo.terminar()
    expect(costoApi.calcular).not.toHaveBeenCalled()
    expect(precioSugerido).not.toHaveBeenCalled()
    expect(estados.at(-1)).toEqual({ fase: 'listo', costoFinalCentavos: null, precioCentavos: null, desglose: null })
  })

  it('precio libre: no hay precio sugerido', async () => {
    const { calculo, precioSugerido } = armar()
    calculo.programar({ ...BASE, tipo: 'PRECIO_LIBRE' })
    await calculo.terminar()
    expect(precioSugerido).not.toHaveBeenCalled()
  })

  it('margen fuera de rango: error y sin pedido de precio', async () => {
    const { calculo, precioSugerido, estados } = armar()
    calculo.programar({ ...BASE, margen: '2000' })
    await calculo.terminar()
    expect(precioSugerido).not.toHaveBeenCalled()
    expect(estados.at(-1)).toMatchObject({ fase: 'error', mensaje: 'El margen va de 0 a 1000 %.' })
  })

  it('otros inválidos: error local, sin pedir', async () => {
    const { calculo, costoApi, estados } = armar()
    calculo.programar({ ...BASE, modo: 'SUMAR', otros: 'abc' })
    await calculo.terminar()
    expect(costoApi.calcular).not.toHaveBeenCalled()
    expect(estados.at(-1)).toMatchObject({ fase: 'error', mensaje: 'Los otros impuestos van de 0 a 100 %.' })
  })

  it('error de la API: queda como error', async () => {
    const { calculo, costoApi, estados } = armar()
    vi.mocked(costoApi.calcular).mockRejectedValueOnce(new ErrorApi('datos_invalidos', 'Línea 1: no va.', 400))
    calculo.programar({ ...BASE, modo: 'SUMAR' })
    await calculo.terminar()
    expect(estados.at(-1)).toMatchObject({ fase: 'error', mensaje: 'No va.' })
  })

  it('carrera: una respuesta vieja que llega tarde no pisa la nueva', async () => {
    const { calculo, precioSugerido, estados } = armar()
    let soltarVieja: (v: { precioCentavos: number; margenPb: number; multiploCentavos: number }) => void = () => {}
    precioSugerido.mockImplementationOnce(
      () => new Promise((res) => {
        soltarVieja = res
      }),
    )
    calculo.programar({ ...BASE, costo: '1000' })
    await vi.advanceTimersByTimeAsync(250) // sale el pedido viejo y queda colgado
    calculo.programar({ ...BASE, costo: '2000' })
    await vi.advanceTimersByTimeAsync(250) // sale el nuevo y responde
    soltarVieja({ precioCentavos: 999, margenPb: 3000, multiploCentavos: 0 })
    await vi.advanceTimersByTimeAsync(0)
    const listos = estados.filter((e) => e.fase === 'listo')
    expect(listos).toHaveLength(1)
    expect(listos[0]).toMatchObject({ costoFinalCentavos: 200000, precioCentavos: 260000 })
  })

  // T-NUE-106 (I4): la respuesta del costo a medio escribir llega entre dos teclas, antes de que salga el pedido nuevo.
  it.each(['FINAL', 'SUMAR'] as const)('carrera: programar otro cálculo descarta la respuesta del que está en vuelo (RF-40, %s)', async (modo) => {
    const { calculo, precioSugerido, estados } = armar()
    let soltarVieja: (v: { precioCentavos: number; margenPb: number; multiploCentavos: number }) => void = () => {}
    precioSugerido.mockImplementationOnce(
      () => new Promise((res) => {
        soltarVieja = res
      }),
    )
    calculo.programar({ ...BASE, modo, ivaPb: 0, costo: '20' })
    await vi.advanceTimersByTimeAsync(250) // sale el pedido de $20 y queda colgado
    calculo.programar({ ...BASE, modo, ivaPb: 0, costo: '2000' })
    soltarVieja({ precioCentavos: 2600, margenPb: 3000, multiploCentavos: 0 })
    await vi.advanceTimersByTimeAsync(0) // todavía no salió el de $2.000
    expect(estados.filter((e) => e.fase === 'listo')).toHaveLength(0)
    expect(await calculo.terminar()).toMatchObject({ fase: 'listo', costoFinalCentavos: 200000, precioCentavos: 260000 })
  })

  it('precio a mano con un cálculo en vuelo: no lo pisa (deja el costo final)', async () => {
    const { calculo, precioSugerido, estados } = armar()
    let soltar: (v: { precioCentavos: number; margenPb: number; multiploCentavos: number }) => void = () => {}
    precioSugerido.mockImplementationOnce(
      () => new Promise((res) => {
        soltar = res
      }),
    )
    calculo.programar(BASE)
    await vi.advanceTimersByTimeAsync(250)
    calculo.precioAMano()
    soltar({ precioCentavos: 292500, margenPb: 3000, multiploCentavos: 0 })
    await vi.advanceTimersByTimeAsync(0)
    expect(estados.at(-1)).toEqual({ fase: 'listo', costoFinalCentavos: 225000, precioCentavos: null, desglose: null })
  })

  it('precio a mano con el cálculo todavía en espera: tampoco lo pisa, ni pide el precio', async () => {
    const { calculo, precioSugerido, estados } = armar()
    calculo.programar(BASE)
    calculo.precioAMano()
    await vi.advanceTimersByTimeAsync(250)
    expect(precioSugerido).not.toHaveBeenCalled()
    expect(estados.at(-1)).toMatchObject({ fase: 'listo', costoFinalCentavos: 225000, precioCentavos: null })
  })

  it('un cambio nuevo después del precio a mano vuelve a calcular el precio', async () => {
    const { calculo, estados } = armar()
    calculo.precioAMano()
    calculo.programar({ ...BASE, margen: '50' })
    await calculo.terminar()
    expect(estados.at(-1)).toMatchObject({ precioCentavos: 337500 })
  })

  it('guardar con precio a mano e impuestos por sumar: se calcula solo el costo final y el precio no se pide ni cambia (RF-40)', async () => {
    const { calculo, precioSugerido, estados } = armar()
    calculo.precioAMano()
    calculo.programar({ ...BASE, modo: 'SUMAR', costo: '1000' }, { soloCosto: true })
    const f = await calculo.terminar()
    expect(precioSugerido).not.toHaveBeenCalled()
    expect(f).toMatchObject({ fase: 'listo', costoFinalCentavos: 121000, precioCentavos: null })
    expect(estados.every((e) => e.fase !== 'listo' || e.precioCentavos === null)).toBe(true)
  })

  it('terminar() dispara lo pendiente sin esperar la espera corta', async () => {
    const { calculo, estados } = armar()
    calculo.programar({ ...BASE, modo: 'SUMAR', costo: '1000' })
    const f = await calculo.terminar()
    expect(f).toMatchObject({ fase: 'listo', costoFinalCentavos: 121000 })
    expect(estados.some((e) => e.fase === 'calculando')).toBe(true)
  })

  it('cancelar() descarta lo pendiente', async () => {
    const { calculo, precioSugerido } = armar()
    calculo.programar(BASE)
    calculo.cancelar()
    await vi.advanceTimersByTimeAsync(500)
    expect(precioSugerido).not.toHaveBeenCalled()
  })
})

// T-NUE-100 (ADR 0110): el texto del redondeo cambia cuando actúa el piso del costo.
describe('actuaPisoDeCosto (RF-40)', () => {
  it('costo $110 sin margen con múltiplo $50: el más cercano ($100) quedaba bajo el costo', () => {
    expect(actuaPisoDeCosto(11_000, 15_000, 5_000, 11_000)).toBe(true)
  })
  it('costo $100 da $100, y un redondeo hacia arriba normal no es el piso', () => {
    expect(actuaPisoDeCosto(10_000, 10_000, 5_000, 10_000)).toBe(false)
    expect(actuaPisoDeCosto(13_000, 15_000, 5_000, 10_000)).toBe(false)
    expect(actuaPisoDeCosto(11_000, 11_000, 0, 11_000)).toBe(false)
  })
})

// Auditoría 2026-12-26, U-124, U-125 y U-126 (propuesta 0150, opción A). RF-40: en un producto ya guardado el costo no
// cambia el precio: lo propone. El recuadro «Margen» dice lo mismo que «Ganás … (31,6 %)».
describe('margen real y precio propuesto en un producto guardado (RF-40, propuesta 0150)', () => {
  it('unDecimalPb: un decimal, mitad lejos de cero', () => {
    expect(unDecimalPb(3160)).toBe('31,6')
    expect(unDecimalPb(3155)).toBe('31,6')
    expect(unDecimalPb(3154)).toBe('31,5')
    expect(unDecimalPb(5714)).toBe('57,1')
    expect(unDecimalPb(2500)).toBe('25')
    expect(unDecimalPb(0)).toBe('0')
    expect(unDecimalPb(-3000)).toBe('-30')
  })
  it('textoMargenReal: lo que se gana de verdad; vacío si no hay o no se puede escribir en el recuadro', () => {
    // $110 con costo $70: 57,1 %. Con el costo a medio tipear ($7) daría 1471,4 %: pasa el tope y queda vacío, sin error.
    expect(textoMargenReal(margenImplicitoPb(7_000, 11_000))).toBe('57,1')
    expect(textoMargenReal(margenImplicitoPb(700, 11_000))).toBe('')
    expect(textoMargenReal(margenImplicitoPb(12_000, 15_000))).toBe('25')
    expect(textoMargenReal(100_000)).toBe('1000')
    expect(textoMargenReal(100_001)).toBe('')
    expect(textoMargenReal(-1)).toBe('')
    expect(textoMargenReal(null)).toBe('')
  })
  it('margenPedidoDe: el margen del recuadro si se puede usar; si no, vacío (va el de la categoría)', () => {
    expect(margenPedidoDe('50')).toBe('50')
    expect(margenPedidoDe(' 31,6 ')).toBe('31,6')
    expect(margenPedidoDe('')).toBe('')
    expect(margenPedidoDe('2000')).toBe('')
    expect(margenPedidoDe('abc')).toBe('')
    expect(margenPedidoDe('-5')).toBe('')
  })
  it('margenExacto: el margen que el producto tenía no pierde precisión por mostrarse con un decimal', () => {
    // $110 con costo $70 es 57,14 %: el recuadro dice «57,1», pero con 57,1 % el mismo costo daría $109,97.
    expect(margenExacto('57,1', 5714)).toBe('57,14')
    expect(margenExacto('50', 5000)).toBe('50')
    // Si el recuadro no es el margen real (lo escribió la persona o es el de la categoría), vale lo que dice.
    expect(margenExacto('30', 5714)).toBe('30')
    expect(margenExacto('30', null)).toBe('30')
    expect(margenExacto('', 5714)).toBe('')
    expect(margenExacto('abc', null)).toBe('')
  })
  it('propuestaDePrecio: nada si no hay precio calculado o es el que ya tiene; lleva lo que se ganaría de verdad', () => {
    const sugerido = { precioCentavos: 18_000, margenPb: 5000, multiploCentavos: 0 }
    expect(propuestaDePrecio(sugerido, 15_000, 12_000, false)).toStrictEqual({ precioCentavos: 18_000, margenPb: 5000, realPb: 5000, deCategoria: false })
    expect(propuestaDePrecio(sugerido, null, null, true)).toStrictEqual({ precioCentavos: 18_000, margenPb: 5000, realPb: null, deCategoria: true })
    expect(propuestaDePrecio(sugerido, 18_000, 12_000, false)).toBeNull()
    expect(propuestaDePrecio(undefined, 15_000, 12_000, false)).toBeNull()
    // Con redondeo a $50: costo $120 y 50 % da $180, que sube a $200; de verdad se gana 66,7 %.
    expect(propuestaDePrecio({ precioCentavos: 20_000, margenPb: 5000, multiploCentavos: 5_000 }, 15_000, 12_000, false)).toStrictEqual({ precioCentavos: 20_000, margenPb: 5000, realPb: 6667, deCategoria: false })
  })
  it('textoPropuesta: con el margen que tenía, o con el de la categoría', () => {
    const p = (precioCentavos: number, margenPb: number, realPb: number | null, deCategoria = false) => ({ precioCentavos, margenPb, realPb, deCategoria })
    expect(textoPropuesta(p(18_000, 5000, 5000), 'Almacén')).toBe('Para seguir ganando 50 % daría $180.')
    expect(textoPropuesta(p(9_100, 3000, 3000, true), 'Almacén')).toBe('Con 30 % de margen (Almacén) daría $91.')
    expect(textoPropuesta(p(9_100, 3000, 3000, true), '')).toBe('Con 30 % de margen daría $91.')
    expect(textoPropuesta(p(15_790, 3158, 3158), '')).toBe('Para seguir ganando 31,6 % daría $157,90.')
    expect(textoPropuesta(p(11_000, 5714, 5714), '')).toBe('Para seguir ganando 57,1 % daría $110.')
    // Que la categoría del producto tenga el mismo margen no cambia cómo se dice: depende de dónde salió el margen.
    expect(textoPropuesta(p(18_000, 3000, 3000), 'Almacén')).toBe('Para seguir ganando 30 % daría $180.')
  })
  it('textoPropuesta: si el redondeo cambia lo que se gana, lo dice (el margen pedido no es el que queda)', () => {
    const p = (precioCentavos: number, margenPb: number, realPb: number | null, deCategoria = false) => ({ precioCentavos, margenPb, realPb, deCategoria })
    expect(textoPropuesta(p(20_000, 5000, 6667), '')).toBe('Para seguir ganando 50 % daría $200. Con el redondeo ganás 66,7 %.')
    expect(textoPropuesta(p(15_000, 5000, 3636), '')).toBe('Para seguir ganando 50 % daría $150. Con el redondeo ganás 36,4 %.')
    expect(textoPropuesta(p(15_000, 3000, 5000, true), 'Almacén')).toBe('Con 30 % de margen (Almacén) daría $150. Con el redondeo ganás 50 %.')
    // Sin costo final a mano no se inventa nada.
    expect(textoPropuesta(p(20_000, 5000, null), '')).toBe('Para seguir ganando 50 % daría $200.')
  })
})

// U-152: una ganancia negativa se lee como pérdida, sin signo.
describe('gananciaVisible (U-152)', () => {
  it('separa el verbo del importe', () => {
    expect(gananciaVisible(-5_000)).toEqual({ verbo: 'Perdés', importe: '$50' })
    expect(gananciaVisible(125_050)).toEqual({ verbo: 'Ganás', importe: '$1.250,50' })
    expect(gananciaVisible(0)).toEqual({ verbo: 'Ganás', importe: '$0' })
  })
})
