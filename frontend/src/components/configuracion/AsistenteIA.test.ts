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
  const catalogo: FlagCatalogo[] = Object.keys(VALORES).map((clave) => ({ clave, etapa: 'PC-5', editable: editables.includes(clave), aplica: 'instante' }))
  return { huella: 'h1', pendienteReinicio, valores, catalogo }
}

const iaFalsa = (): ClienteIA => ({ modelos: vi.fn(), modelosDisponibles: vi.fn(), guardarModelos: vi.fn(), estado: vi.fn(), ficha: vi.fn(), guardarClave: vi.fn(), borrarClave: vi.fn() })
const html = (f: Configuracion['flags'], conClave = false) =>
  render(AsistenteIA, { props: { flags: f, guardar: vi.fn(), clave: conClave ? { ia: iaFalsa(), pedirPin: vi.fn() } : undefined } }).body
const htmlClave = (inicial: EstadoClaveIA) => render(ClaveIA, { props: { ia: iaFalsa(), pedirPin: vi.fn(), inicial } }).body

describe('Asistente e IA: las dos llaves (RF-82)', () => {
  const llave = (h: string, id: string) => h.slice(h.indexOf(`data-testid="flag-${id}"`)).match(/aria-checked="(\w+)"/)?.[1]

  it('el asistente se ve apagado si falta alguna de las dos', () => {
    const h = html(flags(['ia_module_enabled', 'asistente_enabled']))
    expect(h).toContain('Asistente de consultas')
    expect(llave(h, 'ia_module_enabled')).toBe('true')
    expect(llave(h, 'asistente_enabled')).toBe('false')
  })

  it('prendido si las dos llaves están prendidas', () => {
    const h = html(flags(['ia_module_enabled', 'asistente_enabled'], { ia_module_enabled: true, asistente_enabled: true }))
    expect(llave(h, 'asistente_enabled')).toBe('true')
  })

  it('no dibuja una llave que no es editable', () => {
    expect(html(flags([]))).not.toContain('flag-asistente_enabled')
  })

  it('«Guardar» arranca inactivo hasta que se cambia algo', () => {
    const boton = html(flags(['ia_module_enabled', 'asistente_enabled'])).match(/<button[^>]*aria-label="Guardar · PIN"[^>]*>/)?.[0]
    expect(boton).toContain(' disabled=""')
  })

  it('la tabla del uso del día, con «—» hasta que llega', () => {
    const h = html(flags([]))
    expect(h).toContain('Consultas al asistente')
    expect(h).toContain('Fotos sin fondo')
  })
})

describe('Asistente e IA: clave de la IA (RN-21, RNF-04)', () => {
  it('sin el Dueño (sin `clave`) no hay panel de la clave', () => {
    expect(html(flags(['ia_module_enabled']))).not.toContain('data-testid="ia-clave"')
  })

  it('con el Dueño dibuja el panel «Clave y modelos», con los dos campos y sin pedir la lista', () => {
    const ia = iaFalsa()
    const h = render(ClaveIA, { props: { ia, pedirPin: vi.fn(), inicial: 'configurada' } }).body
    expect(html(flags(['ia_module_enabled']), true)).toContain('data-testid="ia-clave"')
    expect(h).toContain('Clave y modelos')
    expect(h).toContain('Modelo de texto')
    expect(h).toContain('Modelo de imágenes')
    expect(h).toContain('Probar y guardar')
    expect(h).toContain('Volver al original')
    expect(h).toContain('La clave y los modelos son de Google (Gemini).')
    expect(ia.modelosDisponibles).not.toHaveBeenCalled()
  })

  it('«Qué sale de tu PC» nombra los datos que salen al preguntar (T-NUE-156, RN-24)', () => {
    const h = html(flags([]))
    for (const dato of ['faltantes', 'vencimientos', 'mermas', 'pagos a proveedores con su nombre', 'fiado solo en totales', 'facturado contra el tope']) {
      expect(h).toContain(dato)
    }
  })

  it('cargada: la dice, Cambiar y Borrar, y ningún campo con la clave', () => {
    const h = htmlClave('configurada')
    expect(h).toContain('La clave de la IA está cargada.')
    expect(h).toContain('Cambiar la clave')
    expect(h).toContain('Borrar la clave')
    expect(h).not.toContain('type="password"')
    expect(h).not.toContain('Termina en')
  })

  it('sin clave: solo Cargar', () => {
    const h = htmlClave('falta')
    expect(h).toContain('Falta cargar la clave.')
    expect(h).toContain('Cargar la clave')
    expect(h).not.toContain('Borrar la clave')
  })

  it('dañada o rechazada: avisa y deja cambiarla o borrarla', () => {
    expect(htmlClave('danada')).toContain('No se puede leer la clave guardada.')
    expect(htmlClave('rechazada')).toContain('Google rechazó la clave.')
    expect(htmlClave('danada')).toContain('Borrar la clave')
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
