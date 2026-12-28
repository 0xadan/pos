// T-DIS-14 (RF-15, RF-87, RN-15): el campo «Sumar» de la cola de etiquetas busca por nombre cuando hay letras y
// toma el texto como código cuando son solo dígitos.
import { describe, expect, it } from 'vitest'
import type { FilaBusqueda } from './busqueda'
import { esBusquedaPorNombre, precioResultado } from './colaEtiquetasBusqueda'

function fila(p: Partial<FilaBusqueda>): FilaBusqueda {
  return {
    productoId: 1, nombre: 'Yerba', marca: null, tipo: 'NORMAL', precioVentaCentavos: 250000, precioKgCentavos: null,
    codigoGenerico: null, plu: null, referencia: null, codigo: null, codigoExacto: false, unidadesPorPack: 1,
    precioPackCentavos: null, rubroNombre: 'Almacén', categoriaNombre: 'Infusiones', controlaStockEfectivo: false,
    stockMilesimas: null, ...p,
  }
}

describe('esBusquedaPorNombre', () => {
  it.each([
    ['yerba', true],
    ['Ñoquis', true],
    ['coca 1,5', true],
    ['7790001234567', false],
    ['  123  ', false],
    ['', false],
    ['*4', false],
  ])('%s → %s', (t, esperado) => {
    expect(esBusquedaPorNombre(t)).toBe(esperado)
  })
})

describe('precioResultado', () => {
  it('por unidad', () => {
    expect(precioResultado(fila({}))).toBe('$2.500')
  })
  it('pesable: el del kilo', () => {
    expect(precioResultado(fila({ tipo: 'PESABLE', precioVentaCentavos: null, precioKgCentavos: 1200000 }))).toBe('$12.000 el kilo')
  })
  it('sin precio', () => {
    expect(precioResultado(fila({ precioVentaCentavos: null }))).toBe('Sin precio')
  })
})
