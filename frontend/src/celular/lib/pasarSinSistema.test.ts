// T-AND2-04, RF-95 RN-28.4 y 28.5, CP-110 CP-111 CP-123: qué dice cada venta antes de pasarla. Nunca da por seguro un cobro con dudas.
import { describe, expect, it } from 'vitest'
import type { Revisada } from '../stores/sinSistema.svelte'
import { cobroSeguro, filasDe, validarReceptorSinSistema } from './pasarSinSistema'
import type { VentaGuardada } from './ventaSinSistema'

const venta = (clave: string, medio = 'TRANSFERENCIA', cliente: string | null = null): VentaGuardada =>
  ({ clave, lote: { clave, hora: '2026-12-30T12:40:00.000Z', total_centavos: 372_350, medio }, vendedor: 'Marta', cuenta: 'MP', cliente, por_error: false, mandada: false }) as VentaGuardada
const cobro = (id: number, min: number) => ({ id, monto_centavos: 372_350, fecha: `2026-12-30T12:${min}:00.000Z`, facturado: false })
const rev = (clave: string, o: Partial<Revisada> = {}): [string, Revisada] => [
  clave,
  {
    clave,
    estado: 'lista',
    supera_limite: false,
    exceso_centavos: 0,
    espera_cobro: true,
    precios: [],
    cobros: [],
    // La caja: el único cobro posible de la base, si es uno solo.
    cobro_seguro_id: o.cobros?.length === 1 ? o.cobros[0].id : null,
    falta_receptor: false,
    rubro_no_habilitado: false,
    ...o,
  },
]
const filas = (vs: VentaGuardada[], rs: [string, Revisada][], elegidos: [string, number | null][] = []) => filasDe(vs, new Map(rs), new Map(elegidos))
const textos = (f: ReturnType<typeof filas>) => f.map((x) => x.sellos.map((s) => s.texto))

describe('el cobro de una venta', () => {
  it('uno solo, posterior: coincide y no se toca', () => {
    const [f] = filas([venta('a')], [rev('a', { cobros: [cobro(1, 41)] })])
    expect(f.sellos[0]).toMatchObject({ tono: 'listo', texto: 'Coincide con un cobro · 09:41' })
    expect(f.cobros).toEqual([])
  })
  it('ninguno: entra sin factura', () => {
    const [f] = filas([venta('a')], [rev('a')])
    expect(f.sellos[0]).toMatchObject({ tono: 'aten', texto: 'No aparece el cobro', detalle: 'Entra sin factura y espera en Facturas' })
    expect(f.entra).toBe(true)
  })
  it('RN-28.5: seguro es solo el que dice la caja; el celular no calcula ventanas', () => {
    const c = [cobro(1, 35), cobro(2, 41)]
    expect(cobroSeguro(1, c)?.id).toBe(1)
    expect(cobroSeguro(null, [cobro(2, 41)])).toBeNull()
    expect(cobroSeguro(9, c)).toBeNull()
  })
  it('uno que la caja no uniría sola se pregunta', () => {
    const [f] = filas([venta('a')], [rev('a', { cobros: [cobro(1, 35)], cobro_seguro_id: null })])
    expect(f.sellos[0].texto).toBe('Hay 1 cobro posible')
    expect(f.cobros).toHaveLength(1)
  })
  it('dos: se elige, se puede cambiar y también decir que ninguno', () => {
    const r = [rev('a', { cobros: [cobro(1, 41), cobro(2, 55)] })]
    expect(textos(filas([venta('a')], r))).toEqual([['Hay 2 cobros posibles']])
    const [si] = filas([venta('a')], r, [['a', 2]])
    expect(si.sellos[0].texto).toBe('Coincide con un cobro · 09:55')
    expect(si.cobros).toHaveLength(2)
    const [no] = filas([venta('a')], r, [['a', null]])
    expect(no.sellos[0]).toMatchObject({ texto: 'Sin cobro elegido', detalle: 'Entra sin factura y espera en Facturas' })
    expect(no.cobros).toHaveLength(2)
  })
  it('dos ventas iguales y un solo cobro: no se da por seguro para ninguna, y elegido para una deja de ser de la otra', () => {
    const c = [cobro(1, 41)]
    const r = [rev('a', { cobros: c }), rev('b', { cobros: c })]
    expect(textos(filas([venta('a'), venta('b')], r))).toEqual([['Hay 1 cobro posible'], ['Hay 1 cobro posible']])
    expect(textos(filas([venta('a'), venta('b')], r, [['a', 1]]))).toEqual([['Coincide con un cobro · 09:41'], ['No aparece el cobro']])
  })
  it('una tarjeta que no espera su cobro no dice nada', () => {
    expect(textos(filas([venta('a', 'TARJETA')], [rev('a', { espera_cobro: false })]))).toEqual([[]])
  })
})

describe('lo demás', () => {
  it('el precio que cambió y el límite, con cuánto', () => {
    const r = [
      rev('a', { espera_cobro: false, precios: [{ descripcion: 'Aceite', cobrado_centavos: 329_000, actual_centavos: 345_000 }] }),
      rev('b', { espera_cobro: false, supera_limite: true, exceso_centavos: 300_000 }),
    ]
    const [a, b] = filas([venta('a', 'EFECTIVO'), venta('b', 'FIADO', 'Rosa')], r)
    expect(a.sellos[0]).toMatchObject({ texto: 'El precio hoy es otro', detalle: 'Aceite: $3.290,00, hoy $3.450,00' })
    expect(b.sellos[0]).toMatchObject({ texto: 'Pasa el límite · $3.000,00', detalle: 'Rosa' })
  })
  it('la que ya está y la que no se puede no entran', () => {
    const f = filas([venta('a'), venta('b')], [rev('a', { estado: 'ya_pasada' }), rev('b', { estado: 'rechazada', motivo: 'Otros datos.' })])
    expect(f.map((x) => x.entra)).toEqual([false, false])
    expect(f[1].sellos[0]).toMatchObject({ tono: 'error', texto: 'No se puede pasar', detalle: 'Otros datos.' })
  })
})

describe('el cliente y el rubro', () => {
  it('RN-09: sin el documento esa venta no entra; las demás sí', () => {
    const [a, b] = filas([venta('a'), venta('b', 'EFECTIVO')], [rev('a', { espera_cobro: false, falta_receptor: true }), rev('b', { espera_cobro: false })])
    expect(a.sellos[0]).toMatchObject({ tono: 'aten', texto: 'Falta identificar al cliente', detalle: 'Tocá para cargarlo' })
    expect([a.entra, a.cliente, b.entra, b.cliente]).toEqual([false, 'falta', true, null])
  })
  it('cargado, se ve sin el documento y se puede cambiar', () => {
    const f = filasDe([venta('a')], new Map([rev('a', { espera_cobro: false })]), new Map(), new Set(['a']))
    expect(f[0].sellos[0]).toMatchObject({ tono: 'listo', texto: 'Cliente identificado', detalle: 'Tocá para cambiarlo' })
    expect([f[0].entra, f[0].cliente]).toEqual([true, 'cargado'])
  })
  it('un documento que la caja no acepta deja la venta afuera y dice por qué', () => {
    const [f] = filas([venta('a')], [rev('a', { espera_cobro: false, receptor_motivo: 'El CUIT no es válido.' })])
    expect([f.entra, f.cliente, f.motivoCliente]).toEqual([false, 'falta', 'El CUIT no es válido.'])
  })
  it('RF-54 RN-16: el rubro no habilitado se avisa y no bloquea', () => {
    const [f] = filas([venta('a')], [rev('a', { espera_cobro: false, rubro_no_habilitado: true })])
    expect(f.sellos[0]).toMatchObject({ tono: 'aten', texto: 'Rubro no habilitado', detalle: 'La cuenta no factura algún producto de esta venta' })
    expect(f.entra).toBe(true)
  })
  it('RN-09 RN-11: DNI de 7 u 8 dígitos, CUIT o CUIL de 11; con las condiciones 1, 4 y 6 solo CUIT', () => {
    expect(validarReceptorSinSistema(96, '28456789', 5)).toEqual({ doc_tipo: 96, doc_nro: '28456789', condicion_iva: 5 })
    expect(validarReceptorSinSistema(80, '20-12345678-6', 1)).toEqual({ doc_tipo: 80, doc_nro: '20123456786', condicion_iva: 1 })
    expect(validarReceptorSinSistema(96, '12345', 5)).toBeNull()
    expect(validarReceptorSinSistema(86, '2012345678', 5)).toBeNull()
    for (const condicion of [1, 4, 6]) {
      expect(validarReceptorSinSistema(96, '28456789', condicion)).toBeNull()
      expect(validarReceptorSinSistema(86, '20123456786', condicion)).toBeNull()
    }
  })
})
