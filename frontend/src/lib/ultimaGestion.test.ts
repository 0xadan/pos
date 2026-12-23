import { describe, expect, it } from 'vitest'
import { CLAVE_ULTIMA_GESTION, guardarUltimaGestion, hrefUltimaGestion, leerUltimaGestion } from './ultimaGestion'

function memoria() {
  const m = new Map<string, string>()
  return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) }
}

describe('última pantalla de Gestión (T-DIS-15)', () => {
  it('sin nada guardado: el Dueño entra a Hoy (lienzo 64be)', () => {
    expect(hrefUltimaGestion(null, 'DUENO')).toBe('#/hoy')
  })
  it('entra a la última visitada', () => {
    expect(hrefUltimaGestion('clientes', 'DUENO')).toBe('#/clientes')
    expect(hrefUltimaGestion('configuracion', null)).toBe('#/configuracion')
  })
  it('lo vedado al Cajero no se ofrece (RN-21)', () => {
    for (const p of ['compras', 'ofertas', 'conciliacion', 'control']) expect(hrefUltimaGestion(p, 'CAJERO')).toBe('#/productos')
    expect(hrefUltimaGestion('compras', 'DUENO')).toBe('#/compras')
  })
  it('un valor roto o ajeno a Gestión cae en Hoy (Dueño)', () => {
    expect(hrefUltimaGestion('prueba-ram', 'DUENO')).toBe('#/hoy')
    expect(hrefUltimaGestion('xx', 'DUENO')).toBe('#/hoy')
  })
  it('guarda solo pantallas de Gestión', () => {
    const a = memoria()
    guardarUltimaGestion('inicio', a)
    expect(leerUltimaGestion(a)).toBeNull()
    guardarUltimaGestion('ofertas', a)
    expect(a.getItem(CLAVE_ULTIMA_GESTION)).toBe('ofertas')
    guardarUltimaGestion('prueba-teclas', a)
    expect(leerUltimaGestion(a)).toBe('ofertas')
  })
})
