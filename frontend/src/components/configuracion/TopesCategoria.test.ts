// Auditoría 2026-12-26, U-142 (RF-11, RF-70): en «Cambiar los topes» la categoría se escribía a mano y arriba quedaba
// una raya suelta. La ventana se prueba abierta (`render` de svelte/server no hace clics).
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import TopesCategoria from './TopesCategoria.svelte'

const html = () => render(TopesCategoria, { props: { pedirPin: vi.fn(), ventanaAbierta: true } }).body

describe('Cambiar los topes', () => {
  it('la categoría se elige de una lista, de la A a la K', () => {
    const lista = /<select[^>]*id="tope-categoria"[^>]*>([\s\S]*?)<\/select>/.exec(html())?.[1] ?? ''
    const valores = [...lista.matchAll(/<option[^>]*value="([^"]*)"/g)].map((m) => m[1])
    expect(valores).toEqual(['', ...'ABCDEFGHIJK'])
  })
  it('sin topes cargados no dibuja una lista vacía (la raya suelta)', () => {
    expect(html()).not.toContain('<ul')
  })
})
