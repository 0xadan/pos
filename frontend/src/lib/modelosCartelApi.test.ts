// RF-16 (T-DIS-14, ADR 0078): rutas exactas del cliente de modelos de cartel y `modelo_id` al imprimir un cartel.
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { crearClienteCarteles } from './cartelesApi'
import { crearClienteModelosCartel } from './modelosCartelApi'

function json(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function falso(...respuestas: Response[]) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = respuestas.shift()
    if (!r) throw new Error('sin respuestas')
    return r
  })
  return { f, ft: f as unknown as typeof fetch }
}

const M = { id: 3, nombre: 'Estrella', alto_px: 800, activo: true, marcas: ['nombre', 'precio'], tiene_codigo_barras: false }

describe('modelosCartelApi', () => {
  it('listar, ver, validar, subir y baja', async () => {
    const { f, ft } = falso(
      json(200, { modelos: [M] }),
      json(200, { ...M, svg: '<svg/>' }),
      json(200, { alto_px: 800, marcas: ['precio'], tiene_codigo_barras: true, avisos: ['ojo'] }),
      json(201, { modelo: M, avisos: [] }),
      json(200, { ...M, activo: false }),
    )
    const c = crearClienteModelosCartel(crearApi({ fetch: ft }))
    expect(await c.listar()).toEqual([M])
    expect((await c.ver(3)).svg).toBe('<svg/>')
    expect(await c.validar('<svg/>')).toEqual({ alto_px: 800, marcas: ['precio'], tiene_codigo_barras: true, avisos: ['ojo'] })
    expect((await c.subir('Estrella', '<svg/>')).modelo).toEqual(M)
    expect((await c.baja(3)).activo).toBe(false)
    expect(f.mock.calls.map((x) => `${x[1]?.method} ${String(x[0])}`)).toEqual([
      'GET /api/carteles/modelos',
      'GET /api/carteles/modelos/3',
      'POST /api/carteles/modelos/validar',
      'POST /api/carteles/modelos',
      'POST /api/carteles/modelos/3/baja',
    ])
    expect(JSON.parse(String(f.mock.calls[3][1]?.body))).toEqual({ nombre: 'Estrella', svg: '<svg/>' })
  })

  it('probar: el PNG va en base64', async () => {
    const { f, ft } = falso(json(200, { impresa: true, repetida: false }), json(200, { impresa: false, mensaje: 'La impresora no responde.' }))
    const c = crearClienteModelosCartel(crearApi({ fetch: ft }))
    expect(await c.probar(3, new Uint8Array([1, 2, 3]))).toEqual({ impresa: true, repetida: false })
    expect(await c.probarSinGuardar('<svg/>', new Uint8Array([4]))).toEqual({ impresa: false, mensaje: 'La impresora no responde.' })
    expect(f.mock.calls[0][0]).toBe('/api/carteles/modelos/3/prueba')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ png: 'AQID' })
    expect(f.mock.calls[1][0]).toBe('/api/carteles/modelos/prueba')
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).toEqual({ svg: '<svg/>', png: 'BA==' })
  })

  it('un id inválido no sale a la red', async () => {
    const { f, ft } = falso()
    const c = crearClienteModelosCartel(crearApi({ fetch: ft }))
    await expect(c.ver(0)).rejects.toMatchObject({ codigo: 'datos_invalidos' })
    expect(f).not.toHaveBeenCalled()
  })

  it('imprimir un cartel con modelo subido manda modelo_id', async () => {
    const { f, ft } = falso(json(201, { id: 9, oferta_id: 5, modelo_cartel_id: 3, estado: 'IMPRESA' }))
    const c = crearClienteCarteles(crearApi({ fetch: ft }), ft)
    const r = await c.imprimir(new Blob([]), { copias: 2, ofertaId: 5, version: '0123456789abcdef', modeloId: 3 })
    expect(r.modelo_cartel_id).toBe(3)
    expect(f.mock.calls[0][0]).toBe('/api/carteles/imprimir?copias=2&oferta_id=5&version=0123456789abcdef&modelo_id=3')
  })
})
