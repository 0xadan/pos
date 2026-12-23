// RF-17, CU-03, CP-54, RN-24 (plan T-PC6-01, tanda 3): HTML inicial de «Subir lista» con `render` de svelte/server.
// La elección del archivo, la lectura y los errores por código van en Playwright (e2e/compras-listas.spec.ts, tanda 5)
// y en stores/lista.svelte.test.ts.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import { destinoLectura } from '../../lib/compra'
import type { ClienteListas } from '../../lib/listasApi'
import type { ClienteEAN } from '../../lib/ean'
import type { ClienteProductos } from '../../lib/productosApi'
import SubirLista from './SubirLista.svelte'

// `stores/ruta.svelte` lee `location` al importarse; en el entorno de Node no existe.
vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/compras/listas/subir' } })
})

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

describe('SubirLista (HTML inicial)', () => {
  const cliente: ClienteListas = { leer: vi.fn(), confirmar: vi.fn(), comparar: vi.fn() }
  const h = render(SubirLista, {
    props: {
      proveedores: [],
      categorias: [],
      listasApi: cliente,
      productosApi: {} as ClienteProductos,
      eanApi: {} as ClienteEAN,
      alAbrirAlta: () => {},
    },
  }).body
  const t = texto(h)

  it('título, «Volver» y sin «Leer la lista» hasta elegir un archivo', () => {
    expect(t).toContain('Leer una lista con IA')
    expect(t).toContain('Volver')
    expect(h).not.toContain('data-testid="leer-lista"')
  })

  it('«Elegir un archivo» PDF/JPG/PNG de hasta 10 MB y el aviso de Google', () => {
    expect(t).toContain('Elegir un archivo')
    expect(t).toContain('PDF, JPG o PNG de hasta 10 MB.')
    expect(t).toContain('El archivo se manda a Gemini para leerlo.')
    expect(h).toContain('data-testid="lista-sin-archivo"')
    expect(h).toContain('accept="application/pdf,image/jpeg,image/png"')
  })
})

describe('Lector de códigos en las listas (RN-15)', () => {
  it('en la comparación y en subir/revisar se ignora; solo «Elegir producto» y el alta lo reciben', () => {
    const base = { pestana: 'listas' as const, altaAbierta: false, confirmacionAbierta: false }
    expect(destinoLectura({ ...base })).toBe('ignorar')
    expect(destinoLectura({ ...base, elegirProductoAbierto: true })).toBe('buscar_boleta')
    expect(destinoLectura({ ...base, altaAbierta: true })).toBe('alta_producto')
    expect(destinoLectura({ ...base, confirmacionAbierta: true })).toBe('ignorar')
  })
})
