// RF-57, RN-24, CP-27, HU-11 @AND-3 (T-AND3-02): publicar desde el celular, sin pantalla.
import { describe, expect, it, vi } from 'vitest'
import fixture from '../../lib/fixtures/publicacion.json'
import { compartir, crearBorradores, crearPublicarCelular, DISENOS, idsDe, puedeCompartir, rotuloDiseno, textoCupo, tituloSinFoto, vecino } from './publicarCelular'

const IMAGEN = new File(['x'], 'oferta.png', { type: 'image/png' })
const item = (id: number, foto: string | null) => ({ ...fixture.items[0], producto_id: id, nombre: `Producto ${id}`, foto_url: foto })
const cruda = (id: number, items: object[]) => ({ ...fixture, oferta_id: id, estado: 'ACTIVA', vigente: true, items })
const conPieza = (ofertas: object[]) => ({
  pedir: vi.fn(async () => ({ titulo: 't', texto: 'hola', ofertas, fotos: [], comercio: 'El Molino', direccion: 'Luis Braille 763' }) as never),
  fetch: vi.fn() as unknown as typeof fetch,
})

describe('la pieza', () => {
  it('trae las fotos como data:, una vez cada una, y dice cuáles faltan', async () => {
    const api = conPieza([cruda(1, [item(1, '/api/productos/1/foto?v=a'), item(2, null)]), cruda(2, [item(1, '/api/productos/1/foto?v=a'), item(2, null)])])
    const traer = vi.fn(async () => 'data:image/png;base64,AA')
    const p = await crearPublicarCelular(api, traer).cargar([1, 2])
    expect(api.pedir).toHaveBeenCalledWith('POST', '/api/ofertas/publicacion', { oferta_ids: [1, 2] }, undefined)
    expect(traer.mock.calls).toEqual([['/api/productos/1/foto?v=a']])
    expect(p.ofertas[1].items[0].fotoUrl).toBe('data:image/png;base64,AA')
    expect(p.sinFoto).toEqual([{ id: 2, nombre: 'Producto 2' }])
    expect(p.faltanBajar).toBe(false)
  })
  it('una foto que no se pudo bajar no es un producto sin foto', async () => {
    const p = await crearPublicarCelular(conPieza([cruda(1, [item(1, '/api/productos/1/foto?v=a')])]), async () => null).cargar([1])
    expect(p.ofertas[0].items[0].fotoUrl).toBeNull()
    expect(p.sinFoto).toEqual([])
    expect(p.faltanBajar).toBe(true)
  })
  it('una foto que no se puede dibujar se omite en los diseños con foto', async () => {
    const p = await crearPublicarCelular(conPieza([cruda(1, [item(1, '/api/productos/1/foto?v=a')])]), async () => 'data:rota').cargar([1])
    const medir = (t: string, tam: number) => t.length * tam * 0.5
    for (const d of DISENOS) {
      const con = d.armar(p, new Set(), medir).operaciones.filter((o) => o.tipo === 'foto')
      expect(con).toHaveLength(d.conFoto ? 1 : 0)
      expect(d.armar(p, new Set(['data:rota']), medir).operaciones.some((o) => o.tipo === 'foto')).toBe(false)
    }
  })
  it('marca publicadas todas', async () => {
    const pedir = vi.fn(async () => ({ oferta_id: 1, publicada_en: '2026-12-30T10:00:00.000Z' }) as never)
    await crearPublicarCelular({ pedir, fetch: vi.fn() as unknown as typeof fetch }).marcar([4, 5])
    expect(pedir.mock.calls.map((c) => (c as unknown[]).slice(0, 2))).toEqual([['POST', '/api/ofertas/4/publicada'], ['POST', '/api/ofertas/5/publicada']])
  })
})

describe('los diseños', () => {
  it('son cuatro, dan la vuelta y tienen la medida de cada uso', async () => {
    expect([rotuloDiseno(0), rotuloDiseno(3)]).toEqual(['Diseño 1 de 4', 'Diseño 4 de 4 · para Estados'])
    expect([vecino(0, -1), vecino(3, 1), vecino(1, 1)]).toEqual([3, 0, 2])
    const p = await crearPublicarCelular(conPieza([cruda(1, [item(1, null)])])).cargar([1])
    expect(DISENOS.map((d) => d.armar(p, new Set(), (t, tam) => t.length * tam * 0.5).alto)).toEqual([1350, 1350, 1080, 1920])
  })
})

describe('CP-27: Compartir', () => {
  it('manda la imagen y el texto', async () => {
    const share = vi.fn(async () => {})
    expect(await compartir(IMAGEN, 'Oferta', { share })).toBe('elegido')
    expect(share).toHaveBeenCalledWith({ files: [IMAGEN], text: 'Oferta' })
  })
  it('sin texto, solo la imagen', async () => {
    const share = vi.fn(async () => {})
    await compartir(IMAGEN, '  ', { share })
    expect(share).toHaveBeenCalledWith({ files: [IMAGEN] })
  })
  it('cerrar el menú no es una falla; lo demás sí', async () => {
    const con = (name: string) => ({ share: async () => Promise.reject(Object.assign(new Error(), { name })) })
    expect(await compartir(IMAGEN, '', con('AbortError'))).toBe('cancelado')
    expect(await compartir(IMAGEN, '', con('NotAllowedError'))).toBe('no_se_pudo')
  })
  it('solo si el teléfono acepta imágenes', () => {
    const share = async () => {}
    expect(puedeCompartir(IMAGEN, { share, canShare: () => true })).toBe(true)
    expect(puedeCompartir(IMAGEN, { share, canShare: () => false })).toBe(false)
    expect(puedeCompartir(IMAGEN, { share })).toBe(false)
    expect(puedeCompartir(IMAGEN, {})).toBe(false)
  })
})

describe('textos y dirección', () => {
  it('qué foto falta', async () => {
    const una = (await crearPublicarCelular(conPieza([cruda(1, [item(1, null)])])).cargar([1])).ofertas
    const combo = (await crearPublicarCelular(conPieza([cruda(1, [item(1, null), item(2, null)])])).cargar([1])).ofertas
    expect(tituloSinFoto([{ nombre: 'Yerba' }], una)).toBe('Este producto no tiene foto')
    expect(tituloSinFoto([{ nombre: 'Yerba' }], combo)).toBe('Yerba no tiene foto')
    expect(tituloSinFoto([{ nombre: 'Yerba' }, { nombre: 'Azúcar' }], combo)).toBe('2 productos no tienen foto')
  })
  it('cuánto cupo queda', () => {
    expect([textoCupo(null), textoCupo({ usados: 3, total: 30 }), textoCupo({ usados: 29, total: 30 }), textoCupo({ usados: 31, total: 30 })]).toEqual(['', ' · quedan 27 hoy', ' · queda 1 hoy', ' · no quedan hoy'])
  })
  it('las ofertas de la dirección: de 1 a 6, sin repetir', () => {
    expect(idsDe('3,1')).toEqual([3, 1])
    for (const mal of [undefined, '', '1,1', '1,x', '0', '1,2,3,4,5,6,7']) expect(idsDe(mal)).toBeNull()
  })
  it('lo que se estaba armando vuelve, por oferta', () => {
    const b = crearBorradores()
    b.guardar([1, 2], { texto: 'mío', diseno: 3 })
    expect(b.leer([1, 2])).toEqual({ texto: 'mío', diseno: 3 })
    expect(b.leer([1])).toBeUndefined()
    b.guardar([1], { diseno: 2 })
    expect(b.leer([1])).toEqual({ diseno: 2 })
    b.olvidar()
    expect(b.leer([1, 2])).toBeUndefined()
  })
})
