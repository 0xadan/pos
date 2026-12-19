// RF-66, RF-92 (T-DIS-21): la ficha de proveedor es una página (no un modal). HTML inicial con `render` de
// svelte/server; el guardado y las últimas compras con datos van en e2e.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { ClienteCompras } from '../../lib/comprasApi'
import type { ClienteProveedoresABM } from '../../lib/proveedores'
import ProveedorFicha from './ProveedorFicha.svelte'

vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/compras/proveedores/nuevo' } })
})

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const props = (id: number | null) => ({ id, proveedoresApi: {} as ClienteProveedoresABM, comprasApi: {} as ClienteCompras, alGuardar: () => {} })

describe('ProveedorFicha', () => {
  it('alta: cabecera, miga, campos, impuestos segmentados y sin «Últimas compras»', () => {
    const h = render(ProveedorFicha, { props: props(null) }).body
    const t = texto(h)
    expect(t).toContain('Nuevo proveedor')
    expect(t).toMatch(/Compras\s*›\s*Proveedores\s*›\s*Ficha/)
    expect(t).toContain('Volver a proveedores')
    expect(t).toContain('Guardar')
    expect(t).toContain('Cómo pasa los precios')
    for (const s of ['Ya incluidos', '+ IVA 21 %', '+ IVA 10,5 %']) expect(t).toContain(s)
    expect(h).toContain('data-testid="prov-segmento-incluidos"')
    expect(h).not.toContain('Últimas compras')
    expect(h).not.toContain('modal-proveedor')
  })

  it('edición: aparece «Últimas compras»', () => {
    const t = texto(render(ProveedorFicha, { props: props(3) }).body)
    expect(t).toContain('Últimas compras')
  })
})
