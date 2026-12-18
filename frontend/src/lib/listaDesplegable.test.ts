import { describe, expect, it } from 'vitest'
import { teclaLista } from './listaDesplegable'

describe('teclaLista', () => {
  it('cerrada: flechas, Enter y Espacio abren; lo demás no', () => {
    for (const t of ['ArrowDown', 'ArrowUp', 'Enter', ' ']) expect(teclaLista(t, false, -1, 5)).toEqual({ tipo: 'abrir' })
    expect(teclaLista('a', false, -1, 5)).toBeNull()
    expect(teclaLista('Escape', false, -1, 5)).toBeNull()
  })
  it('abierta: flechas recorren sin dar la vuelta; Inicio y Fin saltan', () => {
    expect(teclaLista('ArrowDown', true, 1, 5)).toEqual({ tipo: 'mover', indice: 2 })
    expect(teclaLista('ArrowDown', true, 4, 5)).toEqual({ tipo: 'mover', indice: 4 })
    expect(teclaLista('ArrowUp', true, 0, 5)).toEqual({ tipo: 'mover', indice: 0 })
    expect(teclaLista('Home', true, 3, 5)).toEqual({ tipo: 'mover', indice: 0 })
    expect(teclaLista('End', true, 1, 5)).toEqual({ tipo: 'mover', indice: 4 })
  })
  it('abierta: Enter y Espacio eligen la resaltada; Escape cierra', () => {
    expect(teclaLista('Enter', true, 2, 5)).toEqual({ tipo: 'elegir' })
    expect(teclaLista(' ', true, 2, 5)).toEqual({ tipo: 'elegir' })
    expect(teclaLista('Enter', true, -1, 5)).toEqual({ tipo: 'cerrar' })
    expect(teclaLista('Escape', true, 2, 5)).toEqual({ tipo: 'cerrar' })
  })
  it('sin opciones no hace nada', () => {
    expect(teclaLista('ArrowDown', false, -1, 0)).toBeNull()
  })
})
