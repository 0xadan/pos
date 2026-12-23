// Lista de grupos de precio: el filtro «Con costo nuevo» no se dibuja mientras el backend no lo dé (lib/pendientesProductos).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { PENDIENTE } from '../../lib/pendientesProductos'
import ListaGruposPrecio from './ListaGruposPrecio.svelte'

describe('ListaGruposPrecio', () => {
  it('sin el chip «Con costo nuevo» mientras esté pendiente', () => {
    expect(PENDIENTE.costoNuevo).toBe(false)
    const h = render(ListaGruposPrecio, { props: { gruposApi: { listar: async () => [] } as never } }).body
    expect(h).not.toContain('filtro-costo-nuevo')
    expect(h).not.toContain('Con costo nuevo')
  })
})
