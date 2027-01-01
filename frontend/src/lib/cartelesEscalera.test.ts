// RF-16, RF-57 @PC-5 T-NUE-158: el contrato de la escalera en el cartel y en la publicación.
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { crearClienteCarteles } from './cartelesApi'
import { mapearPublicacion } from './publicacionApi'
import fixture from './fixtures/publicacion.json'
import { PARTES_ESCALERA } from './fixtures/cartelEscalera'

describe('cartelesApi', () => {
  it('las vigentes traen la escalera con sus escalones, sin precio y con el normal como «antes»', async () => {
    const f = vi.fn(async () => new Response(JSON.stringify({ carteles: [PARTES_ESCALERA], total: 1, truncada: false, salteadas: 0, version: 'v' }), { headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch
    const [p] = (await crearClienteCarteles(crearApi({ fetch: f }), f).vigentes()).carteles
    expect(p).toMatchObject({ tipo: 'ESCALERA', precio_centavos: null, antes_centavos: 185_000, modelos: { vertical: ['escalera'] } })
    expect(p.escalones).toHaveLength(3)
  })
})

const ESCALERA = {
  ...fixture,
  tipo: 'ESCALERA',
  precio_centavos: null,
  cantidad_minima: null,
  precio_normal_centavos: 185_000,
  precio_oferta_centavos: 175_000,
  escalones: PARTES_ESCALERA.escalones,
}

describe('publicacionApi', () => {
  it('acepta ESCALERA y pasa los escalones a camelCase', () => {
    const p = mapearPublicacion(ESCALERA)
    expect(p.tipo).toBe('ESCALERA')
    expect(p.precioCentavos).toBeNull()
    expect(p.escalones).toEqual([
      { cantidadDesde: 2, precioCentavos: 175_000 },
      { cantidadDesde: 3, precioCentavos: 165_000 },
      { cantidadDesde: 6, precioCentavos: 149_000 },
    ])
  })
  it('las demás, con la lista vacía o sin ella, no suman el campo', () => {
    expect(mapearPublicacion(fixture)).not.toHaveProperty('escalones')
    expect(mapearPublicacion({ ...fixture, escalones: [] })).not.toHaveProperty('escalones')
  })
  it('un escalón mal formado se rechaza', () => {
    expect(() => mapearPublicacion({ ...ESCALERA, escalones: [{ cantidad_desde: 2 }] })).toThrow()
  })
})
