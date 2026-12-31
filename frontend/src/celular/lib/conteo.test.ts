// RF-97, CP-116 (T-AND3-05): lo que se manda y se lee del conteo de stock.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import {
  cantidadVisible,
  conDiferencia,
  crearConteo,
  deNuevo,
  detalleEnMas,
  falloAlAplicar,
  leerCantidad,
  textoAplicado,
  textoAplicar,
  textoDiferencia,
  textoEmpezo,
  type RenglonConteo,
  type VistaConteo,
} from './conteo'

const CORTE = new ErrorApi('sin_conexion', 'x', 0)
const vacia = { stock_prendido: true, ultimo_aplicado_en: null, conteo: null }
const conYerba = {
  stock_prendido: true,
  ultimo_aplicado_en: '2026-12-12T15:00:00.000Z',
  conteo: {
    id: 4,
    empezo: 'Ana',
    empezado_en: '2026-12-31T13:05:00.000Z',
    hasta: 9,
    renglones: [{ producto_id: 7, nombre: 'Yerba', pesable: false, contado_milesimas: 12_000, sistema_milesimas: 14_000, estado: 'BIEN' }],
  },
}
const r = (contado: number, sistema: number, pesable = false, estado: RenglonConteo['estado'] = 'BIEN'): RenglonConteo => ({ productoId: 1, nombre: 'x', pesable, contado, sistema, estado })

function armar(...respuestas: unknown[]) {
  const pedir = vi.fn(async (..._a: unknown[]) => {
    const x = respuestas.shift()
    if (x instanceof Error) throw x
    return x
  })
  let n = 0
  return { pedir, c: crearConteo({ pedir } as never, () => `k-${++n}`), claves: () => pedir.mock.calls.filter((l) => l[0] === 'POST').map((l) => (l[2] as { clave_solicitud: string }).clave_solicitud) }
}

describe('anotar', () => {
  it('manda el producto y devuelve cómo quedó', async () => {
    const { c, pedir } = armar(conYerba)
    const v = await c.anotar(0, 7, 'CONTAR', 12_000)
    expect(pedir).toHaveBeenCalledWith('POST', '/api/celular/conteo/renglones', { conteo_id: 0, producto_id: 7, modo: 'CONTAR', cantidad_milesimas: 12_000, clave_solicitud: 'k-1' })
    expect(v.conteo).toMatchObject({ id: 4, hasta: 9, empezo: 'Ana' })
    expect(v.conteo!.renglones).toEqual([{ productoId: 7, nombre: 'Yerba', pesable: false, contado: 12_000, sistema: 14_000, estado: 'BIEN' }])
  })

  it('si se corta, repetir usa la misma clave; dos «+» seguidos, no', async () => {
    const { c, claves } = armar(CORTE, conYerba, conYerba)
    await expect(c.anotar(4, 7, 'SUMAR', 1000)).rejects.toBe(CORTE)
    await c.anotar(4, 7, 'SUMAR', 1000)
    await c.anotar(4, 7, 'SUMAR', 1000)
    expect(claves()).toEqual(['k-1', 'k-1', 'k-2'])
  })

  it('si después del corte ya se vio cómo quedó, el siguiente «+» es otro', async () => {
    const { c, claves } = armar(CORTE, conYerba, conYerba)
    await expect(c.anotar(4, 7, 'SUMAR', 1000)).rejects.toBe(CORTE)
    await c.ver()
    c.olvidar()
    await c.anotar(4, 7, 'SUMAR', 1000)
    expect(claves()).toEqual(['k-1', 'k-2'])
  })

  it('releer con la hoja abierta no alcanza: quien repite «Sumar» no vio que ya entró', async () => {
    const { c, claves } = armar(CORTE, conYerba, conYerba)
    await expect(c.anotar(4, 7, 'SUMAR', 3000)).rejects.toBe(CORTE)
    await c.ver()
    await c.anotar(4, 7, 'SUMAR', 3000)
    expect(claves()).toEqual(['k-1', 'k-1'])
  })
})

it('CP-116: aplicar manda lo que se vio, con el PIN solo si se escribió', async () => {
  const { c, pedir } = armar({ ajustes: 1 }, { ajustes: 0 })
  expect(await c.aplicar(4, 9, '1234')).toBe(1)
  expect(await c.aplicar(4, 9)).toBe(0)
  expect(pedir.mock.calls).toEqual([
    ['POST', '/api/celular/conteo/4/aplicar', { hasta: 9, pin: '1234' }],
    ['POST', '/api/celular/conteo/4/aplicar', { hasta: 9 }],
  ])
})

it('RN-21: el PIN y la conexión se resuelven en la hoja; un conteo que cambió, mirándolo', () => {
  expect(falloAlAplicar(new ErrorApi('pin_incorrecto', 'PIN incorrecto.', 403, { intentos_restantes: 3 }))).toEqual({ enHoja: { ok: false, codigo: 'pin_incorrecto', mensaje: 'Ese PIN no es. Quedan 3 intentos.' } })
  expect(falloAlAplicar(new ErrorApi('pin_bloqueado', 'Demasiados intentos.', 429, {}, 60))).toEqual({ enHoja: { ok: false, codigo: 'pin_bloqueado', mensaje: 'Demasiados intentos.', esperaSeg: 60 } })
  expect(falloAlAplicar(CORTE)).toEqual({ enHoja: { ok: false, codigo: 'sin_conexion', mensaje: 'Sin conexión con el local.' } })
  expect(falloAlAplicar(new ErrorApi('conteo_cambio', 'El conteo cambió.', 409))).toEqual({ afuera: 'El conteo cambió.' })
})

it('cantidades: unidades enteras y kilos con tres decimales', () => {
  expect([cantidadVisible(14_000, false), cantidadVisible(2350, true), cantidadVisible(-3000, false), cantidadVisible(0, false)]).toEqual(['14', '2,350 kg', '-3', '0'])
  expect([leerCantidad('12', false), leerCantidad('0', false), leerCantidad('1,5', false), leerCantidad('', false), leerCantidad('2,35', true)]).toEqual([12_000, 0, null, null, 2350])
})

it('RF-97: la diferencia se dice con palabras y se cuenta', () => {
  expect([r(4000, 6000), r(5000, 6000), r(7000, 6000), r(2500, 2350, true), r(6000, 6000)].map(textoDiferencia)).toEqual(['Faltan 2', 'Falta 1', 'Sobra 1', 'Sobran 0,150 kg', ''])
  const rs = [r(4000, 6000), r(6000, 6000), r(1000, 6000, false, 'CONTAR_DE_NUEVO'), r(1000, 6000, false, 'NO_CONTROLA')]
  expect([conDiferencia(rs), deNuevo(rs)]).toEqual([1, 1])
  expect([textoAplicar(0), textoAplicar(1), textoAplicar(2)]).toEqual(['No hay diferencias: el stock queda igual.', 'Se corrige el stock de 1 producto.', 'Se corrige el stock de 2 productos.'])
  expect([textoAplicado(0), textoAplicado(1)]).toEqual(['Conteo aplicado · sin diferencias', 'Conteo aplicado · 1 producto corregido'])
})

it('en Más: lo que quedó sin aplicar o, si no hay, cuándo fue el último', async () => {
  const ahora = new Date('2026-12-31T14:00:00Z')
  const v = await armar(conYerba).c.ver()
  expect(textoEmpezo(v.conteo!, ahora)).toBe('Lo empezó Ana, hoy 10:05')
  expect(detalleEnMas(v, ahora)).toBe('1 sin aplicar')
  expect(detalleEnMas({ ...v, conteo: null }, ahora)).toBe('Último conteo: 12/12')
  expect(detalleEnMas((await armar(vacia).c.ver()) as VistaConteo, ahora)).toBeUndefined()
})
