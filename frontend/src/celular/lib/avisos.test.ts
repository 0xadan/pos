// T-AND1-02: el aviso flotante se cierra al cambiar de pantalla, salvo en la vuelta que hace la propia acción.
import { afterEach, describe, expect, it, vi } from 'vitest'
import { crearAvisoFlotante, type Aviso } from './avisos'

function armar() {
  vi.useFakeTimers()
  let visto: Aviso | null = null
  const f = crearAvisoFlotante((a) => (visto = a))
  return { f, texto: () => (visto as Aviso | null)?.texto ?? null }
}

afterEach(() => vi.useRealTimers())

describe('aviso flotante', () => {
  it('sobrevive a la vuelta que sigue a la acción y se cierra en la navegación siguiente', () => {
    const a = armar()
    a.f.avisar('Producto guardado')
    vi.advanceTimersByTime(30)
    a.f.navego()
    expect(a.texto()).toBe('Producto guardado')
    vi.advanceTimersByTime(1000)
    a.f.navego()
    expect(a.texto()).toBeNull()
  })

  it('se va solo a los 5 s', () => {
    const a = armar()
    a.f.avisar('Nota guardada')
    vi.advanceTimersByTime(4999)
    expect(a.texto()).toBe('Nota guardada')
    vi.advanceTimersByTime(1)
    expect(a.texto()).toBeNull()
  })

  it('cerrarlo corta el reloj', () => {
    const a = armar()
    a.f.avisar('x', () => {})
    a.f.cerrar()
    expect(a.texto()).toBeNull()
    expect(vi.getTimerCount()).toBe(0)
  })
})
