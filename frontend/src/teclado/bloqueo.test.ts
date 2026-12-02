// RNF-16 y sección 5, último párrafo ("Se bloquean F5, Ctrl+R, F12 y los
// atajos propios del navegador o del escritorio"); 10.2 (el kiosco se queda
// con F7, F11, F3, F6, Alt+E/Alt+F). Plan T-PC1-08 (b), "bloqueo: decidir".
// Bloquear = preventDefault (que el navegador no actúe); la tecla igual llega
// a la página. Las acciones de caja son de T-PC1-11. T-PC1-08 (b).
//
// Contrato que asumen estas pruebas (frontend/src/teclado/bloqueo.ts):
//
//   export type Decision = 'bloquear' | 'dejar'
//   export interface TeclaEvento { key: string; altKey: boolean; ctrlKey: boolean; shiftKey: boolean; metaKey: boolean }
//   export function decidir(t: TeclaEvento): Decision   // pura, sin DOM
//
// Nota 4 del plan: Espacio, Ctrl+C/V/X/A y Backspace se asumen "dejar" (los
// campos de Búsqueda de T-PC1-11 los necesitan). Tab queda "dejar" y marcado
// "a confirmar".
import { describe, expect, it } from 'vitest'
import { decidir } from './bloqueo'
import { TECLAS } from './teclasVerificar'

type Mods = { alt?: boolean; ctrl?: boolean; shift?: boolean }
function t(key: string, m: Mods = {}) {
  return { key, altKey: !!m.alt, ctrlKey: !!m.ctrl, shiftKey: !!m.shift, metaKey: false }
}
function nombre(e: ReturnType<typeof t>): string {
  return `${e.ctrlKey ? 'Ctrl+' : ''}${e.altKey ? 'Alt+' : ''}${e.shiftKey ? 'Shift+' : ''}${e.key === ' ' ? 'Espacio' : e.key}`
}

const LETRAS = 'abcdefghijklmnopqrstuvwxyz'.split('')
const DIGITOS = '0123456789'.split('')
const F = Array.from({ length: 12 }, (_, i) => `F${i + 1}`)

const BLOQUEAR = [
  // F1–F12 (F5 recarga, F7 navegación con cursor, F11 pantalla completa, F12 herramientas, F3/F6 buscar/barra).
  ...F.map((k) => t(k)),
  // Alt solo (barra de menú) y Alt + letra / dígito (menús del navegador, Alt+E/Alt+F).
  t('Alt', { alt: true }),
  ...LETRAS.map((k) => t(k, { alt: true })),
  ...DIGITOS.map((k) => t(k, { alt: true })),
  // Ctrl del navegador: recargar, cerrar, salir, imprimir, buscar, guardar, abrir,
  // ventana/pestaña nueva, barra de direcciones, código fuente, historial, descargas,
  // favoritos, buscar siguiente, zoom.
  ...'rwqpfsontluhjdg'.split('').map((k) => t(k, { ctrl: true })),
  t('+', { ctrl: true }),
  t('-', { ctrl: true }),
  t('0', { ctrl: true }),
  // Herramientas de desarrollo.
  t('I', { ctrl: true, shift: true }),
  t('J', { ctrl: true, shift: true }),
  t('C', { ctrl: true, shift: true }),
  // Recarga forzada y menú contextual por teclado.
  t('F5', { ctrl: true }),
  t('F10', { shift: true }),
  // Revisión ronda 1, ítem 3: pestañas, barra de direcciones, código fuente.
  t('Tab', { ctrl: true }),
  t('Tab', { ctrl: true, shift: true }),
  ...DIGITOS.map((k) => t(k, { ctrl: true })),
  // Revisión ronda 1, ítem 2: con Ctrl+Shift se bloquea todo salvo flechas,
  // Inicio, Fin y V. Ctrl+Shift+Supr abre "borrar datos de navegación" (se
  // llevaría la cookie de la sesión).
  t('Delete', { ctrl: true, shift: true }),
  t('Backspace', { ctrl: true, shift: true }),
  ...LETRAS.filter((k) => k !== 'v').map((k) => t(k.toUpperCase(), { ctrl: true, shift: true })),
  t('PageUp', { ctrl: true, shift: true }),
  t('PageDown', { ctrl: true, shift: true }),
  t('+', { ctrl: true, shift: true }),
  t('=', { ctrl: true }),
]

const DEJAR = [
  // Letras y dígitos solos: en Escaneo son comandos, en Búsqueda escriben.
  ...LETRAS.map((k) => t(k)),
  ...LETRAS.map((k) => t(k.toUpperCase(), { shift: true })),
  ...LETRAS.map((k) => t(k.toUpperCase())), // Bloq Mayús
  ...DIGITOS.map((k) => t(k)),
  t('*'),
  t('*', { shift: true }),
  t(','),
  t('.'),
  t('Enter'),
  t('Escape'),
  t('Backspace'),
  t('Delete'),
  t('ArrowUp'),
  t('ArrowDown'),
  t('ArrowLeft'),
  t('ArrowRight'),
  // Nota 4 del plan: se asumen "dejar".
  t(' '),
  t('c', { ctrl: true }),
  t('v', { ctrl: true }),
  t('x', { ctrl: true }),
  t('a', { ctrl: true }),
  // Modificadoras solas que no abren nada.
  t('Shift', { shift: true }),
  t('Control', { ctrl: true }),
  t('Shift', { ctrl: true, shift: true }),
  t('Control', { ctrl: true, shift: true }),
  // Ctrl+Shift que se dejan (selección y pegar sin formato en la Búsqueda).
  t('ArrowLeft', { ctrl: true, shift: true }),
  t('ArrowRight', { ctrl: true, shift: true }),
  t('ArrowUp', { ctrl: true, shift: true }),
  t('ArrowDown', { ctrl: true, shift: true }),
  t('Home', { ctrl: true, shift: true }),
  t('End', { ctrl: true, shift: true }),
  t('V', { ctrl: true, shift: true }),
]

describe('bloqueo: decidir', () => {
  it.each(BLOQUEAR.map((e) => [nombre(e), e] as const))('bloquear %s', (_n, e) => {
    expect(decidir(e)).toBe('bloquear')
  })

  it.each(DEJAR.map((e) => [nombre(e), e] as const))('dejar %s', (_n, e) => {
    expect(decidir(e)).toBe('dejar')
  })

  it('Tab: dejar (a confirmar, nota 4 del plan)', () => {
    expect(decidir(t('Tab'))).toBe('dejar')
  })

  it('es pura: misma entrada, misma salida, sin tocar el evento', () => {
    const e = Object.freeze(t('F5'))
    expect(decidir(e)).toBe('bloquear')
    expect(decidir(e)).toBe('bloquear')
  })

  it('coherente con la lista de CP-46: todo lo del grupo bloqueada, toda F y todo Alt+ se bloquea', () => {
    for (const k of TECLAS) {
      const e = { key: k.tecla, altKey: k.alt, ctrlKey: k.ctrl, shiftKey: k.shift, metaKey: false }
      if (k.grupo === 'bloqueada' || /^F\d+$/.test(k.tecla) || k.alt) {
        expect(decidir(e), k.id).toBe('bloquear')
      }
    }
  })

  it('coherente con la lista de CP-46: letras, dígitos y teclas de edición de la caja se dejan', () => {
    for (const k of TECLAS) {
      if (k.alt || k.ctrl || k.shift) continue
      if (/^F\d+$/.test(k.tecla)) continue
      const e = { key: k.tecla, altKey: false, ctrlKey: false, shiftKey: false, metaKey: false }
      expect(decidir(e), k.id).toBe('dejar')
    }
  })
})
