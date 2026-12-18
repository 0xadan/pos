// RF-17, CP-17, RN-24 (plan T-PC6-01, tanda 2): HTML inicial de la comparación con `render` de svelte/server (como
// gestion.test.ts). La carga, la búsqueda, los estados y los clics van en Playwright (e2e/compras-listas.spec.ts, tanda 5).
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { ClienteListas } from '../../lib/listasApi'
import ListasCorredores from './ListasCorredores.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const clienteFalso = (): ClienteListas => ({ leer: vi.fn(), confirmar: vi.fn(), comparar: vi.fn() })

describe('ListasCorredores (HTML inicial)', () => {
  const h = render(ListasCorredores, { props: { listasApi: clienteFalso() } }).body

  it('título, miga, «Volver a Proveedores» y «+ Subir lista»', () => {
    const t = texto(h)
    expect(t).toContain('Listas de corredores')
    expect(t).toContain('Compras › Proveedores › Listas de corredores')
    expect(t).toContain('Volver a Proveedores')
    expect(t).toContain('+ Subir lista')
    expect(h).toContain('href="#/compras/listas/subir"')
    expect(h).toContain('href="#/compras/proveedores"')
  })

  it('buscador por nombre y las seis columnas', () => {
    expect(h).toContain('placeholder="Nombre del producto"')
    expect(h).toContain('aria-label="Buscar producto"')
    expect(texto(h)).toContain('Producto Proveedor Presentación Por unidad Desde Diferencia')
  })

  it('no pide nada al renderizar en el servidor y arranca sin avisos ni vacío (está cargando)', () => {
    expect(h).not.toContain('data-testid="listas-error"')
    expect(h).not.toContain('data-testid="listas-vacia"')
    expect(h).not.toContain('data-testid="listas-hay-mas"')
  })
})
