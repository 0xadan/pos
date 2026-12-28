// Lista de grupos de precio (RF-93; P-Grupos): el buscador y, sin chip aparte, el costo nuevo va en la fila de cada grupo.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import ListaGruposPrecio from './ListaGruposPrecio.svelte'

describe('ListaGruposPrecio', () => {
  it('tiene el buscador y no dibuja el chip «Con costo nuevo»', () => {
    const h = render(ListaGruposPrecio, { props: { gruposApi: { listar: async () => [] } as never } }).body
    expect(h).toContain('data-testid="buscar-grupos"')
    expect(h).not.toContain('filtro-costo-nuevo')
    expect(h).not.toContain('Con costo nuevo')
  })
})
