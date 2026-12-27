// U-066: en los buscadores de Mercadería la flecha recorre los resultados y Enter elige (RN-15: la lectura del lector no
// llega acá: el oyente del lector corta su Enter antes).
import { describe, expect, it } from 'vitest'
import { teclaEnLista } from './listaTeclas'

const tecla = (key: string, repeat = false) => ({ key, repeat })

describe('teclaEnLista', () => {
  it('la flecha recorre y da la vuelta', () => {
    expect(teclaEnLista(tecla('ArrowDown'), 0, 3)).toEqual({ tipo: 'mover', indice: 1 })
    expect(teclaEnLista(tecla('ArrowDown'), 2, 3)).toEqual({ tipo: 'mover', indice: 0 })
    expect(teclaEnLista(tecla('ArrowUp'), 0, 3)).toEqual({ tipo: 'mover', indice: 2 })
  })
  it('Enter elige el marcado', () => {
    expect(teclaEnLista(tecla('Enter'), 1, 3)).toEqual({ tipo: 'elegir', indice: 1 })
  })
  it('un Enter que se repite por dejar apretada la tecla no elige', () => {
    expect(teclaEnLista(tecla('Enter', true), 1, 3)).toBeNull()
  })
  it('sin resultados, o con otra tecla, no hace nada', () => {
    expect(teclaEnLista(tecla('Enter'), 0, 0)).toBeNull()
    expect(teclaEnLista(tecla('ArrowDown'), 0, 0)).toBeNull()
    expect(teclaEnLista(tecla('a'), 0, 3)).toBeNull()
  })
})
