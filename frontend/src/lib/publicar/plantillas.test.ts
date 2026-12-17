// RF-57 HU-22 @PC-5 T-PC5-02: qué plantillas se pueden elegir según la cantidad de productos.
//
// Contrato (lib/publicar/plantillas.ts):
//   export type Plantilla = 'unica' | 'combo' | 'grilla' | 'finde'
//   export interface OpcionPlantilla { id: Plantilla; nombre: string; habilitada: boolean }
//   export function plantillasDisponibles(nItems: number): OpcionPlantilla[]   // siempre las 4, en este orden
//   export function plantillaInicial(nItems: number): Plantilla
import { describe, expect, it } from 'vitest'
import { plantillaInicial, plantillasDisponibles } from './plantillas'

const estado = (n: number) => plantillasDisponibles(n).map((o) => [o.id, o.habilitada])

describe('plantillasDisponibles (RF-57)', () => {
  it('siempre trae las cuatro, en orden y con su nombre (deshabilitadas, no ocultas)', () => {
    expect(plantillasDisponibles(1).map((o) => [o.id, o.nombre])).toEqual([
      ['unica', 'Oferta única'],
      ['combo', 'Combo'],
      ['grilla', 'Grilla'],
      ['finde', 'Fin de semana'],
    ])
  })

  it('1 producto: Oferta única y Fin de semana', () => {
    expect(estado(1)).toEqual([['unica', true], ['combo', false], ['grilla', false], ['finde', true]])
  })

  it('2 productos: Combo, Grilla y Fin de semana', () => {
    expect(estado(2)).toEqual([['unica', false], ['combo', true], ['grilla', true], ['finde', true]])
  })

  it('4 y 5 productos: igual que 2 (la Grilla dibuja los 4 primeros)', () => {
    expect(estado(4)).toEqual(estado(2))
    expect(estado(5)).toEqual(estado(2))
  })
})

describe('plantillaInicial (RF-57)', () => {
  it('1 producto → única; 2 o más → combo', () => {
    expect(plantillaInicial(1)).toBe('unica')
    expect(plantillaInicial(2)).toBe('combo')
    expect(plantillaInicial(5)).toBe('combo')
  })
})
