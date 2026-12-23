// RF-17, CP-17, RN-24 (plan T-PC6-01, tanda 2): HTML inicial de la comparación con `render` de svelte/server (como
// gestion.test.ts). La carga, la búsqueda, los estados y los clics van en Playwright (e2e/compras-listas.spec.ts, tanda 5).
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { ClienteListas } from '../../lib/listasApi'
import ListasCorredores from './ListasCorredores.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const clienteFalso = (): ClienteListas => ({ leer: vi.fn(), confirmar: vi.fn(), comparar: vi.fn() })

describe('ListasCorredores (HTML inicial)', () => {
  const h = render(ListasCorredores, { props: { listasApi: clienteFalso(), reposicionApi: { pedidos: vi.fn(), pedido: vi.fn(), crear: vi.fn(), guardar: vi.fn() } } }).body

  it('pestañas de Compras y «Subir una lista»', () => {
    const t = texto(h)
    expect(t).toContain('Compras Reposición Pedidos Pagos Listas de precios Proveedores')
    expect(t).toContain('Subir una lista')
    expect(h).toContain('href="#/compras/listas/subir"')
  })

  it('buscador por nombre y los filtros', () => {
    expect(h).toContain('placeholder="Buscar un producto"')
    expect(h).toContain('aria-label="Buscar producto"')
    expect(texto(h)).toContain('Todos Donde hay diferencia Los que compro Más barato que lo que pagás')
  })

  it('no pide nada al renderizar en el servidor y arranca sin avisos ni vacío (está cargando)', () => {
    expect(h).not.toContain('data-testid="listas-error"')
    expect(h).not.toContain('data-testid="listas-vacia"')
    expect(h).not.toContain('data-testid="listas-hay-mas"')
  })
})
