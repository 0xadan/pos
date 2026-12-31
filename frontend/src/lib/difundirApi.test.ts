// RF-57, RF-73, RF-85 (T-CERO-05): pieza de varias ofertas, fotos del catálogo y texto con IA.
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import { crearClienteDifundir } from './difundirApi'

function apiFalsa(respuesta: unknown): { api: Api; pedir: ReturnType<typeof vi.fn> } {
  const pedir = vi.fn(async () => respuesta)
  return { api: { pedir } as unknown as Api, pedir }
}

describe('difundirApi', () => {
  it('pieza con varias ofertas: POST con los ids y, si hay, los productos; la foto ajena se trata como sin foto', async () => {
    const { api, pedir } = apiFalsa({ titulo: '2 ofertas', texto: 'hola', ofertas: [], comercio: 'El Molino', direccion: 'Luis Braille 763', fotos: [{ producto_id: 3, nombre: 'Coca', foto_url: '//otro/x.png' }] })
    const r = await crearClienteDifundir(api).piezaConVarias([1, 2], [3])
    expect(pedir).toHaveBeenCalledWith('POST', '/api/ofertas/publicacion', { oferta_ids: [1, 2], producto_ids: [3] })
    expect(r).toEqual({ titulo: '2 ofertas', texto: 'hola', ofertas: [], comercio: 'El Molino', direccion: 'Luis Braille 763', fotos: [{ productoId: 3, nombre: 'Coca', fotoUrl: null }] })
  })
  it('texto con IA: texto y cupo', async () => {
    const { api, pedir } = apiFalsa({ texto: 'Oferta', cupo: { usados: 3, total: 30 } })
    expect(await crearClienteDifundir(api).proponerConIA([1])).toEqual({ texto: 'Oferta', cupo: { usados: 3, total: 30 } })
    expect(pedir).toHaveBeenCalledWith('POST', '/api/ofertas/publicacion/texto-ia', { oferta_ids: [1] })
  })
  it('fotos de una sola oferta: GET con producto_ids', async () => {
    const { api, pedir } = apiFalsa({ fotos: [{ producto_id: 3, nombre: 'Coca', foto_url: '/api/productos/3/foto' }] })
    expect(await crearClienteDifundir(api).sumarFotoDelCatalogo(9, [3, 8])).toEqual([{ productoId: 3, nombre: 'Coca', fotoUrl: '/api/productos/3/foto' }])
    expect(pedir).toHaveBeenCalledWith('GET', '/api/ofertas/9/publicacion?producto_ids=3,8')
  })
  it('guardar un diseño sigue afuera: no pide nada', async () => {
    const { api, pedir } = apiFalsa({})
    await expect(crearClienteDifundir(api).guardarDiseno({ nombre: 'Navidad', plantilla: 'unica', colores: 'local' })).rejects.toMatchObject({ message: 'Todavía no está disponible.' })
    expect(pedir).not.toHaveBeenCalled()
  })
})
