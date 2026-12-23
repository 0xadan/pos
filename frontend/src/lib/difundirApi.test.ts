// Lienzo 00f4, ProdPublicar: las funciones de «Difundir ofertas › WhatsApp» que el backend todavía no tiene no tocan la red y dicen
// «Todavía no está disponible.».
import { describe, expect, it, vi } from 'vitest'
import { crearClienteDifundir } from './difundirApi'

describe('difundirApi (PENDIENTE-BACKEND)', () => {
  it('cada función devuelve «Todavía no está disponible.» sin pedir nada a la red', async () => {
    const f = vi.fn()
    vi.stubGlobal('fetch', f)
    const c = crearClienteDifundir()
    for (const llamada of [() => c.piezaConVarias([1, 2]), () => c.proponerConIA([1]), () => c.sumarFotoDelCatalogo(3), () => c.guardarDiseno({ nombre: 'Navidad', plantilla: 'unica', colores: 'local' })]) {
      await expect(llamada()).rejects.toMatchObject({ message: 'Todavía no está disponible.' })
    }
    expect(f).not.toHaveBeenCalled()
    vi.unstubAllGlobals()
  })
})
