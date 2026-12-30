// T-AND1-02 tanda 2 (ajustes 11 y 14 del plan). RF-23: apiCelular expone «pedir» con plazo propio y aviso del estado
// HTTP, y «fetch» con la llave del Dueño (para las fotos).
//
// Contrato (frontend/src/celular/lib/apiCelular.ts), además de lo que ya tiene:
//   pedir<T>(metodo, ruta, cuerpo?, opciones?: { esperaMs?: number; alEstado?: (estado: number) => void }): Promise<T>
//   fetch(url: string, init?: RequestInit): Promise<Response>   // agrega X-Pos-Llave
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { crearApiCelular } from './apiCelular'

const json = (estado: number, cuerpo: unknown) => new Response(JSON.stringify(cuerpo), { status: estado })

/** Un servidor que no contesta: solo termina si cortan el pedido. */
const colgado = (_url: RequestInfo | URL, init?: RequestInit) =>
  new Promise<Response>((_, no) => init?.signal?.addEventListener('abort', () => no(new DOMException('corte', 'AbortError'))))

const armar = (f: typeof fetch) => crearApiCelular({ fetch: f, alNoVinculado: () => {} })

describe('plazo del pedido', () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => void vi.useRealTimers())

  it.each([
    ['sin plazo propio corta a los 8 s', undefined, 8_000],
    ['imprimir corta a los 15 s', { esperaMs: 15_000 }, 15_000],
  ])('%s', async (_que, opciones, plazo) => {
    const api = armar(colgado as typeof fetch)
    let fin: string | null = null
    void api.pedir('POST', '/api/etiquetas/imprimir', { ids: [1] }, opciones).catch((e: { codigo: string }) => (fin = e.codigo))
    await vi.advanceTimersByTimeAsync(plazo - 1)
    expect(fin).toBeNull()
    await vi.advanceTimersByTimeAsync(1)
    expect(fin).toBe('sin_conexion')
  })
})

describe('estado y llave', () => {
  it('alEstado recibe el 201 o el 200 (alta nueva o repetida)', async () => {
    const estados: number[] = []
    const respuestas = [json(201, { etiqueta_id: 1 }), json(200, { etiqueta_id: 1 })]
    const api = armar((async () => respuestas.shift()!) as typeof fetch)
    for (let i = 0; i < 2; i++) await api.pedir('POST', '/api/celular/productos', {}, { alEstado: (e) => estados.push(e) })
    expect(estados).toEqual([201, 200])
  })

  it('fetch lleva la llave del Dueño, y sin Dueño no lleva ninguna', async () => {
    const llaves: Array<string | null> = []
    const api = armar((async (url: RequestInfo | URL, init?: RequestInit) => {
      llaves.push(new Headers(init?.headers).get('X-Pos-Llave'))
      return String(url) === '/api/celular/operador'
        ? json(200, { operador: { usuario_id: 1, nombre: 'Adán', rol: 'DUENO' }, llave: 'llave-del-duenio' })
        : new Response('x')
    }) as typeof fetch)
    await api.fetch('/api/productos/1/foto')
    await api.entrar(1, '1234')
    await api.fetch('/api/productos/1/foto')
    expect(llaves).toEqual([null, null, 'llave-del-duenio'])
  })
})
