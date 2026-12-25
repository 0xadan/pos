// RF-30, RN-15, D41: en el consultor V por nombre, ↑/↓ marcan un producto de la lista y Enter lo elige.
import { beforeEach, describe, expect, it } from 'vitest'
import type { FilaBusqueda } from '../lib/busqueda'
import { consultorNombre } from './consultorNombre.svelte'

const FILAS = ['Yerba Playadito 1 kg', 'Yerba Taragüí 1 kg', 'Yerba Amanda 500 g'].map((nombre, i) => ({ productoId: i + 1, nombre }) as FilaBusqueda)

describe('consultorNombre: elegir con flechas (RF-30)', () => {
  beforeEach(() => {
    consultorNombre.limpiar()
    consultorNombre.fijar('yerba', FILAS, false)
  })

  it('la lista llega con el primero marcado y las flechas no pasan de las puntas', () => {
    expect(consultorNombre.marcada).toBe(0)
    consultorNombre.mover(-1)
    expect(consultorNombre.marcada).toBe(0)
    consultorNombre.mover(1)
    consultorNombre.mover(1)
    consultorNombre.mover(1)
    expect(consultorNombre.marcada).toBe(2)
  })

  it('Enter con el mismo texto elige el marcado; una segunda vez vuelve a consultar', () => {
    consultorNombre.mover(1)
    expect(consultorNombre.elegirMarcada(' yerba ')).toBe(true)
    expect(consultorNombre.elegida?.nombre).toBe('Yerba Taragüí 1 kg')
    expect(consultorNombre.elegirMarcada('yerba')).toBe(false)
  })

  it('si el texto cambió, Enter consulta lo nuevo en vez de elegir', () => {
    expect(consultorNombre.elegirMarcada('azúcar')).toBe(false)
    expect(consultorNombre.elegida).toBeNull()
  })

  it('una consulta nueva olvida lo elegido y sin lista no hay nada para elegir', () => {
    consultorNombre.elegir(2)
    expect(consultorNombre.elegida?.productoId).toBe(3)
    consultorNombre.limpiar()
    expect(consultorNombre.elegida).toBeNull()
    consultorNombre.mover(1)
    expect(consultorNombre.elegirMarcada('yerba')).toBe(false)
  })
})
