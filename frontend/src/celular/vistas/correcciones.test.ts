// T-AND1-04, correcciones de la revisión. RF-99 RN-30 CP-124 CP-128: lo que se ve en la vista simple.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { Rol } from '../lib/apiCelular'
import ElegirRubro from '../componentes/ElegirRubro.svelte'
import ErrorReintento from '../componentes/ErrorReintento.svelte'
import Inicio from './Inicio.svelte'
import ListaPedidos from './ListaPedidos.svelte'
import Mas from './Mas.svelte'

const nada = () => {}

describe('Más en la vista simple (RF-99 no quita permisos)', () => {
  const mas = (rol: Rol, simple: boolean, instalada = false) =>
    render(Mas, { props: { operador: { usuarioId: 1, nombre: 'Ana', rol, vistaSimple: simple }, nombre: 'Celular', vinculado: null, instalada, cambiar: nada, instalar: nada, simple } }).body
  it.each(['CAJERO', 'DUENO'] as const)('%s llega a Faltantes, Notas e instalar', (rol) => {
    const h = mas(rol, true)
    for (const t of ['href="#/mas/faltantes"', 'href="#/mas/notas"', 'Notas del turno', 'Instalar la app']) expect(h).toContain(t)
  })
  it('instalada, no se ofrece', () => {
    expect(mas('CAJERO', true, true)).not.toContain('Instalar la app')
  })
  it('en la vista común no se repiten', () => {
    expect(mas('CAJERO', false)).not.toContain('#/mas/faltantes')
  })
})

describe('faltantes desde Pedidos', () => {
  const lista = (comun: boolean) => render(ListaPedidos, { props: { pedidos: [], yo: 'Marta', comun, franja: 'conectado', error: null, reintentar: nada } }).body
  it('en la vista simple hay «Ver los faltantes»; en la común ya está la pestaña', () => {
    expect(lista(false)).toContain('Ver los faltantes')
    expect(lista(true)).not.toContain('Ver los faltantes')
  })
})

describe('notas del turno solas', () => {
  it('las notas y dejar una, sin lo demás del Inicio', () => {
    const h = render(Inicio, { props: { soloNotas: true, notas: [], etiquetas: 3, franja: 'conectado', hecha: nada, guardarNota: nada } }).body
    for (const t of ['Notas del turno', 'No hay notas', 'Dejar una nota del turno']) expect(h).toContain(t)
    for (const t of ['para imprimir', 'Se acabó o queda poco', 'Escanear']) expect(h).not.toContain(t)
  })
})

describe('fallos con reintento', () => {
  it('el rubro que no cargó lo dice y ofrece probar de nuevo', () => {
    const h = render(ElegirRubro, { props: { rubros: [], rubro: null, error: 'Sin conexión con el local.', elegir: nada, reintentar: nada } }).body
    for (const t of ['¿De qué rubro es?', 'Sin conexión con el local.', 'Probar de nuevo']) expect(h).toContain(t)
  })
  it('el cálculo de impuestos que falló, también', () => {
    const h = render(ErrorReintento, { props: { mensaje: 'No se pudo calcular.', probar: nada } }).body
    for (const t of ['No se pudo calcular.', 'Probar de nuevo']) expect(h).toContain(t)
  })
})
