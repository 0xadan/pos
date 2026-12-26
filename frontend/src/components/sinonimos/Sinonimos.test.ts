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
  const api = { listar: vi.fn(), crear: vi.fn(), activar: vi.fn(), desactivar: vi.fn(), quitar: vi.fn() }
  return render(Sinonimos, { props: { sinonimosApi: api, categorias: CATS, rubros: RUBROS, tolerante, inicial } }).body
}

describe('Sinonimos', () => {
  it('panel con el título y la cantidad, sin cabecera propia', () => {
    const h = html([S({})])
    expect(h).toContain('Sinónimos de búsqueda · 1')
    expect(h).not.toContain('Volver a la lista')
  })

  it('fila de palabra: equivalente, «En los dos sentidos» y la llave prendida', () => {
    const h = html([S({})])
    expect(h).toContain('data-testid="sinonimo-cloro"')
    expect(h).toContain('lavandina')
    expect(h).toContain('En los dos sentidos')
    expect(h).toContain('Prendido')
    expect(h).toMatch(/role="switch"[^>]*aria-checked="true"/)
  })

  it('un solo sentido y la inactiva con la llave apagada', () => {
    const h = html([S({ termino: 'birra', equivalente: 'cerveza', ambosSentidos: false, activo: false })])
    expect(h).toContain('Solo en este sentido')
    expect(h).toContain('Apagado')
    expect(h).toMatch(/data-testid="sinonimo-alternar-birra"/)
    expect(h).toMatch(/data-testid="sinonimo-birra"[^>]*data-activo="false"/)
  })

  it('categoría: dice «categoría …», siempre en un sentido', () => {
    const h = html([S({ termino: 'fiambre', tipo: 'CATEGORIA', equivalente: null, categoriaId: 4, categoriaNombre: 'Fiambrería', ambosSentidos: false })])
    expect(h).toContain('categoría Fiambrería')
    expect(h).toContain('Solo en este sentido')
  })

  it('vacía: «Todavía no hay sinónimos.» y el alta sigue', () => {
    const h = html([])
    expect(h).toContain('Todavía no hay sinónimos.')
    expect(h).toContain('data-testid="sinonimos-alta"')
  })

  it('alta: campos, tipo, casilla marcada y botón', () => {
    const h = html([S({})])
    for (const t of ['Si escriben', 'Busca también', 'Palabra o categoría', 'En los dos sentidos', 'Agregar']) expect(h).toContain(t)
    expect(h).toContain('data-testid="sinonimo-ambos"')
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
