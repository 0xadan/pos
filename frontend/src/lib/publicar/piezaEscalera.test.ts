// RF-57, RF-73 @PC-5 T-NUE-158 (lámina P-WhatsApp-escalera): en la imagen, un renglón por escalón, siempre «N o más» y sin tachado.
import { describe, expect, it } from 'vitest'
import { mapearPublicacion } from '../publicacionApi'
import fixture from '../fixtures/publicacion.json'
import { ESCALONES } from '../fixtures/cartelEscalera'
import { armarPiezaFotos } from './piezaFotos'
import { armarPiezaVarias, type Operacion } from './piezaVarias'

const AMARILLO = '#FFC627'
const medir = (t: string, tam: number) => t.length * tam * 0.5

const escalera = (escalones = ESCALONES) =>
  mapearPublicacion({
    ...fixture, tipo: 'ESCALERA', precio_centavos: null, cantidad_minima: null, precio_normal_centavos: 185_000, precio_oferta_centavos: 175_000,
    items: [{ ...fixture.items[0], nombre: 'Leche La Serenísima 1 L', cantidad_milesimas: 1000, foto_url: null }], escalones,
  })

type Texto = Extract<Operacion, { tipo: 'texto' }>
const textosDe = (ops: Operacion[]): Texto[] => ops.filter((o): o is Texto => o.tipo === 'texto')
/** Los renglones de escalón, de arriba abajo: desde «N o más» hasta el siguiente. */
const todo = (ops: Operacion[]): string => [...textosDe(ops)].sort((a, b) => a.y - b.y || a.x - b.x).map((o) => o.texto).join(' ')

function conTresEscalones(ops: Operacion[]): void {
  const t = todo(ops)
  expect(t).toMatch(/2 o más.*\$1\.750.*3 o más.*\$1\.650.*6 o más.*\$1\.490/)
  expect(t).toContain('c/u')
  expect(t).toContain('Leche La Serenísima 1 L')
  expect(t).not.toContain('$1.850')
  expect(ops.filter((o) => o.tipo === 'tachado')).toHaveLength(0)
  const ys = ['2 o más', '3 o más', '6 o más'].map((n) => textosDe(ops).find((o) => o.texto.startsWith(n))?.y)
  expect(new Set(ys).size).toBe(3)
}

describe('imagen de WhatsApp de una escalera', () => {
  it('sola en la pieza de la PC, con el primer precio en amarillo', () => {
    const ops = armarPiezaVarias([escalera()], 'El Molino', 'posteo', medir).operaciones
    conTresEscalones(ops)
    const amarillos = textosDe(ops).filter((o) => o.color === AMARILLO)
    expect(amarillos).toHaveLength(1)
    expect(amarillos[0].texto).toContain('$1.750')
  })

  it('entre otras ofertas, el renglón siguiente empieza después del último escalón', () => {
    const otra = mapearPublicacion(fixture)
    for (const formato of ['posteo', 'estado'] as const) {
      const ops = armarPiezaVarias([escalera(), otra, otra], 'El Molino', formato, medir).operaciones
      const ultimo = textosDe(ops).find((o) => o.texto.startsWith('6 o más'))!
      const siguiente = textosDe(ops).find((o) => o.texto === 'Tregar Yogur Bebible 900ml')!
      expect(ultimo.y).toBeLessThan(siguiente.y - siguiente.tam / 2)
    }
  })

  it('en la imagen del celular, los mismos renglones', () => {
    conTresEscalones(armarPiezaFotos([escalera()], { comercio: 'El Molino', direccion: '' }, 'azul', 1350, medir).operaciones)
  })
})
