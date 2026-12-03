// RF-20 y criterio Acepta A1 de T-PC1-09 (sin turno la caja ofrece F),
// sección 5 (F «Fondo fijo (apertura)»; Esc / Alt+V «Volver a ventas /
// cancelar modal»), RN-15 (en modo Modal las letras no son comandos: van al
// campo), C5 (el modal no se abre solo) y CP-46 (la F, ya capturada en
// T-PC1-08, recibe su acción de caja). Los modos formales y config/atajos.json
// llegan en T-PC1-11. Lógica pura, sin DOM. T-PC1-09.
//
// Contrato que asumen estas pruebas (frontend/src/teclado/caja.ts):
//
//   export type AccionCaja =
//     'abrir_modal' | 'confirmar' | 'cancelar' | 'reintentar' | 'cerrar_aviso' | 'ninguna'
//   export interface TeclaCaja extends EventoTecla { repeat: boolean }   // EventoTecla de ./teclasVerificar
//   export interface ContextoCaja {
//     turno: 'cargando' | 'sin_turno' | 'abierto' | 'error'
//     modalAbierto: boolean
//     enviando: boolean        // la apertura espera respuesta del backend
//     aviso?: boolean          // hay un aviso visible (p. ej. «La caja ya está abierta.»)
//   }
//   export function accionCaja(t: TeclaCaja, ctx: ContextoCaja): AccionCaja
//
// Reglas: sin modal, F (f o F: Shift o Bloq Mayús) sin Ctrl/Alt/Meta y sin
// repetición abre el modal solo con turno 'sin_turno'. Con el modal: Enter
// (sin repetición y sin estar enviando) confirma; Esc y Alt+V cancelan salvo
// mientras espera la respuesta (F4 ronda 1); el resto ('f' incluida) no es
// comando. Sin modal: con turno 'error', Enter o F reintentan la lectura; con
// un aviso visible, Esc lo cierra (F4 ronda 1).
import { describe, expect, it } from 'vitest'
import { accionCaja, type ContextoCaja, type TeclaCaja } from './caja'

type Mods = { alt?: boolean; ctrl?: boolean; shift?: boolean; meta?: boolean; repeat?: boolean }
function t(key: string, m: Mods = {}): TeclaCaja {
  return { key, altKey: !!m.alt, ctrlKey: !!m.ctrl, shiftKey: !!m.shift, metaKey: !!m.meta, repeat: !!m.repeat }
}

const SIN_TURNO: ContextoCaja = { turno: 'sin_turno', modalAbierto: false, enviando: false }
const MODAL: ContextoCaja = { turno: 'sin_turno', modalAbierto: true, enviando: false }

describe('accionCaja: F abre sin turno', () => {
  it('f', () => {
    expect(accionCaja(t('f'), SIN_TURNO)).toBe('abrir_modal')
  })
  it('F con Bloq Mayús (sin Shift)', () => {
    expect(accionCaja(t('F'), SIN_TURNO)).toBe('abrir_modal')
  })
  it('Shift+F', () => {
    expect(accionCaja(t('F', { shift: true }), SIN_TURNO)).toBe('abrir_modal')
  })
})

describe('accionCaja: F ignorada', () => {
  const casos: Array<[string, TeclaCaja, ContextoCaja]> = [
    ['con turno abierto', t('f'), { ...SIN_TURNO, turno: 'abierto' }],
    ['mientras carga el estado del turno', t('f'), { ...SIN_TURNO, turno: 'cargando' }],
    ['tecla mantenida (repeat)', t('f', { repeat: true }), SIN_TURNO],
    ['Ctrl+F (buscar del navegador)', t('f', { ctrl: true }), SIN_TURNO],
    ['Ctrl+Shift+F', t('F', { ctrl: true, shift: true }), SIN_TURNO],
    ['Alt+F', t('f', { alt: true }), SIN_TURNO],
    ['Meta+F', t('f', { meta: true }), SIN_TURNO],
    ['F2 (arqueo, T-PC1-18)', t('F2'), SIN_TURNO],
    ['otra letra', t('g'), SIN_TURNO],
    ['Enter sin modal', t('Enter'), SIN_TURNO],
    ['Esc sin modal', t('Escape'), SIN_TURNO],
  ]
  for (const [nombre, tecla, ctx] of casos) {
    it(nombre, () => {
      expect(accionCaja(tecla, ctx)).toBe('ninguna')
    })
  }
})

describe('accionCaja: modal', () => {
  it('Enter confirma', () => {
    expect(accionCaja(t('Enter'), MODAL)).toBe('confirmar')
  })
  it('Esc cancela', () => {
    expect(accionCaja(t('Escape'), MODAL)).toBe('cancelar')
  })
  it('Alt+V cancela (también con Bloq Mayús)', () => {
    expect(accionCaja(t('v', { alt: true }), MODAL)).toBe('cancelar')
    expect(accionCaja(t('V', { alt: true }), MODAL)).toBe('cancelar')
  })
  it('V sin Alt no cancela (va al campo)', () => {
    expect(accionCaja(t('v'), MODAL)).toBe('ninguna')
  })
  it('f y otras letras no son comandos (van al campo)', () => {
    for (const k of ['f', 'F', 'a', 'x', '1', '0', ',', '.', 'Backspace']) {
      expect(accionCaja(t(k), MODAL), k).toBe('ninguna')
    }
  })
  it('Enter mientras espera respuesta no confirma dos veces', () => {
    expect(accionCaja(t('Enter'), { ...MODAL, enviando: true })).toBe('ninguna')
  })
  it('Enter mantenido no confirma de nuevo', () => {
    expect(accionCaja(t('Enter', { repeat: true }), MODAL)).toBe('ninguna')
  })
  it('con el modal abierto la F no vuelve a abrirlo', () => {
    expect(accionCaja(t('f'), MODAL)).not.toBe('abrir_modal')
  })
})

// F4 ronda 1: con la apertura en vuelo el modal no se cierra (el resultado
// tiene que verse: si falla, el cajero corrige sin volver a abrir).
describe('accionCaja: modal esperando respuesta', () => {
  const ENVIANDO: ContextoCaja = { ...MODAL, enviando: true }
  it('Esc no cancela', () => {
    expect(accionCaja(t('Escape'), ENVIANDO)).toBe('ninguna')
  })
  it('Alt+V no cancela', () => {
    expect(accionCaja(t('v', { alt: true }), ENVIANDO)).toBe('ninguna')
    expect(accionCaja(t('V', { alt: true }), ENVIANDO)).toBe('ninguna')
  })
})

// F4 ronda 1: si no se pudo leer el turno, Enter o F reintentan (no solo el
// toque en «Reintentar»).
describe('accionCaja: reintentar la lectura del turno', () => {
  const ERROR: ContextoCaja = { ...SIN_TURNO, turno: 'error' }
  it('Enter reintenta', () => {
    expect(accionCaja(t('Enter'), ERROR)).toBe('reintentar')
  })
  it('F reintenta (f, Bloq Mayús, Shift+F); no abre el modal', () => {
    expect(accionCaja(t('f'), ERROR)).toBe('reintentar')
    expect(accionCaja(t('F'), ERROR)).toBe('reintentar')
    expect(accionCaja(t('F', { shift: true }), ERROR)).toBe('reintentar')
  })
  const ignoradas: Array<[string, TeclaCaja]> = [
    ['Enter mantenido', t('Enter', { repeat: true })],
    ['F mantenida', t('f', { repeat: true })],
    ['Ctrl+F', t('f', { ctrl: true })],
    ['Alt+F', t('f', { alt: true })],
    ['Ctrl+Enter', t('Enter', { ctrl: true })],
    ['otra letra', t('g')],
    ['Esc', t('Escape')],
  ]
  for (const [nombre, tecla] of ignoradas) {
    it(`${nombre} no reintenta`, () => {
      expect(accionCaja(tecla, ERROR)).toBe('ninguna')
    })
  }
  it('Enter y F no reintentan en otros estados', () => {
    for (const turno of ['cargando', 'abierto'] as const) {
      expect(accionCaja(t('Enter'), { ...SIN_TURNO, turno }), turno).toBe('ninguna')
      expect(accionCaja(t('f'), { ...SIN_TURNO, turno }), turno).toBe('ninguna')
    }
  })
})

// F4 ronda 1: el aviso «La caja ya está abierta.» se cierra con Esc.
describe('accionCaja: aviso', () => {
  const CON_AVISO: ContextoCaja = { turno: 'abierto', modalAbierto: false, enviando: false, aviso: true }
  it('Esc cierra el aviso', () => {
    expect(accionCaja(t('Escape'), CON_AVISO)).toBe('cerrar_aviso')
  })
  it('sin aviso, Esc no hace nada', () => {
    expect(accionCaja(t('Escape'), { ...CON_AVISO, aviso: false })).toBe('ninguna')
  })
  it('con el modal abierto, Esc cancela el modal', () => {
    expect(accionCaja(t('Escape'), { ...CON_AVISO, turno: 'sin_turno', modalAbierto: true })).toBe('cancelar')
  })
  it('otras teclas no cierran el aviso', () => {
    for (const k of ['Enter', 'f', 'v']) {
      expect(accionCaja(t(k), CON_AVISO), k).toBe('ninguna')
    }
  })
})
