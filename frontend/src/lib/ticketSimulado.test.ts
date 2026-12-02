// RNF-02 (medir RAM "con la caja abierta y un ticket de 50 ítems") y hueco 1a
// (pantalla de prueba con 50 ítems simulados; se vuelve a medir con la caja
// real en T-PC1-26). RNF-01 solo como dato orientativo (tecla + en la
// pantalla). Plan T-PC1-08 (b), "ticketSimulado: 50 ítems": textos fijos ya
// formateados, sin aritmética de dinero en el frontend (CLAUDE.md: centavos
// enteros; el formato con vectores compartidos llega en T-PC1-10). T-PC1-08 (b).
//
// Contrato que asumen estas pruebas (frontend/src/lib/ticketSimulado.ts):
//
//   export const ITEMS_INICIALES = 50
//   export interface ItemSimulado {
//     n: number             // número de línea, 1…
//     descripcion: string
//     cantidad: string      // ya formateada ('1', '0,350 kg', '3')
//     importe: string       // ya formateado: '$ 1.234,50'
//   }
//   export interface TicketSimulado {
//     items: readonly ItemSimulado[]
//     total: string         // ya formateado, mismo formato que importe
//     destacado: number     // n del último ítem agregado
//   }
//   export function ticketInicial(): TicketSimulado
//   export function agregarItem(t: TicketSimulado): TicketSimulado   // no muta t
import { describe, expect, it } from 'vitest'
import { ITEMS_INICIALES, agregarItem, ticketInicial } from './ticketSimulado'

// "$ 1.234,50": pesos con separador de miles "." y dos decimales con ",".
const PESOS = /^\$ \d{1,3}(\.\d{3})*,\d{2}$/

describe('ticketSimulado: 50 ítems', () => {
  it('arranca con 50 ítems numerados 1…50', () => {
    expect(ITEMS_INICIALES).toBe(50)
    const t = ticketInicial()
    expect(t.items).toHaveLength(50)
    expect(t.items.map((i) => i.n)).toEqual(Array.from({ length: 50 }, (_, i) => i + 1))
  })

  it('el último ítem queda destacado', () => {
    expect(ticketInicial().destacado).toBe(50)
  })

  it('textos ya formateados: importes y total en pesos, sin NaN ni undefined', () => {
    const t = ticketInicial()
    for (const i of t.items) {
      expect(i.descripcion.trim(), `ítem ${i.n}`).not.toBe('')
      expect(i.cantidad.trim(), `ítem ${i.n}`).not.toBe('')
      expect(i.importe, `ítem ${i.n}`).toMatch(PESOS)
    }
    expect(t.total).toMatch(PESOS)
    expect(JSON.stringify(t)).not.toMatch(/NaN|undefined|Infinity/)
  })

  it('sin números de dinero: el único campo numérico es n', () => {
    for (const i of ticketInicial().items) {
      for (const [campo, valor] of Object.entries(i)) {
        if (campo === 'n') continue
        expect(typeof valor, `${campo} del ítem ${i.n}`).toBe('string')
      }
    }
  })

  it('es fijo: dos llamadas dan lo mismo (la medición se puede repetir)', () => {
    expect(ticketInicial()).toEqual(ticketInicial())
  })

  it('descripciones variadas (no 50 filas iguales que el navegador comprime)', () => {
    const descripciones = new Set(ticketInicial().items.map((i) => i.descripcion))
    expect(descripciones.size).toBeGreaterThanOrEqual(10)
  })
})

describe('ticketSimulado: agregar', () => {
  it('agrega el 51, queda destacado y no toca el ticket anterior', () => {
    const t = ticketInicial()
    const copia = JSON.parse(JSON.stringify(t))
    const u = agregarItem(t)
    expect(u.items).toHaveLength(51)
    expect(u.destacado).toBe(51)
    expect(u.items.at(-1)?.n).toBe(51)
    expect(u.items.at(-1)?.importe).toMatch(PESOS)
    expect(u.total).toMatch(PESOS)
    expect(t).toEqual(copia)
  })

  it('agregar varias veces sigue numerando sin repetir', () => {
    let t = ticketInicial()
    for (let k = 0; k < 5; k++) t = agregarItem(t)
    expect(t.items).toHaveLength(55)
    expect(t.destacado).toBe(55)
    expect(new Set(t.items.map((i) => i.n)).size).toBe(55)
  })
})
