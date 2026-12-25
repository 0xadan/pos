// RF-20, RF-81, RN-23, RN-02, ADR 0114: vista previa y resumen de las facturas de cobros del Cierre Z.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import {
  avisosTope,
  crearSeguidorAlCierre,
  hayQueInformar,
  idsQueSeFacturanAlCierre,
  motivosARevisar,
  textoFacturasPedidas,
  textoSinFacturar,
  vistaCierreCobros,
} from './cierreCobros'

const grupo = (cantidad: number, monto: number, cobros: Array<{ id: number }> = []) => ({
  ids: cobros.map((c) => c.id),
  cantidad,
  monto_centavos: monto,
  cuentas: cantidad === 0 ? [] : [{ cuenta_cobro_id: 1, cuenta_nombre: 'MP', cantidad, monto_centavos: monto, cobros }],
})
const cobro = (id: number, monto: number, extra: object = {}) => ({ id, monto_centavos: monto, nombre_pagador: 'Juan P.', ...extra })
const respuesta = {
  se_facturan: grupo(2, 470_000, [cobro(1, 350_000), cobro(2, 120_000)]),
  a_revisar: grupo(3, 130_000, [cobro(3, 80_000, { motivo_a_revisar: 'devuelto', monto_devuelto_centavos: 100 }), cobro(4, 20_000, { motivo_a_revisar: 'pago_anotado' })]),
  sin_facturar: grupo(0, 0),
  ya_pedidas: grupo(0, 0),
  tope: [
    { cuit: '1', razon_social: 'Almacén', nivel_ahora: 'amarilla', nivel_despues: 'superado' },
    { cuit: '2', razon_social: 'Verdulería', nivel_ahora: 'normal', nivel_despues: 'normal' },
  ],
}
const api = (r: unknown): Api => ({ pedir: async () => r }) as unknown as Api

describe('cierreCobros', () => {
  it('lee la vista previa sin quedarse con quién pagó', async () => {
    const v = await vistaCierreCobros(api(respuesta))
    expect(v.seFacturan.montoCentavos).toBe(470_000)
    expect(JSON.stringify(v)).not.toContain('Juan')
    expect(hayQueInformar(v)).toBe(true)
    expect(await idsQueSeFacturanAlCierre(api(respuesta))).toEqual([1, 2])
    expect(await idsQueSeFacturanAlCierre(api({}))).toEqual([])
  })

  it('los ids son todos los del grupo, aunque la lista venga cortada (cobros_vistos, ADR 0114)', async () => {
    const r = { ...respuesta, se_facturan: { ...respuesta.se_facturan, ids: [1, 2, 201] } }
    expect(await idsQueSeFacturanAlCierre(api(r))).toEqual([1, 2, 201])
  })

  it('agrupa lo que queda para revisar por motivo, con lo que no vino listado', async () => {
    const v = await vistaCierreCobros(api(respuesta))
    expect(motivosARevisar(v.aRevisar)).toEqual([
      { texto: 'Tiene plata devuelta', cantidad: 1, montoCentavos: 80_000 },
      { texto: 'Puede ser un pago que ya anotaste', cantidad: 1, montoCentavos: 20_000 },
      { texto: 'Otros', cantidad: 1, montoCentavos: 30_000 },
    ])
  })

  it('tope, sin facturar y nada que informar', async () => {
    const v = await vistaCierreCobros(api(respuesta))
    expect(avisosTope(v)).toEqual(['Con estas facturas, Almacén pasa el tope del Monotributo.'])
    expect(textoSinFacturar({ cuentaNombre: 'MP', motivo: 'cuenta_apagada' })).toBe('MP: tiene «Facturarlos solos» apagada')
    expect(textoSinFacturar({ cuentaNombre: 'MP', motivo: 'antes_de_activar' })).toBe('MP: entraron antes de prender «Facturarlos solos»')
    const vacia = { se_facturan: grupo(0, 0), a_revisar: grupo(0, 0), sin_facturar: grupo(0, 0), ya_pedidas: grupo(0, 0), tope: [] }
    expect(hayQueInformar(await vistaCierreCobros(api(vacia)))).toBe(false)
  })

  it('resumen del cierre', () => {
    expect(textoFacturasPedidas({ pedidas: 2, montoCentavos: 470_000, aRevisar: 1 })).toBe('Se pidieron 2 facturas por $4.700. Quedó 1 para revisar.')
    expect(textoFacturasPedidas({ pedidas: 1, montoCentavos: 100, aRevisar: 0 })).toBe('Se pidió 1 factura por $1.')
    expect(textoFacturasPedidas({ pedidas: 0, montoCentavos: 0, aRevisar: 0 })).toBeNull()
    expect(textoFacturasPedidas(undefined)).toBeNull()
  })
})

// I21: la vista previa es pesada; pedida en cada cambio de la lista ocupaba todas las lecturas y colgaba la búsqueda.
describe('crearSeguidorAlCierre', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  function armar() {
    const respuestas: ((ids: number[]) => void)[] = []
    const consultar = vi.fn(() => new Promise<number[]>((listo) => respuestas.push(listo)))
    return { consultar, respuestas, seguidor: crearSeguidorAlCierre(consultar, 300) }
  }

  it('varios cambios seguidos hacen un solo pedido, tras una pausa corta', async () => {
    const { consultar, seguidor } = armar()
    seguidor.seguir(() => {})
    for (let i = 0; i < 4; i++) seguidor.pedir()
    expect(consultar).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(300)
    expect(consultar).toHaveBeenCalledTimes(1)
  })

  it('con uno en vuelo, los demás esperan y al terminar sale uno solo', async () => {
    const { consultar, respuestas, seguidor } = armar()
    const llegadas: number[][] = []
    seguidor.seguir((ids) => llegadas.push(ids))
    seguidor.pedir()
    await vi.advanceTimersByTimeAsync(300)
    for (let i = 0; i < 15; i++) {
      seguidor.pedir()
      await vi.advanceTimersByTimeAsync(1_500)
    }
    expect(consultar).toHaveBeenCalledTimes(1)
    respuestas[0]([1])
    await vi.advanceTimersByTimeAsync(300)
    expect(llegadas).toEqual([[1]])
    expect(consultar).toHaveBeenCalledTimes(2)
    respuestas[1]([1, 2])
    await vi.advanceTimersByTimeAsync(5_000)
    expect(llegadas).toEqual([[1], [1, 2]])
    expect(consultar).toHaveBeenCalledTimes(2)
  })

  it('si nadie mira, el que esperaba no sale; al volver a abrir no se apila', async () => {
    const { consultar, respuestas, seguidor } = armar()
    const dejar = seguidor.seguir(() => {})
    seguidor.pedir()
    await vi.advanceTimersByTimeAsync(300)
    seguidor.pedir()
    dejar()
    const llegadas: number[][] = []
    const dejarOtra = seguidor.seguir((ids) => llegadas.push(ids))
    seguidor.pedir()
    await vi.advanceTimersByTimeAsync(300)
    expect(consultar).toHaveBeenCalledTimes(1)
    dejarOtra()
    respuestas[0]([1])
    await vi.advanceTimersByTimeAsync(5_000)
    expect(consultar).toHaveBeenCalledTimes(1)
    expect(llegadas).toEqual([])
  })
})
