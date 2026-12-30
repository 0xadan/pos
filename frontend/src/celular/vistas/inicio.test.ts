// T-AND1-02 tanda 5, CP-105, RF-91 (lámina 04d «Inicio» y «Compras»): sin ningún importe, igual para los dos roles.
//
// Contrato:
//   Inicio.svelte props: { notas: NotaTurno[]; etiquetas: number; franja; hecha(id: number); guardarNota(texto: string) }
//     (sin «rol»: es la misma pantalla para el Dueño y el Cajero)
//   Faltantes.svelte props: { faltantes: { productoId: number; nombre: string; detalle: string }[]; franja }
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Faltantes from './Faltantes.svelte'
import Inicio from './Inicio.svelte'

const nada = () => {}
const nota = { id: 1, texto: 'Llamar al sodero.', creadaPor: 'Marta', creadaEn: '2026-12-29T11:05:00.000Z', hecha: false, hechaPor: null, hechaEn: null }
const inicio = (notas: object[], etiquetas: number) =>
  render(Inicio, { props: { notas: notas as never, etiquetas, franja: 'conectado', hecha: nada, guardarNota: nada } }).body

describe('Inicio', () => {
  it('notas con «Hecha», etiquetas y lo que se anota, sin plata', () => {
    const h = inicio([nota], 7)
    expect(h).toContain('Llamar al sodero.')
    expect(h).toContain('Marta')
    expect(h).toContain('Hecha')
    expect(h).toContain('7 etiquetas para imprimir')
    expect(h).toContain('Se acabó o queda poco')
    expect(h).toContain('Dejar una nota del turno')
    expect(h).not.toContain('$')
  })

  it('lo que no tiene nada no aparece; una sola etiqueta va en singular', () => {
    const vacio = inicio([], 0)
    expect(vacio).not.toContain('Notas del turno ·')
    expect(vacio).not.toContain('para imprimir')
    expect(inicio([], 1)).toContain('1 etiqueta para imprimir')
  })
})

// T-AND1-03 (lámina 04 «Inicio del Dueño»).
describe('Inicio: asistente', () => {
  it('solo si se pide', () => {
    const con = render(Inicio, { props: { notas: [], etiquetas: 0, franja: 'conectado', hecha: nada, guardarNota: nada, asistente: true } }).body
    expect(con).toContain('Preguntale al asistente')
    expect(inicio([], 0)).not.toContain('asistente')
  })
})

describe('Compras: faltantes', () => {
  it('lista con quién y cuándo, o vacío; sin precios', () => {
    const h = render(Faltantes, { props: { faltantes: [{ productoId: 1, nombre: 'Aceite Natura 900 ml', detalle: 'Marta · hoy 09:40', nivel: 'ACABADO' }], franja: 'conectado' } }).body
    expect(h).toContain('Aceite Natura 900 ml')
    expect(h).toContain('Marta · hoy 09:40')
    expect(h).toContain('Anotar un faltante')
    expect(h).not.toContain('$')
    expect(render(Faltantes, { props: { faltantes: [], franja: 'conectado' } }).body).toContain('No hay faltantes anotados')
  })
})
