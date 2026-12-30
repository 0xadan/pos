// T-AND2-04, RF-95 RN-28.4 y 28.5, CP-110 CP-111 CP-123: qué dice cada venta antes de pasarla. Nunca da por seguro un cobro con dudas.
import { describe, expect, it } from 'vitest'
import type { Revisada } from '../stores/sinSistema.svelte'
import { filasDe } from './pasarSinSistema'
import type { VentaGuardada } from './ventaSinSistema'

const venta = (clave: string, medio = 'TRANSFERENCIA', cliente: string | null = null): VentaGuardada =>
  ({ clave, lote: { clave, hora: '2026-12-30T12:40:00.000Z', total_centavos: 372_350, medio }, vendedor: 'Marta', cuenta: 'MP', cliente, por_error: false, mandada: false }) as VentaGuardada
const cobro = (id: number, min: number) => ({ id, monto_centavos: 372_350, fecha: `2026-12-30T12:${min}:00.000Z`, facturado: false })
const rev = (clave: string, o: Partial<Revisada> = {}): [string, Revisada] => [
  clave,
  { clave, estado: 'lista', supera_limite: false, exceso_centavos: 0, espera_cobro: true, precios: [], cobros: [], ...o },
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
  it('uno anterior a la venta se pregunta', () => {
    const [f] = filas([venta('a')], [rev('a', { cobros: [cobro(1, 35)] })])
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
