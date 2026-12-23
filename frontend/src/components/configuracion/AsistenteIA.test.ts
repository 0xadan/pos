// T-DIS-16 (ADR 0079). RF-82 (el asistente necesita `ia_module_enabled` y `asistente_enabled`), RN-21 (PIN del Dueño)
// y RNF-04 (la clave nunca se muestra): sección «Asistente e IA» de Configuración. Se prueba el HTML inicial
// (`render` de svelte/server); cargar y borrar la clave con PIN y prender el asistente van en
// e2e/configuracion-asistente.spec.ts. También fija el orden de «Caja y teclas» y «Cuentas de cobro» (título arriba).
import { readFileSync } from 'node:fs'
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import AsistenteIA from './AsistenteIA.svelte'
import ClaveIA from './ClaveIA.svelte'
import type { Configuracion, FlagCatalogo } from '../../lib/configuracionApi'
import type { ClienteIA, EstadoClaveIA } from '../../lib/iaApi'

const VALORES = { ia_module_enabled: true, asistente_enabled: false }

function flags(editables: string[], valores: Record<string, unknown> = VALORES, pendienteReinicio = false): Configuracion['flags'] {
  const catalogo: FlagCatalogo[] = Object.keys(VALORES).map((clave) => ({ clave, etapa: 'PC-5', editable: editables.includes(clave), aplica: 'reinicio' }))
  return { huella: 'h1', pendienteReinicio, valores, catalogo }
}

const iaFalsa = (): ClienteIA => ({ estado: vi.fn(), guardarClave: vi.fn(), borrarClave: vi.fn() })
const html = (f: Configuracion['flags'], conClave = false) =>
  render(AsistenteIA, { props: { flags: f, guardar: vi.fn(), clave: conClave ? { ia: iaFalsa(), pedirPin: vi.fn() } : undefined } }).body
const htmlClave = (inicial: EstadoClaveIA) => render(ClaveIA, { props: { ia: iaFalsa(), pedirPin: vi.fn(), inicial } }).body

describe('Asistente e IA: interruptor del asistente (RF-82)', () => {
  it('un solo interruptor «Usar el asistente con IA»: apagado si falta alguna de las dos llaves', () => {
    const h = html(flags(['ia_module_enabled', 'asistente_enabled']))
    expect(h).toContain('data-testid="flag-asistente_enabled"')
    expect(h).toContain('Usar el asistente con IA')
    expect(h).not.toMatch(/<input[^>]*checked/)
  })

  it('marcado si las dos llaves están prendidas', () => {
    const h = html(flags(['asistente_enabled'], { ia_module_enabled: true, asistente_enabled: true }))
    expect(h).toMatch(/<input[^>]*type="checkbox"[^>]*checked/)
  })

  it('no lo dibuja si ninguna llave es editable', () => {
    expect(html(flags([]))).not.toContain('flag-asistente_enabled')
  })

  it('«Guardar» arranca inactivo hasta que se cambia algo', () => {
    expect(html(flags(['ia_module_enabled', 'asistente_enabled']))).toMatch(/<button[^>]*aria-label="Guardar · PIN"[^>]*disabled/)
  })

  it('con un cambio pendiente de reinicio muestra el aviso', () => {
    expect(html(flags(['asistente_enabled'], VALORES, true))).toContain('Se aplica al reiniciar el programa.')
  })
})

describe('Asistente e IA: clave de la IA (RN-21, RNF-04)', () => {
  it('sin el Dueño (sin `clave`) no hay tarjeta de la clave', () => {
    expect(html(flags(['ia_module_enabled']))).not.toContain('data-testid="ia-clave"')
  })

  it('con el Dueño dibuja la tarjeta «Clave de la IA»', () => {
    const h = html(flags(['ia_module_enabled']), true)
    expect(h).toContain('data-testid="ia-clave"')
    expect(h).toContain('Clave de la IA')
  })

  it('cargada: «✓ Clave cargada», Cambiar y Borrar, y ningún campo con la clave', () => {
    const h = htmlClave('configurada')
    expect(h).toContain('✓ Clave cargada')
    expect(h).toContain('Cambiar clave')
    expect(h).toContain('Borrar clave')
    expect(h).not.toContain('Cargar clave')
    expect(h).not.toContain('id="ia-clave-campo"')
  })

  it('sin clave: «✕ Sin clave» y solo Cargar', () => {
    const h = htmlClave('falta')
    expect(h).toContain('✕ Sin clave')
    expect(h).toContain('Cargar clave')
    expect(h).not.toContain('Borrar clave')
  })

  it('dañada: avisa y deja cambiarla o borrarla', () => {
    const h = htmlClave('danada')
    expect(h).toContain('! No se puede leer')
    expect(h).toContain('Cambiar clave')
    expect(h).toContain('Borrar clave')
  })

  it('el campo de la clave es tipo password, sin autocompletar ni store (fuente)', () => {
    // Sin los comentarios (el de arriba nombra localStorage para decir que no se usa).
    const fuente = readFileSync(new URL('./ClaveIA.svelte', import.meta.url), 'utf8').replace(/^\s*\/\/.*$/gm, '')
    expect(fuente).toMatch(/type="password"/)
    expect(fuente).toMatch(/autocomplete="off"/)
    expect(fuente).not.toMatch(/localStorage|sessionStorage|stores\//)
  })
})

describe('Configuración: el título de la sección queda arriba (T-DIS-16)', () => {
  const vista = readFileSync(new URL('../../views/Configuracion.svelte', import.meta.url), 'utf8')
  const rama = (id: string) => {
    const desde = vista.indexOf(`seccion === '${id}'`)
    return vista.slice(desde, vista.indexOf('{:else', desde + 1))
  }

  it('«Caja y teclas»: Atajos antes de «Lector y búsqueda»', () => {
    const r = rama('caja-y-teclas')
    expect(r.indexOf('<Atajos')).toBeGreaterThan(-1)
    expect(r.indexOf('<FlagsCaja')).toBeGreaterThan(r.indexOf('<Atajos'))
  })

  it('«Cuentas de cobro»: la lista antes de «Cobro con Mercado Pago»', () => {
    const r = rama('cuentas-de-cobro')
    expect(r.indexOf('<CuentasCobro')).toBeGreaterThan(-1)
    expect(r.indexOf('<FlagsCobros')).toBeGreaterThan(r.indexOf('<CuentasCobro'))
  })
})
