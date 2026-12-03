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
//     'abrir_modal' | 'confirmar' | 'cancelar' | 'reintentar' | 'cerrar_aviso' |
//     'subir' | 'bajar' | 'suprimir' | 'enviar_codigo' | 'limpiar_entrada' | 'ninguna'
//   export interface TeclaCaja extends EventoTecla { repeat: boolean }   // EventoTecla de ./teclasVerificar
//   export interface ContextoCaja {
//     turno: 'cargando' | 'sin_turno' | 'abierto' | 'error'
//     modalAbierto: boolean
//     enviando: boolean        // espera respuesta del backend
//     aviso?: boolean          // hay un aviso visible
//     hayEntrada?: boolean     // el campo de código tiene texto (T-PC1-10)
//     tieneMultiplicador?: boolean // hay multiplicador N* pendiente (T-PC1-10)
//     hayInexistente?: boolean // está visible la oferta de código inexistente (T-PC1-10)
//   }
//   export function accionCaja(t: TeclaCaja, ctx: ContextoCaja): AccionCaja
//   // T-PC1-10 (RF-27, Sección 5, CP-01, RNF-12):
//   export function esCaracterCodigoValido(tecla: string): boolean // solo [0-9*,.]
//   export function filtrarEntradaCodigo(texto: string): string
//   export interface EntradaCodigo { multiplicador: number; codigo: string; esGenerico: boolean }
//   export function parsearEntradaCodigo(texto: string): EntradaCodigo | null
//
// Reglas: sin modal, F (f o F: Shift o Bloq Mayús) sin Ctrl/Alt/Meta y sin
// repetición abre el modal solo con turno 'sin_turno'. Con el modal: Enter
// (sin repetición y sin estar enviando) confirma; Esc y Alt+V cancelan salvo
// mientras espera la respuesta (F4 ronda 1); el resto ('f', 'a', 'm', Delete,
// ArrowUp, ArrowDown incluidas) no es comando. Sin modal: con turno 'error',
// Enter o F reintentan la lectura; con un aviso visible, Esc lo cierra; con
// turno 'abierto', ArrowUp/ArrowDown/Delete/Enter operan el ticket y Esc
// limpia entrada/multiplicador/aviso inexistente si no hay modal ni aviso.
import { describe, expect, it } from 'vitest'
import {
  accionCaja,
  esCaracterCodigoValido,
  filtrarEntradaCodigo,
  parsearEntradaCodigo,
  type ContextoCaja,
  type TeclaCaja,
} from './caja'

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

// RF-27, Sección 5: ↑, ↓, Supr, Enter y prioridad de Esc con turno abierto.
describe('teclado caja: ↑, ↓, Supr, Enter y prioridad de Esc con turno abierto', () => {
  const ABIERTO: ContextoCaja = { turno: 'abierto', modalAbierto: false, enviando: false }

  it('↑, ↓, Supr operan solo con turno abierto y sin modificadores', () => {
    expect(accionCaja(t('ArrowUp'), ABIERTO)).toBe('subir')
    expect(accionCaja(t('ArrowDown'), ABIERTO)).toBe('bajar')
    expect(accionCaja(t('Delete'), ABIERTO)).toBe('suprimir')
    expect(accionCaja(t('f'), ABIERTO)).toBe('ninguna')

    expect(accionCaja(t('Delete', { ctrl: true }), ABIERTO)).toBe('ninguna')
    expect(accionCaja(t('Delete', { repeat: true }), ABIERTO)).toBe('ninguna')
    expect(accionCaja(t('ArrowUp'), { ...ABIERTO, turno: 'sin_turno' })).toBe('ninguna')
    expect(accionCaja(t('Delete'), { ...ABIERTO, turno: 'sin_turno' })).toBe('ninguna')
  })

  it('Enter envía código solo si hayEntrada', () => {
    expect(accionCaja(t('Enter'), { ...ABIERTO, hayEntrada: true })).toBe('enviar_codigo')
    expect(accionCaja(t('Enter'), { ...ABIERTO, hayEntrada: false })).toBe('ninguna')
    expect(accionCaja(t('Enter', { repeat: true }), { ...ABIERTO, hayEntrada: true })).toBe('ninguna')
  })

  it('prioridad de Esc: modal → aviso → limpiar entrada/N*/inexistente', () => {
    expect(
      accionCaja(t('Escape'), {
        turno: 'abierto',
        modalAbierto: true,
        enviando: false,
        aviso: true,
        hayEntrada: true,
      }),
    ).toBe('cancelar')
    expect(
      accionCaja(t('Escape'), {
        turno: 'abierto',
        modalAbierto: false,
        enviando: false,
        aviso: true,
        hayEntrada: true,
        tieneMultiplicador: true,
      }),
    ).toBe('cerrar_aviso')
    expect(accionCaja(t('Escape'), { ...ABIERTO, hayEntrada: true })).toBe('limpiar_entrada')
    expect(accionCaja(t('Escape'), { ...ABIERTO, tieneMultiplicador: true })).toBe('limpiar_entrada')
    expect(accionCaja(t('Escape'), { ...ABIERTO, hayInexistente: true })).toBe('limpiar_entrada')
    expect(accionCaja(t('Escape'), ABIERTO)).toBe('ninguna')
  })
})

// RF-27, Sección 5: campo de código acepta solo [0-9*,.].
describe('teclado caja: filtro de campo de código [0-9*,.]', () => {
  it('acepta dígitos, *, , y . y rechaza letras y símbolos', () => {
    for (const ok of ['0', '1', '9', '*', ',', '.']) {
      expect(esCaracterCodigoValido(ok), ok).toBe(true)
    }
    for (const mal of ['a', 'f', 'm', 'A', '+', '-', '/', ' ', 'Enter', 'Backspace']) {
      expect(esCaracterCodigoValido(mal), mal).toBe(false)
    }
    expect(filtrarEntradaCodigo('3*779a08,5+0-1.2')).toBe('3*77908,501.2')
  })
})

// CP-01, RF-27, Sección 5, RNF-12: parsearEntradaCodigo (N* y código).
describe('teclado caja: parsearEntradaCodigo (N* y código)', () => {
  it('separa multiplicador y detecta genérico 01–09', () => {
    expect(parsearEntradaCodigo('3*7790895000997')).toEqual({
      multiplicador: 3,
      codigo: '7790895000997',
      esGenerico: false,
    })
    expect(parsearEntradaCodigo('02')).toEqual({
      multiplicador: 1,
      codigo: '02',
      esGenerico: true,
    })
    expect(parsearEntradaCodigo(' 1000*4500 ')).toEqual({
      multiplicador: 1000,
      codigo: '4500',
      esGenerico: false,
    })
    expect(parsearEntradaCodigo('00')).toEqual({
      multiplicador: 1,
      codigo: '00',
      esGenerico: false,
    })
    expect(parsearEntradaCodigo('002')).toEqual({
      multiplicador: 1,
      codigo: '002',
      esGenerico: false,
    })
  })

  it('rechaza multiplicador inválido, decimales, vacío o incompleto', () => {
    for (const malo of ['', '   ', '0*123', '1001*123', '-2*123', '0,5*123', '1.5*123', '3*', '*123', '1*2*3', 'abc', '3*abc']) {
      expect(parsearEntradaCodigo(malo), `parsearEntradaCodigo(${JSON.stringify(malo)})`).toBeNull()
    }
  })
})

// RF-01, RN-15, CP-02: los modales aíslan comandos (f, a, m, Delete, ↑, ↓).
describe('teclado caja: modales producto rápido y genérico aíslan comandos', () => {
  const MODAL_ABIERTO: ContextoCaja = { turno: 'abierto', modalAbierto: true, enviando: false }

  it('letras y comandos de ticket van al campo; Esc y Alt+V cancelan salvo enviando', () => {
    for (const k of ['f', 'a', 'm', 'v', 'Delete', 'ArrowUp', 'ArrowDown', '0', '9']) {
      expect(accionCaja(t(k), MODAL_ABIERTO), k).toBe('ninguna')
    }
    expect(accionCaja(t('Escape'), MODAL_ABIERTO)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), MODAL_ABIERTO)).toBe('cancelar')
    expect(accionCaja(t('Enter'), MODAL_ABIERTO)).toBe('confirmar')

    const ENVIANDO: ContextoCaja = { ...MODAL_ABIERTO, enviando: true }
    expect(accionCaja(t('Escape'), ENVIANDO)).toBe('ninguna')
    expect(accionCaja(t('v', { alt: true }), ENVIANDO)).toBe('ninguna')
    expect(accionCaja(t('Enter'), ENVIANDO)).toBe('ninguna')
  })
})
