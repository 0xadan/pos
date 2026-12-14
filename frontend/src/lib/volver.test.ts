// T-DIS-06, revisión F4: Esc y Alt+V cierran los modales de gestión del mismo modo. El bloqueo de atajos del navegador
// (RNF-16) cancela Alt+V siempre, así que «otro oyente ya la usó» no puede ser solo `defaultPrevented`.
import { describe, expect, it, vi } from 'vitest'
import { teclaUsada, usarTecla } from './volver'

vi.mock('../teclado/instalar', () => ({ bloqueadaPorNavegador: (ev: { bloqueada?: boolean }) => ev.bloqueada === true }))

function ev(p: { defaultPrevented?: boolean; bloqueada?: boolean } = {}) {
  const e = { defaultPrevented: p.defaultPrevented ?? false, bloqueada: p.bloqueada ?? false, preventDefault: vi.fn() }
  e.preventDefault.mockImplementation(() => (e.defaultPrevented = true))
  return e as unknown as KeyboardEvent
}

describe('teclaUsada / usarTecla', () => {
  it('sin cancelar: libre', () => expect(teclaUsada(ev())).toBe(false))
  it('cancelada por otro oyente (Esc): usada', () => expect(teclaUsada(ev({ defaultPrevented: true }))).toBe(true))
  it('cancelada solo por el bloqueo del navegador (Alt+V): libre', () =>
    expect(teclaUsada(ev({ defaultPrevented: true, bloqueada: true }))).toBe(false))
  it('usarTecla la marca aunque el bloqueo ya la hubiera cancelado', () => {
    const e = ev({ defaultPrevented: true, bloqueada: true })
    usarTecla(e)
    expect(teclaUsada(e)).toBe(true)
    const f = ev()
    usarTecla(f)
    expect(f.preventDefault).toHaveBeenCalled()
    expect(teclaUsada(f)).toBe(true)
  })
})
