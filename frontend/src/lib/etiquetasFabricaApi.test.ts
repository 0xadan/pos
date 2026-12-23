// Lienzo 00f4, ProdEtiquetas: los modelos de fábrica que el backend todavía no tiene se ven pero no imprimen.
import { describe, expect, it, vi } from 'vitest'
import { fabricaFaltante, imprimirConModeloDeFabrica, MODELOS_DE_FABRICA } from './etiquetasFabricaApi'

describe('modelos de etiqueta de fábrica (PENDIENTE-BACKEND)', () => {
  it('son cuatro y no repiten uno que ya existe con el mismo nombre', () => {
    expect(MODELOS_DE_FABRICA.map((m) => m.nombre)).toEqual(['Precio grande', 'Oferta', 'Fiambre', 'Chica'])
    expect(fabricaFaltante([{ nombre: 'Etiqueta clásica' }]).length).toBe(4)
    expect(fabricaFaltante([{ nombre: 'oferta' }, { nombre: ' Fiambre ' }]).map((m) => m.nombre)).toEqual(['Precio grande', 'Chica'])
  })

  it('imprimir con uno dice «Todavía no está disponible.» y no pide nada a la red', async () => {
    const f = vi.fn()
    vi.stubGlobal('fetch', f)
    await expect(imprimirConModeloDeFabrica('oferta', [1])).rejects.toMatchObject({ message: 'Todavía no está disponible.' })
    expect(f).not.toHaveBeenCalled()
    vi.unstubAllGlobals()
  })
})
