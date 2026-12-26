// T-DIS-21 (RF-40, RF-92, RF-56): precio del producto con «Calcular desde el costo». El backend calcula; acá se prueba
// el encadenado (costo → impuestos → precio), la espera corta, las carreras y la fórmula del margen informativo.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import type { ClienteCostoImpuestos, LineaCosto, ResultadoCosto } from './costoImpuestos'
import {
  crearCalculoPrecio,
  gananciaCentavos,
  margenImplicitoPb,
  actuaPisoDeCosto,
  textoMargenImplicito,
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
