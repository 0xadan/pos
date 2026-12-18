// RF-15, CP-76: rutas y cuerpos exactos del cliente de modelos de etiqueta. Plan T-PC6-21, tanda 3.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteModelosEtiqueta, pngABase64 } from './modelosEtiquetaApi'

function json(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function cliente(...respuestas: Response[]) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = respuestas.shift()
    if (!r) throw new Error('sin respuestas')
    return r
  })
  return { f, c: crearClienteModelosEtiqueta(crearApi({ fetch: f as unknown as typeof fetch })) }
}

const M = { id: 2, nombre: 'Oferta', clasica: false, alto_px: 200, para_pesables: false, predeterminado: false, marcas: ['nombre', 'precio'], tiene_codigo_barras: false }
const DATO = {
  etiqueta_id: 7,
  producto_id: 3,
  pesable: false,
  codigo_barras: '7790001000014',
  textos: { nombre: 'Yerba', precio: '$1.250,50', precio_kilo: '', precio_100g: '', antes: '', fecha: '18/12/2026' },
  precio_centavos: 125050,
  version: '0123456789abcdef',
}

describe('modelosEtiquetaApi', () => {
  it('listar y ver', async () => {
    const { f, c } = cliente(json(200, { modelos: [{ ...M, clasica: true, alto_px: null }, M] }), json(200, { ...M, svg: '<svg/>' }))
    const l = await c.listar()
    expect(l[0].alto_px).toBeNull()
    expect(l[1].nombre).toBe('Oferta')
    expect((await c.ver(2)).svg).toBe('<svg/>')
    expect(f.mock.calls[0][0]).toBe('/api/etiquetas/modelos')
    expect(f.mock.calls[1][0]).toBe('/api/etiquetas/modelos/2')
  })

  it('validar y subir mandan el svg', async () => {
    const { f, c } = cliente(
      json(200, { alto_px: 200, para_pesables: false, marcas: ['nombre'], tiene_codigo_barras: false, avisos: ['x'] }),
      json(201, { modelo: M, avisos: [] }),
    )
    expect((await c.validar('<svg/>')).avisos).toEqual(['x'])
    expect((await c.subir('Oferta', '<svg/>')).modelo.id).toBe(2)
    expect(f.mock.calls[0][0]).toBe('/api/etiquetas/modelos/validar')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ svg: '<svg/>' })
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).toEqual({ nombre: 'Oferta', svg: '<svg/>' })
  })

  it('predeterminado y baja son POST', async () => {
    const { f, c } = cliente(json(200, M), json(200, M))
    await c.predeterminado(2)
    await c.baja(2)
    expect(f.mock.calls[0][0]).toBe('/api/etiquetas/modelos/2/predeterminado')
    expect(f.mock.calls[1][0]).toBe('/api/etiquetas/modelos/2/baja')
    expect(f.mock.calls[1][1]?.method).toBe('POST')
  })

  it('datos y datos de un producto', async () => {
    const { f, c } = cliente(json(200, { etiquetas: [DATO] }), json(200, { ...DATO, etiqueta_id: undefined }))
    const d = await c.datos([7, 8])
    expect(d[0].precio_centavos).toBe(125050)
    expect(d[0].etiqueta_id).toBe(7)
    expect((await c.datosProducto(3)).etiqueta_id).toBeUndefined()
    expect(f.mock.calls[0][0]).toBe('/api/etiquetas/datos?ids=7,8')
    expect(f.mock.calls[1][0]).toBe('/api/productos/3/etiqueta')
  })

  it('datos pide de 1 a 20', async () => {
    const { c } = cliente()
    await expect(c.datos([])).rejects.toBeInstanceOf(ErrorApi)
    await expect(c.datos(Array.from({ length: 21 }, (_, i) => i + 1))).rejects.toMatchObject({ codigo: 'datos_invalidos' })
  })

  it('imprimirModelo manda modelo_id y las imágenes', async () => {
    const { f, c } = cliente(json(200, { impresas: [7], fallida_id: null, mensaje: '' }))
    const r = await c.imprimirModelo(2, [{ id: 7, version: 'v', png: 'AAAA' }])
    expect(r).toEqual({ impresas: [7], fallida_id: null, mensaje: '' })
    expect(f.mock.calls[0][0]).toBe('/api/etiquetas/imprimir-modelo')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ modelo_id: 2, etiquetas: [{ id: 7, version: 'v', png: 'AAAA' }] })
  })

  it('pruebas: guardada y sin guardar', async () => {
    const { f, c } = cliente(json(200, { impresa: true, repetida: false }), json(200, { impresa: false, mensaje: 'La impresora no responde. La prueba no se imprimió.' }))
    const p = { producto_id: 3, version: 'v', png: 'AAAA' }
    expect((await c.probar(2, p)).impresa).toBe(true)
    expect((await c.probarSinGuardar('<svg/>', p)).mensaje).toContain('no responde')
    expect(f.mock.calls[0][0]).toBe('/api/etiquetas/modelos/2/prueba')
    expect(f.mock.calls[1][0]).toBe('/api/etiquetas/modelos/prueba')
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).toEqual({ svg: '<svg/>', ...p })
  })

  it('un error del backend sale con su código y su texto', async () => {
    const { c } = cliente(json(400, { error: { codigo: 'svg_sin_precio', mensaje: 'A este modelo le falta el precio.' } }))
    await expect(c.validar('<svg/>')).rejects.toMatchObject({ codigo: 'svg_sin_precio', message: 'A este modelo le falta el precio.' })
  })

  it('respuesta rota = error genérico', async () => {
    const { c } = cliente(json(200, { modelos: 'no' }))
    await expect(c.listar()).rejects.toBeInstanceOf(ErrorApi)
  })

  it('pngABase64', () => {
    expect(pngABase64(new Uint8Array([72, 105]))).toBe('SGk=')
  })
})
