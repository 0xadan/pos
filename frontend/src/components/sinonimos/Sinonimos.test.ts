// RF-87, T-PC5-11: pantalla «Sinónimos de búsqueda». Se prueba el HTML inicial (`render` de svelte/server, el
// entorno de Vitest es node); alta, errores por campo y activar/desactivar están en `lib/sinonimosVista.test.ts`
// con API falsa y en e2e/sinonimos.spec.ts.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import Sinonimos from './Sinonimos.svelte'
import type { Categoria, Rubro } from '../../lib/productosApi'
import type { Sinonimo } from '../../lib/sinonimosApi'

const RUBROS: Rubro[] = [{ id: 1, nombre: 'Fiambrería', activo: true }]
const CATS: Categoria[] = [
  { id: 4, rubroId: 1, nombre: 'Fiambrería', margenObjetivoPb: 0, activo: true, controlaStock: false },
  { id: 5, rubroId: 1, nombre: 'Baja', margenObjetivoPb: 0, activo: false, controlaStock: false },
]
const S = (p: Partial<Sinonimo>): Sinonimo => ({ id: 1, termino: 'cloro', tipo: 'PALABRA', equivalente: 'lavandina', categoriaId: null, categoriaNombre: null, ambosSentidos: true, activo: true, ...p })

function html(inicial: Sinonimo[], tolerante: boolean | null = true): string {
  const api = { listar: vi.fn(), crear: vi.fn(), activar: vi.fn(), desactivar: vi.fn() }
  return render(Sinonimos, { props: { sinonimosApi: api, categorias: CATS, rubros: RUBROS, tolerante, alVolver: vi.fn(), inicial } }).body
}

describe('Sinonimos', () => {
  it('cabecera con miga y «Volver a la lista»', () => {
    const h = html([S({})])
    expect(h).toContain('Sinónimos de búsqueda')
    expect(h).toContain('Volver a la lista')
    expect(h).toContain('href="#/productos"')
  })

  it('fila de palabra: sentido ↔, equivalente, «✓ Activo» y «Desactivar»', () => {
    const h = html([S({})])
    expect(h).toContain('data-testid="sinonimo-cloro"')
    expect(h).toContain('↔')
    expect(h).toContain('en los dos sentidos')
    expect(h).toContain('lavandina')
    expect(h).toContain('✓ Activo')
    expect(h).toMatch(/data-testid="sinonimo-alternar-cloro"[^>]*>Desactivar</)
  })

  it('un solo sentido va con → y la inactiva con «Inactivo», «Activar» y tinta-2', () => {
    const h = html([S({ termino: 'birra', equivalente: 'cerveza', ambosSentidos: false, activo: false })])
    expect(h).toContain('en un solo sentido')
    expect(h).toContain('Inactivo')
    expect(h).toMatch(/data-testid="sinonimo-alternar-birra"[^>]*>Activar</)
    expect(h).toMatch(/data-testid="sinonimo-birra"[^>]*>/)
    expect(h).toContain('text-tinta-2')
  })

  it('categoría: cuadradito del rubro e insignia «Categoría», siempre →', () => {
    const h = html([S({ termino: 'fiambre', tipo: 'CATEGORIA', equivalente: null, categoriaId: 4, categoriaNombre: 'Fiambrería', ambosSentidos: false })])
    expect(h).toContain('bg-rubro-fiambreria')
    expect(h).toContain('Categoría</span>')
    expect(h).toContain('en un solo sentido')
  })

  it('vacía: «Todavía no hay sinónimos.» y el pie de alta sigue', () => {
    const h = html([])
    expect(h).toContain('Todavía no hay sinónimos.')
    expect(h).toContain('data-testid="sinonimos-alta"')
  })

  it('pie de alta: segmentado, campos, casilla marcada y botón', () => {
    const h = html([S({})])
    for (const t of ['Nuevo sinónimo', 'Otra palabra', 'Una categoría', 'Palabra', 'Equivale a', 'En los dos sentidos', 'Agregar sinónimo']) expect(h).toContain(t)
    expect(h).toMatch(/<input[^>]*type="checkbox"[^>]*checked[^>]*data-testid="sinonimo-ambos"/)
    expect(h).toContain('data-testid="sinonimo-termino"')
    expect(h).toContain('data-testid="sinonimo-equivalente"')
    expect(h).not.toContain('data-testid="sinonimo-error"')
  })

  it('aviso ámbar solo con la búsqueda tolerante apagada', () => {
    expect(html([S({})], false)).toContain('Los sinónimos no se usan: la búsqueda tolerante está apagada.')
    expect(html([S({})], true)).not.toContain('Los sinónimos no se usan')
    expect(html([S({})], null)).not.toContain('Los sinónimos no se usan')
  })
})
