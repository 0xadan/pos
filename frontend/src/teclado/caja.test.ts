// RF-20 y criterio Acepta A1 de T-PC1-09 (sin turno la caja ofrece F),
// sección 5 (F «Fondo fijo (apertura)»; Esc / Alt+V «Volver a ventas /
// cancelar modal»), RN-15 (en modo Modal las letras no son comandos: van al
// campo), C5 (el modal no se abre solo) y CP-46 (la F, ya capturada en
// T-PC1-08, recibe su acción de caja). Los modos formales y config/atajos.json
// llegan en T-PC1-11. Lógica pura, sin DOM. T-PC1-09.
// Desde T-PC1-11 (RF-27, RN-15, CP-25, huecos 6, 7, 15 y 17, protección
// para códigos con letras): las teclas se resuelven desde el mapa de
// atajos (testdata/teclado/catalogo.json = config/atajos.json por defecto)
// y el modo; los bloques de T-PC1-09/10 son los mismos casos con el mismo
// resultado, con el mapa por defecto en el contexto.
//
// Contrato que asumen estas pruebas (frontend/src/teclado/caja.ts):
//
//   export type AccionCaja =
//     'abrir_modal' | 'confirmar' | 'cancelar' | 'reintentar' | 'cerrar_aviso' |
//     'subir' | 'bajar' | 'suprimir' | 'enviar_codigo' | 'limpiar_entrada' |
//     'abrir_busqueda' | 'cerrar_busqueda' | 'abrir_ayuda' | 'cambiar_pestana' |
//     'abrir_consultor' | 'elegir_resultado' | 'resultado_anterior' | 'resultado_siguiente' |
//     'enviar_espera' | 'ver_espera' | 'espera_anterior' | 'espera_siguiente' |
//     'abrir_asignar_cliente' | 'abrir_cobro_cc' | 'cliente_anterior' | 'cliente_siguiente' |
//     'abrir_cobro' | 'cancelar_ticket' | 'elegir_efectivo' | 'elegir_transferencia' |
//     'elegir_qr' | 'elegir_tarjeta' | 'elegir_fiado' |
//     'billete_1000' | 'billete_2000' | 'billete_10000' | 'billete_20000' |
//     'justo' | 'confirmar_imprimir' |
//     'reimprimir_ultimo' |          // T-PC1-17: P en Escaneo (RF-47)
//     // T-PC1-18 (RF-20, RF-50, RF-69, HU-18, HU-20, CP-45; bloque al final):
//     'abrir_retiro' | 'abrir_ingreso' | 'abrir_pago_proveedor' |   // R, Alt+I, Y
//     'abrir_declaracion' | 'abrir_cierre_x' | 'abrir_cierre_z' |  // F2, X, Z
//     'avisar_ticket_en_curso' |     // Z con un ticket en curso con ítems
//     'abrir_reimprimir_cierre' |    // F6 en Escaneo, con o sin turno
//     'cierre_anterior' | 'cierre_siguiente' |       // ↑/↓ en el modal F6
//     'proveedor_anterior' | 'proveedor_siguiente' | // ↑/↓ en el modal Y
//     'no_disponible' | 'ninguna'   // T-PC1-11..T-PC1-18
//   export interface TeclaCaja extends EventoTecla { repeat: boolean }   // EventoTecla de ./teclasVerificar
//   export interface ContextoCaja {
//     turno: 'cargando' | 'sin_turno' | 'abierto' | 'error'
//     modalAbierto: boolean
//     enviando: boolean        // espera respuesta del backend
//     aviso?: boolean          // hay un aviso visible
//     hayEntrada?: boolean     // el campo de código tiene texto (T-PC1-10)
//     tieneMultiplicador?: boolean // hay multiplicador N* pendiente (T-PC1-10)
//     hayInexistente?: boolean // está visible la oferta de código inexistente (T-PC1-10)
//     // T-PC1-11:
//     mapa: MapaTeclas | null  // de ./mapa; null = el mapa no cargó: ningún comando del mapa
//                              // (Enter, Esc y la confirmación de modales siguen andando)
//     busqueda?: boolean       // modo Búsqueda abierto (A/M/B)
//     ayudaAbierta?: boolean   // el modal abierto es la ayuda H (va con modalAbierto: true)
//     esperaAbierta?: boolean  // el modal abierto es Tickets en espera Q (T-PC1-14, va con modalAbierto: true)
//     clienteAbierto?: boolean // el modal abierto es Asignar cliente W (T-PC1-15, va con modalAbierto: true)
//     cobroCCAbierto?: boolean // el modal abierto es Cobro CC Alt+W (T-PC1-15, va con modalAbierto: true)
//     cobroAbierto?: boolean   // el modal abierto es ModalCobro Espacio (T-PC1-16, va con modalAbierto: true)
//     cobroPaso?: 'selector' | 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado' | 'pin' // subestado de ModalCobro (T-PC1-16, T-PC1-23)
//     cancelarAbierto?: boolean // el modal abierto es ModalCancelarTicket F11 (T-PC1-16, va con modalAbierto: true)
//     fiadoHabilitado?: boolean // feature flag fiado_enabled (default true si se omite; T-PC1-15)
//     transferenciaHabilitada?: boolean // hay cuentas MANUAL habilitadas para transferencia (default true si se omite; T-PC1-23)
//     qrHabilitado?: boolean    // hay cuentas MANUAL habilitadas para QR (default true si se omite; T-PC1-23)
//     tarjetaHabilitada?: boolean // hay cuentas MANUAL habilitadas para tarjeta (default true si se omite; T-PC1-23)
//     enCampoTexto?: boolean    // foco en campo de texto libre (marca/lote/cupón) dentro del cobro: inhibe P/J (T-PC1-23)
//     enRafaga?: boolean       // el detector del lector marcó la tecla como parte de una ráfaga
//     // T-PC1-18:
//     ticketConItems?: boolean // el ticket en curso tiene ítems activos (Z avisa en lugar de abrir)
//     pagoProveedorAbierto?: boolean     // el modal abierto es Pago a proveedor Y (va con modalAbierto: true)
//     reimprimirCierreAbierto?: boolean  // el modal abierto es Reimprimir cierre F6 (va con modalAbierto: true)
//   }
//   // frontend/src/teclado/acciones.ts:
//   export const ACCIONES_IMPLEMENTADAS: ReadonlySet<string>
//     // en T-PC1-12 suma: panel_pestana_1..panel_pestana_5
//     // en T-PC1-13 suma: consultar_precio
//     // en T-PC1-14 suma: enviar_espera, ver_espera
//     // en T-PC1-15 suma: asignar_cliente, cobro_cuenta_corriente
//     // en T-PC1-16 suma: cobrar, cancelar_ticket, billete_1000, billete_2000, billete_10000, billete_20000, justo, confirmar_imprimir
//     // en T-PC1-17 suma: reimprimir_ultimo (abrir_cajon G y reimprimir_cierres F6 siguen sin hacer)
//     // en T-PC1-18 suma: retiro, pago_proveedores, ingreso_valores, declaracion_caja, cierre_x,
//     //   cierre_z, reimprimir_cierres (abrir_cajon G sigue sin hacer, T-PC1-19)
//   export function accionCaja(t: TeclaCaja, ctx: ContextoCaja): AccionCaja
//   export function pestanaDeAccion(accion: string): number | null // 0..4 para panel_pestana_1..5
//   // T-PC1-10 / T-PC1-12 (RF-27, Sección 5, CP-01, RN-20, RF-63, RNF-12):
//   export function esCaracterCodigoValido(tecla: string): boolean // solo [0-9*,.]
//   export function filtrarEntradaCodigo(texto: string): string
//   export function esCodigoPLU(codigo: string): boolean // exactamente 100..399
//   export interface EntradaCodigo { multiplicador: number; codigo: string; esGenerico: boolean; esPLU: boolean }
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
//
// T-PC1-13 (RF-30, RF-01, RN-15, CP-25, @PC-1 HU-01; plan "Teclado"):
//   - Búsqueda: Enter (sin modificadores, sin repetir, sin estar enviando) →
//     'elegir_resultado' (con o sin texto: sin resultados lo resuelve la caja
//     con sonido de error y «No hay resultados»); ↑ → 'resultado_anterior';
//     ↓ → 'resultado_siguiente' (teclas fijas, no del mapa). Las letras siguen
//     sin ser comandos; Esc / Alt+V cierran.
//   - Escaneo: la tecla de consultar_precio (V por defecto) → 'abrir_consultor'
//     con o sin turno y con un aviso visible; no en ráfaga, repetida, con
//     Ctrl/Meta, en Búsqueda ni en un modal (ahí va al campo).
//   - Con el consultor abierto (modal): Enter confirma (consulta), Esc / Alt+V cancelan.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from '../lib/teclado'
import { ACCIONES_IMPLEMENTADAS } from './acciones'
import {
  accionCaja,
  esCaracterCodigoValido,
  esCodigoPLU,
  filtrarEntradaCodigo,
  parsearEntradaCodigo,
  pestanaDeAccion,
  type ContextoCaja,
  type TeclaCaja,
} from './caja'
import { crearMapa, filasAyuda } from './mapa'
import { DetectorLector } from './lector'
import { AVISO_COBRO, destinoLectura } from './modos'

function atajosVector(): Atajo[] {
  const ruta = new URL('../../../testdata/teclado/catalogo.json', import.meta.url)
  return (JSON.parse(readFileSync(ruta, 'utf8')) as { acciones: Atajo[] }).acciones
}

// Mapa por defecto (config/atajos.json = vector compartido con Go).
const ATAJOS = atajosVector()
const MAPA = crearMapa(ATAJOS)

type Mods = { alt?: boolean; ctrl?: boolean; shift?: boolean; meta?: boolean; repeat?: boolean }
function t(key: string, m: Mods = {}): TeclaCaja {
  return { key, altKey: !!m.alt, ctrlKey: !!m.ctrl, shiftKey: !!m.shift, metaKey: !!m.meta, repeat: !!m.repeat }
}

const SIN_TURNO: ContextoCaja = { turno: 'sin_turno', modalAbierto: false, enviando: false, mapa: MAPA }
const MODAL: ContextoCaja = { turno: 'sin_turno', modalAbierto: true, enviando: false, mapa: MAPA }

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
    ['otra letra', t('k'), SIN_TURNO],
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

// RN-21, RN-15. T-DIS-04 tanda 0: la ventanita del PIN tapa al modal que la pidió (Cliente, Proveedor, Reimprimir
// cierre, Espera, cobro): solo Esc / Alt+V la cierran y Enter acepta; flechas, Supr y medios no llegan al de abajo.
describe('accionCaja: ventanita del PIN encima de otro modal', () => {
  const PIN: ContextoCaja = { ...MODAL, pinAbierto: true }
  it('Enter acepta y Esc / Alt+V cierran', () => {
    expect(accionCaja(t('Enter'), PIN)).toBe('confirmar')
    expect(accionCaja(t('Enter', { repeat: true }), PIN)).toBe('ninguna')
    expect(accionCaja(t('Escape'), PIN)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), PIN)).toBe('cancelar')
  })
  it('las flechas y Supr no mueven el modal de abajo', () => {
    const abajo: ContextoCaja[] = [
      { ...PIN, clienteAbierto: true },
      { ...PIN, esperaAbierta: true },
      { ...PIN, pagoProveedorAbierto: true },
      { ...PIN, reimprimirCierreAbierto: true },
    ]
    for (const ctx of abajo) {
      for (const k of ['ArrowUp', 'ArrowDown', 'Delete']) expect(accionCaja(t(k), ctx), k).toBe('ninguna')
    }
  })
  it('los dígitos van al campo del PIN', () => {
    for (const k of ['1', '0', 'Backspace']) expect(accionCaja(t(k), PIN), k).toBe('ninguna')
  })
  it('esperando la respuesta no se cierra', () => {
    expect(accionCaja(t('Escape'), { ...PIN, enviando: true })).toBe('ninguna')
  })
  // T-DIS-04 F4 (RN-15): el Enter que cierra una ráfaga del lector nunca envía el PIN ni confirma el modal.
  it('Enter de una ráfaga no acepta el PIN ni confirma el modal de abajo', () => {
    expect(accionCaja(t('Enter'), { ...PIN, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('Enter'), { ...MODAL, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('Enter'), MODAL)).toBe('confirmar')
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
  const CON_AVISO: ContextoCaja = { turno: 'abierto', modalAbierto: false, enviando: false, aviso: true, mapa: MAPA }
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
    for (const k of ['Enter', 'f']) {
      expect(accionCaja(t(k), CON_AVISO), k).toBe('ninguna')
    }
    // T-PC1-13 (plan "Aclaraciones"): V con un aviso visible abre el
    // consultor (igual que A/M/B); no cierra el aviso.
    expect(accionCaja(t('v'), CON_AVISO)).not.toBe('cerrar_aviso')
    expect(accionCaja(t('v'), CON_AVISO)).toBe('abrir_consultor')
  })
})

// RF-27, Sección 5: ↑, ↓, Supr, Enter y prioridad de Esc con turno abierto.
describe('teclado caja: ↑, ↓, Supr, Enter y prioridad de Esc con turno abierto', () => {
  const ABIERTO: ContextoCaja = { turno: 'abierto', modalAbierto: false, enviando: false, mapa: MAPA }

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
        mapa: MAPA,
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
        mapa: MAPA,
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
  it('separa multiplicador y detecta genérico 01–09 y PLU 100–399', () => {
    expect(parsearEntradaCodigo('3*7790895000997')).toEqual({
      multiplicador: 3,
      codigo: '7790895000997',
      esGenerico: false,
      esPLU: false,
    })
    expect(parsearEntradaCodigo('02')).toEqual({
      multiplicador: 1,
      codigo: '02',
      esGenerico: true,
      esPLU: false,
    })
    expect(parsearEntradaCodigo(' 1000*4500 ')).toEqual({
      multiplicador: 1000,
      codigo: '4500',
      esGenerico: false,
      esPLU: false,
    })
    expect(parsearEntradaCodigo('00')).toEqual({
      multiplicador: 1,
      codigo: '00',
      esGenerico: false,
      esPLU: false,
    })
    expect(parsearEntradaCodigo('002')).toEqual({
      multiplicador: 1,
      codigo: '002',
      esGenerico: false,
      esPLU: false,
    })
    expect(parsearEntradaCodigo('101')).toEqual({
      multiplicador: 1,
      codigo: '101',
      esGenerico: false,
      esPLU: true,
    })
    expect(parsearEntradaCodigo('3*101')).toEqual({
      multiplicador: 3,
      codigo: '101',
      esGenerico: false,
      esPLU: true,
    })
    expect(parsearEntradaCodigo('400')).toEqual({
      multiplicador: 1,
      codigo: '400',
      esGenerico: false,
      esPLU: false,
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
  const MODAL_ABIERTO: ContextoCaja = { turno: 'abierto', modalAbierto: true, enviando: false, mapa: MAPA }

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

// ---------------------------------------------------------------------------
// T-PC1-11: modos, mapa, ayuda H y protección para códigos con letras.
// ---------------------------------------------------------------------------

const ESCANEO: ContextoCaja = { turno: 'abierto', modalAbierto: false, enviando: false, mapa: MAPA }
const BUSQUEDA: ContextoCaja = { ...ESCANEO, busqueda: true }
const AYUDA: ContextoCaja = { ...ESCANEO, modalAbierto: true, ayudaAbierta: true }

// RF-27 hueco 7: acciones implementadas en esta versión (las demás se ven
// deshabilitadas en la ayuda y avisan «Todavía no está disponible.»).
describe('teclado caja: acciones implementadas en T-PC1-16', () => {
  it('son exactamente las de esta versión (incluye cobro, billetes rápidos, cancelar F11 y reimprimir con P)', () => {
    expect([...ACCIONES_IMPLEMENTADAS].sort()).toEqual(
      [
        'alternar_factura', // T-PC3-04
        'asignar_cliente',
        'ayuda',
        'billete_1000',
        'billete_2000',
        'billete_10000',
        'billete_20000',
        'borrar_item',
        'sumar_uno', // propuesta 0161-35
        'restar_uno',
        'buscar_articulo',
        'buscar_nombre',
        'buscar_referencia',
        'cambiar_usuario', // T-PC4-02
        'cancelar_ticket',
        'cobrar',
        'cobro_cuenta_corriente',
        'confirmar_imprimir',
        'medio_efectivo', // D41
        'medio_transferencia',
        'medio_qr',
        'medio_tarjeta',
        'medio_fiado',
        'consultar_precio',
        'enviar_espera',
        'fondo_fijo',
        'justo',
        'linea_anterior',
        'linea_siguiente',
        'panel_pestana_1',
        'panel_pestana_2',
        'panel_pestana_3',
        'panel_pestana_4',
        'panel_pestana_5',
        'reimprimir_ultimo',
        'reportes', // T-PC1-22
        'ver_espera',
        'volver',
        // T-PC1-18 (dev, contrato de la tanda 3): movimientos y cierres.
        'retiro',
        'ingreso_valores',
        'pago_proveedores',
        'declaracion_caja',
        'cierre_x',
        'cierre_z',
        'reimprimir_cierres',
        // T-PC1-19: ajustes E/D, abrir cajón G y consultar ventas Alt+T.
        'recargo',
        'descuento',
        'abrir_cajon',
        'consultar_ventas',
        // T-PC1-20: cola de etiquetas Alt+E.
        'etiquetas',
        // T-PC6-04: stock del artículo Alt+S (RF-19).
        'stock_articulo',
      ].sort(),
    )
  })
  it('todas existen en el mapa', () => {
    const acciones = new Set(ATAJOS.map((a) => a.accion))
    for (const a of ACCIONES_IMPLEMENTADAS) expect(acciones.has(a), a).toBe(true)
  })
})

// CP-25 RN-15 @PC-1 HU-01 "Letras en modo Búsqueda no disparan comandos".
describe('teclado caja: CP-25 en Búsqueda las letras escriben', () => {
  it('"Rexona" letra por letra no da ninguna acción (ni R retiro ni E recargo)', () => {
    for (const k of 'Rexona') {
      expect(accionCaja(t(k), BUSQUEDA), k).toBe('ninguna')
    }
    for (const k of 'REXONA') {
      expect(accionCaja(t(k, { shift: true }), BUSQUEDA), k).toBe('ninguna')
    }
  })
  it('ninguna letra del mapa es comando en Búsqueda (H, F, M, A, B incluidas)', () => {
    for (const k of 'abcdefghijklmnopqrstuvwxyz') {
      expect(accionCaja(t(k), BUSQUEDA), k).toBe('ninguna')
    }
  })
  it('Esc y Alt+V vuelven a Escaneo', () => {
    expect(accionCaja(t('Escape'), BUSQUEDA)).toBe('cerrar_busqueda')
    expect(accionCaja(t('v', { alt: true }), BUSQUEDA)).toBe('cerrar_busqueda')
    expect(accionCaja(t('V', { alt: true }), BUSQUEDA)).toBe('cerrar_busqueda')
  })
  it('Enter elige el resultado resaltado (T-PC1-13, hueco 9)', () => {
    expect(accionCaja(t('Enter'), BUSQUEDA)).toBe('elegir_resultado')
    expect(accionCaja(t('Enter'), { ...BUSQUEDA, hayEntrada: true })).toBe('elegir_resultado')
  })
  it('Supr y teclas de Escaneo no operan el ticket en Búsqueda (↑/↓ mueven la selección, T-PC1-13)', () => {
    for (const k of ['Delete', 'F3', 'F2', ' ']) {
      expect(accionCaja(t(k), BUSQUEDA), k).toBe('ninguna')
    }
  })
  // RF-19, RN-15 (T-PC6-04): Alt+S es de Búsqueda y emite ver_stock; en Escaneo no hace nada.
  it('Alt+S (stock) en Búsqueda emite ver_stock', () => {
    expect(accionCaja(t('s', { alt: true }), BUSQUEDA)).toBe('ver_stock')
  })
  it('Alt+S fuera de Búsqueda no emite ver_stock', () => {
    expect(accionCaja(t('s', { alt: true }), ESCANEO)).not.toBe('ver_stock')
  })
})

// RF-27 sección 5 CP-25: A, M y B abren la Búsqueda solo con turno abierto.
describe('teclado caja: A, M y B abren la Búsqueda', () => {
  it('con turno abierto (minúscula, Bloq Mayús, Shift)', () => {
    for (const k of ['a', 'm', 'b', 'A', 'M', 'B']) {
      expect(accionCaja(t(k), ESCANEO), k).toBe('abrir_busqueda')
    }
    expect(accionCaja(t('M', { shift: true }), ESCANEO)).toBe('abrir_busqueda')
  })
  it('sin turno abren igual, solo para consultar (RF-20)', () => {
    for (const k of ['a', 'm', 'b']) {
      expect(accionCaja(t(k), { ...ESCANEO, turno: 'sin_turno' }), k).toBe('abrir_busqueda')
    }
  })
  it('cargando o con error no abren', () => {
    for (const turno of ['cargando', 'error'] as const) {
      for (const k of ['a', 'm', 'b']) {
        expect(accionCaja(t(k), { ...ESCANEO, turno }), `${k} ${turno}`).toBe('ninguna')
      }
    }
  })
  it('con un modal abierto no abren (van al campo)', () => {
    for (const k of ['a', 'm', 'b']) {
      expect(accionCaja(t(k), { ...ESCANEO, modalAbierto: true }), k).toBe('ninguna')
    }
  })
  it('repetida o con Ctrl no abre', () => {
    expect(accionCaja(t('m', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('m', { ctrl: true }), ESCANEO)).toBe('ninguna')
  })
})

// RF-27 huecos 6 y 7: tecla del mapa sin implementar → «no_disponible» (con
// turno abierto); teclas fuera del mapa → nada.
describe('teclado caja: teclas todavía no disponibles', () => {
  it('comandos de PC-1 sin hacer y de otras etapas avisan', () => {
    const teclas: TeclaCaja[] = [
      // T-PC1-17: sale t('p') (reimprimir_ultimo ya está implementada; ver su bloque).
      // T-PC1-18: salen R, Y, X, Z, F2, F6 y Alt+I (implementadas; ver su bloque).
      // T-PC1-19: salen E, D, G y Alt+T (implementadas; ver su bloque).
      // C (alternar_factura) se habilitó en T-PC3-04: ver facturaC.test.ts
      // T-PC4-02: sale U (cambiar_usuario implementada; ver operador.test.ts).
      // T-PC1-20: sale Alt+E (etiquetas implementada; ver su bloque).
    ]
    for (const k of teclas) {
      expect(accionCaja(k, ESCANEO), JSON.stringify(k)).toBe('no_disponible')
    }
  })
  it('eliminadas, reservada y teclas fuera del mapa no hacen nada', () => {
    for (const k of [t('n'), t('l'), t('i'), t('k'), t('F4'), t('F9'), t('j'), t('s', { alt: true }), t('F1')]) {
      expect(accionCaja(k, ESCANEO), JSON.stringify(k)).toBe('ninguna')
    }
  })
  it('sin turno no avisan (como en T-PC1-09)', () => {
    for (const k of [t('r'), t('F2'), t('e'), t('d')]) {
      expect(accionCaja(k, { ...ESCANEO, turno: 'sin_turno' }), k.key).toBe('ninguna')
    }
  })
  it('repetida no avisa de nuevo', () => {
    expect(accionCaja(t('r', { repeat: true }), ESCANEO)).toBe('ninguna')
  })
  it('Alt+V en Escaneo sin nada abierto no hace nada', () => {
    expect(accionCaja(t('v', { alt: true }), ESCANEO)).toBe('ninguna')
  })
})

// RF-27 hueco 15: H abre la ayuda; adentro, H, Esc y Alt+V la cierran.
describe('teclado caja: ayuda H', () => {
  it('H abre la ayuda con o sin turno', () => {
    expect(accionCaja(t('h'), ESCANEO)).toBe('abrir_ayuda')
    expect(accionCaja(t('H'), ESCANEO)).toBe('abrir_ayuda')
    expect(accionCaja(t('h'), { ...ESCANEO, turno: 'sin_turno' })).toBe('abrir_ayuda')
  })
  it('H no abre la ayuda en Búsqueda ni en otro modal', () => {
    expect(accionCaja(t('h'), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('h'), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
  })
  it('con la ayuda abierta, H, Esc y Alt+V la cierran', () => {
    expect(accionCaja(t('h'), AYUDA)).toBe('cancelar')
    expect(accionCaja(t('H'), AYUDA)).toBe('cancelar')
    expect(accionCaja(t('Escape'), AYUDA)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), AYUDA)).toBe('cancelar')
  })
  it('con la ayuda abierta, las demás letras no son comandos', () => {
    for (const k of ['r', 'f', 'm', 'a']) {
      expect(accionCaja(t(k), AYUDA), k).toBe('ninguna')
    }
  })
})

// RF-27: las teclas salen del mapa (config/atajos.json), no del código.
describe('teclado caja: resuelve desde el mapa', () => {
  const MAPA_REASIGNADO = crearMapa(
    ATAJOS.map((a) => {
      if (a.accion === 'fondo_fijo') return { ...a, tecla: 'F1' }
      if (a.accion === 'ayuda') return { ...a, tecla: 'F10' }
      if (a.accion === 'buscar_nombre') return { ...a, tecla: 'Alt+N' }
      return a
    }),
  )
  const R: ContextoCaja = { ...ESCANEO, mapa: MAPA_REASIGNADO }

  it('fondo fijo en F1: F1 abre sin turno, F ya no', () => {
    expect(accionCaja(t('F1'), { ...R, turno: 'sin_turno' })).toBe('abrir_modal')
    expect(accionCaja(t('f'), { ...R, turno: 'sin_turno' })).toBe('ninguna')
  })
  it('con error de lectura del turno, F1 reintenta (y F ya no)', () => {
    expect(accionCaja(t('F1'), { ...R, turno: 'error' })).toBe('reintentar')
    expect(accionCaja(t('f'), { ...R, turno: 'error' })).toBe('ninguna')
  })
  it('ayuda en F10: abre y cierra con F10', () => {
    expect(accionCaja(t('F10'), R)).toBe('abrir_ayuda')
    expect(accionCaja(t('h'), R)).toBe('ninguna')
    expect(accionCaja(t('F10'), { ...R, modalAbierto: true, ayudaAbierta: true })).toBe('cancelar')
  })
  it('buscar por nombre en Alt+N', () => {
    expect(accionCaja(t('n', { alt: true }), R)).toBe('abrir_busqueda')
    expect(accionCaja(t('m'), R)).toBe('ninguna')
  })
})

// RF-27 (plan "Si el mapa no cargó"): sin mapa no hay comandos de letra; las
// teclas fijas siguen andando.
describe('teclado caja: sin mapa', () => {
  const SIN_MAPA: ContextoCaja = { ...ESCANEO, mapa: null }
  it('letras y teclas del mapa no hacen nada', () => {
    for (const k of [t('f'), t('h'), t('m'), t('r'), t('Delete'), t('ArrowUp')]) {
      expect(accionCaja(k, SIN_MAPA), k.key).toBe('ninguna')
    }
    expect(accionCaja(t('f'), { ...SIN_MAPA, turno: 'sin_turno' })).toBe('ninguna')
  })
  it('Enter, Esc y los modales siguen andando', () => {
    expect(accionCaja(t('Enter'), { ...SIN_MAPA, hayEntrada: true })).toBe('enviar_codigo')
    expect(accionCaja(t('Escape'), { ...SIN_MAPA, hayEntrada: true })).toBe('limpiar_entrada')
    expect(accionCaja(t('Enter'), { ...SIN_MAPA, turno: 'error' })).toBe('reintentar')
    expect(accionCaja(t('Escape'), { ...SIN_MAPA, modalAbierto: true })).toBe('cancelar')
    expect(accionCaja(t('Enter'), { ...SIN_MAPA, modalAbierto: true })).toBe('confirmar')
  })
})

// Protección para códigos con letras (Parada 1, RN-15): una letra que el
// detector marcó como parte de una ráfaga no es comando; a ≥ umbral, sí.
describe('teclado caja: letra dentro de una ráfaga del lector', () => {
  it('H, M, F, R dentro de la ráfaga no dan acción', () => {
    for (const k of ['h', 'm', 'f', 'r', 'a']) {
      expect(accionCaja(t(k), { ...ESCANEO, enRafaga: true }), k).toBe('ninguna')
    }
    expect(accionCaja(t('f'), { ...ESCANEO, turno: 'sin_turno', enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('h'), { ...ESCANEO, turno: 'sin_turno', enRafaga: true })).toBe('ninguna')
  })
  it('la misma letra fuera de la ráfaga sí es comando', () => {
    expect(accionCaja(t('h'), { ...ESCANEO, enRafaga: false })).toBe('abrir_ayuda')
    expect(accionCaja(t('m'), { ...ESCANEO, enRafaga: false })).toBe('abrir_busqueda')
    expect(accionCaja(t('f'), { ...ESCANEO, turno: 'sin_turno', enRafaga: false })).toBe('abrir_modal')
    // T-PC1-18: R ya abre el retiro (antes avisaba «no disponible»).
    expect(accionCaja(t('r'), { ...ESCANEO, enRafaga: false })).toBe('abrir_retiro')
  })
})

// ---------------------------------------------------------------------------
// T-PC1-12: Alt+1..Alt+5 (RF-63, CP-46, RNF-16) y esCodigoPLU (RN-20).
// ---------------------------------------------------------------------------

// RF-27, RF-63, RN-15, CP-46, RNF-16, HU-02: Alt+1..Alt+5 cambian de pestaña
// solo en Escaneo con turno abierto, fuera de modales y fuera de ráfagas.
describe('teclado caja: Alt+1..Alt+5 cambian pestaña del panel (CP-46)', () => {
  it('en Escaneo con turno abierto devuelven cambiar_pestana y mapean 0..4', () => {
    for (const d of ['1', '2', '3', '4', '5']) {
      expect(accionCaja(t(d, { alt: true }), ESCANEO), `Alt+${d}`).toBe('cambiar_pestana')
      expect(pestanaDeAccion(`panel_pestana_${d}`)).toBe(Number(d) - 1)
    }
    expect(pestanaDeAccion('ayuda')).toBeNull()
    expect(pestanaDeAccion('panel_pestana_6')).toBeNull()
  })

  it('se ignoran sin turno, en Modal, en Búsqueda, en ráfaga, repetidas o sin mapa', () => {
    for (const d of ['1', '2', '3', '4', '5']) {
      const k = t(d, { alt: true })
      expect(accionCaja(k, { ...ESCANEO, turno: 'sin_turno' }), `sin_turno Alt+${d}`).toBe('ninguna')
      expect(accionCaja(k, { ...ESCANEO, turno: 'cargando' }), `cargando Alt+${d}`).toBe('ninguna')
      expect(accionCaja(k, { ...ESCANEO, turno: 'error' }), `error Alt+${d}`).toBe('ninguna')
      expect(accionCaja(k, { ...ESCANEO, modalAbierto: true }), `modal Alt+${d}`).toBe('ninguna')
      expect(accionCaja(k, { ...ESCANEO, modalAbierto: true, ayudaAbierta: true }), `ayuda Alt+${d}`).toBe('ninguna')
      expect(accionCaja(k, BUSQUEDA), `busqueda Alt+${d}`).toBe('ninguna')
      expect(accionCaja(k, { ...ESCANEO, enRafaga: true }), `rafaga Alt+${d}`).toBe('ninguna')
      expect(accionCaja(t(d, { alt: true, repeat: true }), ESCANEO), `repeat Alt+${d}`).toBe('ninguna')
      expect(accionCaja(k, { ...ESCANEO, mapa: null }), `sin mapa Alt+${d}`).toBe('ninguna')
    }
  })

  it('respeta reasignación en el mapa para panel_pestana_2', () => {
    const MAPA_REASIGNADO = crearMapa(
      ATAJOS.map((a) => (a.accion === 'panel_pestana_2' ? { ...a, tecla: 'F9' } : a)),
    )
    const R: ContextoCaja = { ...ESCANEO, mapa: MAPA_REASIGNADO }
    expect(accionCaja(t('F9'), R)).toBe('cambiar_pestana')
    expect(accionCaja(t('2', { alt: true }), R)).toBe('ninguna')
  })
})

// RN-20, RF-63, HU-02: esCodigoPLU reconoce exclusivamente 100..399.
describe('teclado caja: esCodigoPLU (100–399)', () => {
  it('devuelve true en 100..399 y false fuera del rango', () => {
    for (const ok of ['100', '101', '199', '200', '250', '300', '399']) {
      expect(esCodigoPLU(ok), ok).toBe(true)
    }
    for (const no of ['', '01', '09', '99', '099', '000', '400', '999', '1010', '0101', '10a', ' 101 ']) {
      expect(esCodigoPLU(no), JSON.stringify(no)).toBe(false)
    }
  })
})

// ---------------------------------------------------------------------------
// T-PC1-13: resultados de la Búsqueda (Enter, ↑, ↓) y consultor V.
// ---------------------------------------------------------------------------

// RF-01 RF-27 RN-15 CP-25 @PC-1 HU-01 (huecos 1 y 9): en Búsqueda, Enter
// elige, ↑/↓ mueven la selección; las letras siguen escribiendo.
describe('teclado caja: resultados de la Búsqueda (T-PC1-13)', () => {
  it('Enter → elegir_resultado; ↑ → resultado_anterior; ↓ → resultado_siguiente', () => {
    expect(accionCaja(t('Enter'), BUSQUEDA)).toBe('elegir_resultado')
    expect(accionCaja(t('ArrowUp'), BUSQUEDA)).toBe('resultado_anterior')
    expect(accionCaja(t('ArrowDown'), BUSQUEDA)).toBe('resultado_siguiente')
  })
  it('las flechas y Enter de Búsqueda no dependen del mapa (andan sin mapa y reasignadas)', () => {
    expect(accionCaja(t('Enter'), { ...BUSQUEDA, mapa: null })).toBe('elegir_resultado')
    expect(accionCaja(t('ArrowDown'), { ...BUSQUEDA, mapa: null })).toBe('resultado_siguiente')
    const SIN_FLECHAS = crearMapa(
      ATAJOS.map((a) => {
        if (a.accion === 'linea_anterior') return { ...a, tecla: 'F9' }
        if (a.accion === 'linea_siguiente') return { ...a, tecla: 'F10' }
        return a
      }),
    )
    expect(accionCaja(t('ArrowUp'), { ...BUSQUEDA, mapa: SIN_FLECHAS })).toBe('resultado_anterior')
    expect(accionCaja(t('ArrowDown'), { ...BUSQUEDA, mapa: SIN_FLECHAS })).toBe('resultado_siguiente')
  })
  it('Enter repetido, con modificadores o mientras espera respuesta no elige de nuevo', () => {
    expect(accionCaja(t('Enter', { repeat: true }), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('Enter', { ctrl: true }), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('Enter', { alt: true }), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('Enter'), { ...BUSQUEDA, enviando: true })).toBe('ninguna')
  })
  it('↑/↓ con Ctrl o Alt no mueven la selección', () => {
    expect(accionCaja(t('ArrowDown', { ctrl: true }), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('ArrowUp', { alt: true }), BUSQUEDA)).toBe('ninguna')
  })
  it('las letras siguen sin ser comandos (V incluida) y Supr no borra', () => {
    for (const k of 'abcdefghijklmnopqrstuvwxyz') {
      expect(accionCaja(t(k), BUSQUEDA), k).toBe('ninguna')
    }
    expect(accionCaja(t('Delete'), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('Escape'), BUSQUEDA)).toBe('cerrar_busqueda')
  })
  it('en Escaneo ↑/↓ siguen siendo las líneas del ticket', () => {
    expect(accionCaja(t('ArrowUp'), ESCANEO)).toBe('subir')
    expect(accionCaja(t('ArrowDown'), ESCANEO)).toBe('bajar')
    expect(accionCaja(t('Enter'), ESCANEO)).toBe('ninguna')
  })
})

// RF-30 RN-15 (hueco 13, plan "Teclado" y "Aclaraciones"): V abre el
// consultor en Escaneo, con o sin turno y con aviso; nunca dentro de una
// ráfaga del lector, repetida, con Ctrl/Meta, en Búsqueda ni en un modal.
describe('teclado caja: V abre el consultor (T-PC1-13)', () => {
  it('con turno, sin turno y con aviso (minúscula, Bloq Mayús, Shift)', () => {
    for (const k of [t('v'), t('V'), t('V', { shift: true })]) {
      expect(accionCaja(k, ESCANEO), JSON.stringify(k)).toBe('abrir_consultor')
      expect(accionCaja(k, { ...ESCANEO, turno: 'sin_turno' }), JSON.stringify(k)).toBe('abrir_consultor')
      expect(accionCaja(k, { ...ESCANEO, aviso: true }), JSON.stringify(k)).toBe('abrir_consultor')
    }
    expect(accionCaja(t('v'), { ...ESCANEO, hayEntrada: true, tieneMultiplicador: true })).toBe('abrir_consultor')
  })
  it('no abre en ráfaga, repetida, con Ctrl/Meta, sin mapa, en Búsqueda ni en un modal', () => {
    expect(accionCaja(t('v'), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('v'), { ...ESCANEO, turno: 'sin_turno', enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('v', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('v', { ctrl: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('v', { meta: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('v'), { ...ESCANEO, mapa: null })).toBe('ninguna')
    expect(accionCaja(t('v'), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('v'), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
    expect(accionCaja(t('v'), AYUDA)).toBe('ninguna')
  })
  it('Alt+V en Escaneo sigue sin hacer nada', () => {
    expect(accionCaja(t('v', { alt: true }), ESCANEO)).toBe('ninguna')
  })
  it('respeta la reasignación de consultar_precio en el mapa', () => {
    const R: ContextoCaja = {
      ...ESCANEO,
      mapa: crearMapa(ATAJOS.map((a) => (a.accion === 'consultar_precio' ? { ...a, tecla: 'F9' } : a))),
    }
    expect(accionCaja(t('F9'), R)).toBe('abrir_consultor')
    expect(accionCaja(t('F9'), { ...R, turno: 'sin_turno' })).toBe('abrir_consultor')
    expect(accionCaja(t('v'), R)).toBe('ninguna')
  })
  it('con el consultor abierto (modal): Enter consulta, Esc y Alt+V cierran, las letras van al campo', () => {
    const CONSULTOR: ContextoCaja = { ...ESCANEO, turno: 'sin_turno', modalAbierto: true }
    expect(accionCaja(t('Enter'), CONSULTOR)).toBe('confirmar')
    expect(accionCaja(t('Escape'), CONSULTOR)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), CONSULTOR)).toBe('cancelar')
    for (const k of ['v', 'a', 'm', 'r', '7', 'Delete']) {
      expect(accionCaja(t(k), CONSULTOR), k).toBe('ninguna')
    }
  })
})

// ---------------------------------------------------------------------------
// T-PC1-14: tickets en espera (F3 enviar_espera, Q ver_espera) y modal Q.
// ---------------------------------------------------------------------------

// RF-02, RF-27, RN-15, CP-46, RNF-16: F3 y Q operan en Escaneo con turno
// abierto y fuera de ráfagas; en Búsqueda y Modal no disparan comandos;
// en esperaAbierta ↑/↓ navegan con repeat, Enter retoma y Esc/Alt+V cierran.
describe('teclado caja: tickets en espera F3 y Q (T-PC1-14)', () => {
  const ESPERA: ContextoCaja = { ...ESCANEO, modalAbierto: true, esperaAbierta: true }

  it('F3 → enviar_espera y Q/q → ver_espera en Escaneo con turno abierto', () => {
    expect(accionCaja(t('F3'), ESCANEO)).toBe('enviar_espera')
    expect(accionCaja(t('q'), ESCANEO)).toBe('ver_espera')
    expect(accionCaja(t('Q'), ESCANEO)).toBe('ver_espera')
    expect(accionCaja(t('Q', { shift: true }), ESCANEO)).toBe('ver_espera')
  })

  it('se ignoran sin turno, cargando, error, repetidas, con modificadores, sin mapa o en ráfaga', () => {
    for (const turno of ['sin_turno', 'cargando', 'error'] as const) {
      expect(accionCaja(t('F3'), { ...ESCANEO, turno }), `F3 ${turno}`).toBe('ninguna')
      expect(accionCaja(t('q'), { ...ESCANEO, turno }), `q ${turno}`).toBe('ninguna')
    }
    expect(accionCaja(t('F3', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('q', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('q', { ctrl: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('q', { alt: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('q', { meta: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('F3', { ctrl: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('F3', { alt: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('q'), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('Q'), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('F3'), { ...ESCANEO, mapa: null })).toBe('ninguna')
    expect(accionCaja(t('q'), { ...ESCANEO, mapa: null })).toBe('ninguna')
  })

  it('en Búsqueda Q escribe letra (ninguna) y F3 no pausa el ticket', () => {
    expect(accionCaja(t('q'), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('Q', { shift: true }), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('F3'), BUSQUEDA)).toBe('ninguna')
  })

  it('en esperaAbierta: ↑/↓ navegan (incl. repeat), Enter confirma, Esc/Alt+V cancelan y letras se ignoran', () => {
    expect(accionCaja(t('ArrowUp'), ESPERA)).toBe('espera_anterior')
    expect(accionCaja(t('ArrowUp', { repeat: true }), ESPERA)).toBe('espera_anterior')
    expect(accionCaja(t('ArrowDown'), ESPERA)).toBe('espera_siguiente')
    expect(accionCaja(t('ArrowDown', { repeat: true }), ESPERA)).toBe('espera_siguiente')
    expect(accionCaja(t('ArrowUp', { ctrl: true }), ESPERA)).toBe('ninguna')
    expect(accionCaja(t('ArrowDown', { alt: true }), ESPERA)).toBe('ninguna')

    expect(accionCaja(t('Enter'), ESPERA)).toBe('confirmar')
    expect(accionCaja(t('Enter', { repeat: true }), ESPERA)).toBe('ninguna')
    expect(accionCaja(t('Escape'), ESPERA)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), ESPERA)).toBe('cancelar')
    expect(accionCaja(t('V', { alt: true }), ESPERA)).toBe('cancelar')

    for (const k of [t('q'), t('a'), t('m'), t('r'), t('F3'), t('Delete')]) {
      expect(accionCaja(k, ESPERA), k.key).toBe('ninguna')
    }

    // Mientras espera respuesta del backend, ninguna tecla opera el modal.
    const ESPERA_ENVIANDO: ContextoCaja = { ...ESPERA, enviando: true }
    for (const k of [t('ArrowUp'), t('ArrowDown'), t('Enter'), t('Escape'), t('v', { alt: true })]) {
      expect(accionCaja(k, ESPERA_ENVIANDO), `enviando ${k.key}`).toBe('ninguna')
    }
  })

  // CP-98 (propuesta 0138): 1 a 9 retoman el de esa fila y Tab escribe la seña.
  it('en la lista: 1 a 9 y Tab; en ráfaga, repetidas, con modificadores o con la pregunta de descartar, nada', () => {
    for (const k of ['1', '5', '9']) {
      expect(accionCaja(t(k), ESPERA), k).toBe('espera_numero')
      expect(accionCaja(t(k), { ...ESPERA, enRafaga: true }), k).toBe('ninguna')
      expect(accionCaja(t(k, { repeat: true }), ESPERA), k).toBe('ninguna')
      expect(accionCaja(t(k, { alt: true }), ESPERA), k).toBe('ninguna')
      expect(accionCaja(t(k), { ...ESPERA, esperaPregunta: true }), k).toBe('ninguna')
      expect(accionCaja(t(k), { ...ESPERA, enviando: true }), k).toBe('ninguna')
      expect(accionCaja(t(k), AYUDA), k).toBe('ninguna')
    }
    expect(accionCaja(t('0'), ESPERA)).toBe('ninguna')
    expect(accionCaja(t('Tab'), ESPERA)).toBe('espera_sena')
    expect(accionCaja(t('Tab'), { ...ESPERA, esperaPregunta: true })).toBe('ninguna')
  })

  it('escribiendo la seña, los números y las flechas son del campo; Enter y Esc siguen', () => {
    const SENA: ContextoCaja = { ...ESPERA, esperaSena: true }
    for (const k of ['1', '9', 'a', 'Tab', 'ArrowUp', 'ArrowDown']) expect(accionCaja(t(k), SENA), k).toBe('ninguna')
    expect(accionCaja(t('Enter'), SENA)).toBe('confirmar')
    expect(accionCaja(t('Escape'), SENA)).toBe('cancelar')
  })

  it('en otros modales (sin esperaAbierta) ↑/↓ siguen siendo ninguna', () => {
    expect(accionCaja(t('ArrowUp'), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
    expect(accionCaja(t('ArrowDown'), AYUDA)).toBe('ninguna')
    expect(accionCaja(t('q'), AYUDA)).toBe('ninguna')
    expect(accionCaja(t('F3'), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
  })

  it('respeta reasignación en el mapa y marca ver_espera/enviar_espera habilitadas en ayuda H', () => {
    const MAPA_REASIGNADO = crearMapa(
      ATAJOS.map((a) => {
        if (a.accion === 'ver_espera') return { ...a, tecla: 'Alt+Q' }
        if (a.accion === 'enviar_espera') return { ...a, tecla: 'F9' }
        return a
      }),
    )
    const R: ContextoCaja = { ...ESCANEO, mapa: MAPA_REASIGNADO }
    expect(accionCaja(t('q', { alt: true }), R)).toBe('ver_espera')
    expect(accionCaja(t('q'), R)).toBe('ninguna')
    expect(accionCaja(t('F9'), R)).toBe('enviar_espera')
    expect(accionCaja(t('F3'), R)).toBe('ninguna')

    const filas = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS)
    expect(filas.find((f) => f.accion === 'ver_espera')).toMatchObject({ disponible: true, nota: null, tecla: 'Q' })
    expect(filas.find((f) => f.accion === 'enviar_espera')).toMatchObject({ disponible: true, nota: null, tecla: 'F3' })
  })
})

// ---------------------------------------------------------------------------
// T-PC1-15: clientes y cuenta corriente (W asignar_cliente, Alt+W
// cobro_cuenta_corriente), modales clienteAbierto/cobroCCAbierto y fiado_enabled.
// ---------------------------------------------------------------------------

// RF-21, RF-27, RN-15, CP-46, RNF-16, 10.5: W y Alt+W operan en Escaneo con
// turno abierto cuando fiadoHabilitado !== false; con fiadoHabilitado === false
// devuelven no_disponible; modales de cliente/CC aíslan letras y navegan ↑/↓.
describe('teclado caja: clientes W y Alt+W (T-PC1-15)', () => {
  const CLIENTE_MODAL: ContextoCaja = { ...ESCANEO, modalAbierto: true, clienteAbierto: true }
  const COBRO_CC_MODAL: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroCCAbierto: true }

  it('W → abrir_asignar_cliente y Alt+W → abrir_cobro_cc en Escaneo con turno abierto', () => {
    expect(accionCaja(t('w'), ESCANEO)).toBe('abrir_asignar_cliente')
    expect(accionCaja(t('W'), ESCANEO)).toBe('abrir_asignar_cliente')
    expect(accionCaja(t('W', { shift: true }), ESCANEO)).toBe('abrir_asignar_cliente')
    expect(accionCaja(t('w', { alt: true }), ESCANEO)).toBe('abrir_cobro_cc')
    expect(accionCaja(t('W', { alt: true }), ESCANEO)).toBe('abrir_cobro_cc')
  })

  it('con fiadoHabilitado=false, W y Alt+W devuelven no_disponible en Escaneo con turno abierto', () => {
    const SIN_FIADO: ContextoCaja = { ...ESCANEO, fiadoHabilitado: false }
    expect(accionCaja(t('w'), SIN_FIADO)).toBe('no_disponible')
    expect(accionCaja(t('w', { alt: true }), SIN_FIADO)).toBe('no_disponible')
  })

  it('se ignoran sin turno, cargando, error, repetidas, con Ctrl/Meta, en ráfaga o sin mapa', () => {
    for (const turno of ['sin_turno', 'cargando', 'error'] as const) {
      expect(accionCaja(t('w'), { ...ESCANEO, turno }), `w ${turno}`).toBe('ninguna')
      expect(accionCaja(t('w', { alt: true }), { ...ESCANEO, turno }), `Alt+w ${turno}`).toBe('ninguna')
    }
    expect(accionCaja(t('w', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('w', { alt: true, repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('w', { ctrl: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('w', { meta: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('w', { ctrl: true, alt: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('w'), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('W'), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('w'), { ...ESCANEO, mapa: null })).toBe('ninguna')
    expect(accionCaja(t('w', { alt: true }), { ...ESCANEO, mapa: null })).toBe('ninguna')
  })

  it('en Búsqueda W escribe letra (ninguna) y Alt+W no abre cobro CC', () => {
    expect(accionCaja(t('w'), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('W', { shift: true }), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('w', { alt: true }), BUSQUEDA)).toBe('ninguna')
  })

  it('en clienteAbierto: ↑/↓ navegan (incl. repeat), Enter confirma, Esc/Alt+V cancelan y letras se ignoran', () => {
    expect(accionCaja(t('ArrowUp'), CLIENTE_MODAL)).toBe('cliente_anterior')
    expect(accionCaja(t('ArrowUp', { repeat: true }), CLIENTE_MODAL)).toBe('cliente_anterior')
    expect(accionCaja(t('ArrowDown'), CLIENTE_MODAL)).toBe('cliente_siguiente')
    expect(accionCaja(t('ArrowDown', { repeat: true }), CLIENTE_MODAL)).toBe('cliente_siguiente')
    expect(accionCaja(t('ArrowUp', { ctrl: true }), CLIENTE_MODAL)).toBe('ninguna')
    expect(accionCaja(t('ArrowDown', { alt: true }), CLIENTE_MODAL)).toBe('ninguna')

    expect(accionCaja(t('Enter'), CLIENTE_MODAL)).toBe('confirmar')
    expect(accionCaja(t('Enter', { repeat: true }), CLIENTE_MODAL)).toBe('ninguna')
    expect(accionCaja(t('Escape'), CLIENTE_MODAL)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), CLIENTE_MODAL)).toBe('cancelar')
    for (const k of [t('w'), t('a'), t('m'), t('f'), t('Delete'), t('w', { alt: true })]) {
      expect(accionCaja(k, CLIENTE_MODAL), JSON.stringify(k)).toBe('ninguna')
    }
    const CLIENTE_ENVIANDO: ContextoCaja = { ...CLIENTE_MODAL, enviando: true }
    for (const k of [t('ArrowUp'), t('ArrowDown'), t('Enter'), t('Escape'), t('v', { alt: true })]) {
      expect(accionCaja(k, CLIENTE_ENVIANDO), `enviando ${k.key}`).toBe('ninguna')
    }
  })

  it('en cobroCCAbierto: Enter confirma, Esc/Alt+V cancelan y letras/flechas van al modal', () => {
    expect(accionCaja(t('Enter'), COBRO_CC_MODAL)).toBe('confirmar')
    expect(accionCaja(t('Enter', { repeat: true }), COBRO_CC_MODAL)).toBe('ninguna')
    expect(accionCaja(t('Escape'), COBRO_CC_MODAL)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), COBRO_CC_MODAL)).toBe('cancelar')
    for (const k of [t('w'), t('f'), t('m'), t('ArrowUp'), t('ArrowDown'), t('Delete')]) {
      expect(accionCaja(k, COBRO_CC_MODAL), k.key).toBe('ninguna')
    }
    expect(accionCaja(t('Enter'), { ...COBRO_CC_MODAL, enviando: true })).toBe('ninguna')
    expect(accionCaja(t('Escape'), { ...COBRO_CC_MODAL, enviando: true })).toBe('ninguna')
  })

  it('respeta reasignación en el mapa y marca asignar_cliente/cobro_cuenta_corriente habilitadas en ayuda H', () => {
    const MAPA_REASIGNADO = crearMapa(
      ATAJOS.map((a) => {
        if (a.accion === 'asignar_cliente') return { ...a, tecla: 'F9' }
        if (a.accion === 'cobro_cuenta_corriente') return { ...a, tecla: 'Alt+K' }
        return a
      }),
    )
    const R: ContextoCaja = { ...ESCANEO, mapa: MAPA_REASIGNADO }
    expect(accionCaja(t('F9'), R)).toBe('abrir_asignar_cliente')
    expect(accionCaja(t('w'), R)).toBe('ninguna')
    expect(accionCaja(t('k', { alt: true }), R)).toBe('abrir_cobro_cc')
    expect(accionCaja(t('w', { alt: true }), R)).toBe('ninguna')

    const filas = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS)
    expect(filas.find((f) => f.accion === 'asignar_cliente')).toMatchObject({ disponible: true, nota: null, tecla: 'W' })
    expect(filas.find((f) => f.accion === 'cobro_cuenta_corriente')).toMatchObject({
      disponible: true,
      nota: null,
      tecla: 'Alt+W',
    })
  })
})

// ---------------------------------------------------------------------------
// T-PC1-16: cobro en efectivo/fiado (Espacio abrir_cobro, ModalCobro con
// selector 1/5, F5-F8/J/P, subpaso pin) y cancelación F11 (cancelar_ticket).
// ---------------------------------------------------------------------------

// RF-27, RF-47, RF-67, RN-15, RN-21, CP-31, CP-37, CP-46, RNF-16, Sec. 5:
// comandos Espacio y F11 en Escaneo, modos internos de ModalCobro (selector,
// efectivo, fiado, pin), ModalCancelarTicket y reasignación de atajos.json.
describe('teclado caja: cobro Espacio/ModalCobro y cancelar F11 (T-PC1-16)', () => {
  const COBRO_SELECTOR: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'selector' }
  const COBRO_EFECTIVO: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'efectivo' }
  const COBRO_FIADO: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'fiado' }
  const COBRO_PIN: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'pin' }
  const CANCELAR_MODAL: ContextoCaja = { ...ESCANEO, modalAbierto: true, cancelarAbierto: true }

  it('Espacio → abrir_cobro y F11 → cancelar_ticket en Escaneo con turno abierto', () => {
    expect(accionCaja(t(' '), ESCANEO)).toBe('abrir_cobro')
    expect(accionCaja(t('F11'), ESCANEO)).toBe('cancelar_ticket')

    for (const turno of ['sin_turno', 'cargando', 'error'] as const) {
      expect(accionCaja(t(' '), { ...ESCANEO, turno }), `Espacio ${turno}`).toBe('ninguna')
      expect(accionCaja(t('F11'), { ...ESCANEO, turno }), `F11 ${turno}`).toBe('ninguna')
    }
    expect(accionCaja(t(' ', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('F11', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t(' ', { ctrl: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('F11', { meta: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t(' '), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t(' '), { ...ESCANEO, mapa: null })).toBe('ninguna')
    expect(accionCaja(t('F11'), { ...ESCANEO, mapa: null })).toBe('ninguna')

    // En Búsqueda o con otro modal abierto no disparan abrir_cobro ni cancelar_ticket.
    expect(accionCaja(t(' '), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('F11'), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t(' '), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
    expect(accionCaja(t('F11'), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
  })

  // T-DIS-05, decisión 13: los medios se eligen con Alt+1…Alt+5 (sin Alt, los dígitos no eligen medio).
  it('en ModalCobro selector: Alt+1/Alt+5 eligen medio, Alt+2/3/4 eligen medio manual (o no_disponible sin cuentas), F5-F8/J/P ignorados, Esc/Alt+V cancelan', () => {
    expect(accionCaja(t('1', { alt: true }), COBRO_SELECTOR)).toBe('elegir_efectivo')
    expect(accionCaja(t('5', { alt: true }), COBRO_SELECTOR)).toBe('elegir_fiado')
    expect(accionCaja(t('5', { alt: true }), { ...COBRO_SELECTOR, fiadoHabilitado: false })).toBe('fiado_apagado')
    expect(accionCaja(t('1'), COBRO_SELECTOR)).toBe('ninguna')
    expect(accionCaja(t('5'), COBRO_SELECTOR)).toBe('ninguna')
    // T-PC1-23 cambia a propósito esta aserción: 2/3/4 ya están habilitados cuando hay cuentas
    // y devuelven 'no_disponible' cuando su medio está deshabilitado (*Habilitada: false).
    expect(accionCaja(t('2', { alt: true }), { ...COBRO_SELECTOR, transferenciaHabilitada: false })).toBe('sin_cuenta_transferencia')
    expect(accionCaja(t('3', { alt: true }), { ...COBRO_SELECTOR, qrHabilitado: false })).toBe('sin_cuenta_qr')
    expect(accionCaja(t('4', { alt: true }), { ...COBRO_SELECTOR, tarjetaHabilitada: false })).toBe('sin_cuenta_tarjeta')
    for (const noAhora of [t('F5'), t('F6'), t('F7'), t('F8'), t('j'), t('p'), t('a'), t('r'), t('w'), t('m')]) {
      expect(accionCaja(noAhora, COBRO_SELECTOR), noAhora.key).toBe('ninguna')
    }
    expect(accionCaja(t('1', { alt: true }), { ...COBRO_SELECTOR, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('Enter'), COBRO_SELECTOR)).toBe('confirmar')
    expect(accionCaja(t('Escape'), COBRO_SELECTOR)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), COBRO_SELECTOR)).toBe('cancelar')
  })

  it('en ModalCobro efectivo y fiado: F5-F8/J/P operan desde el mapa, 1..5 van al campo y letras de Escaneo se aíslan', () => {
    for (const ctx of [COBRO_EFECTIVO, COBRO_FIADO]) {
      expect(accionCaja(t('F5'), ctx)).toBe('billete_1000')
      expect(accionCaja(t('F6'), ctx)).toBe('billete_2000')
      expect(accionCaja(t('F7'), ctx)).toBe('billete_10000')
      expect(accionCaja(t('F8'), ctx)).toBe('billete_20000')
      expect(accionCaja(t('j'), ctx)).toBe('justo')
      expect(accionCaja(t('J'), ctx)).toBe('justo')
      expect(accionCaja(t('p'), ctx)).toBe('confirmar_imprimir')
      expect(accionCaja(t('P'), ctx)).toBe('confirmar_imprimir')
      expect(accionCaja(t('Enter'), ctx)).toBe('confirmar')
      expect(accionCaja(t('Escape'), ctx)).toBe('cancelar')
      expect(accionCaja(t('v', { alt: true }), ctx)).toBe('cancelar')

      for (const n of ['1', '2', '3', '4', '5', 'Backspace', 'a', 'f', 'w', 'm', 'r']) {
        expect(accionCaja(t(n), ctx), `${ctx.cobroPaso} ${n}`).toBe('ninguna')
      }
      expect(accionCaja(t('F5', { repeat: true }), ctx)).toBe('ninguna')
      expect(accionCaja(t('j'), { ...ctx, enRafaga: true })).toBe('ninguna')
      expect(accionCaja(t('F5'), { ...ctx, enRafaga: true })).toBe('ninguna')
      expect(accionCaja(t('p'), { ...ctx, enviando: true })).toBe('ninguna')
      expect(accionCaja(t('Enter'), { ...ctx, enviando: true })).toBe('ninguna')
      expect(accionCaja(t('Escape'), { ...ctx, enviando: true })).toBe('ninguna')
    }
  })

  // RF-21, RN-15 (T-NUE-108, M3): con el aviso «Elegí un cliente para fiar (W)» a la vista, W elige el cliente.
  it('en ModalCobro, con el aviso de fiado sin cliente, W abre Asignar cliente; en un campo de texto o en ráfaga no', () => {
    for (const cobroPaso of ['efectivo', 'transferencia', 'qr', 'tarjeta'] as const) {
      const ctx: ContextoCaja = { ...COBRO_EFECTIVO, cobroPaso, cobroFaltaCliente: true }
      expect(accionCaja(t('w'), ctx), cobroPaso).toBe('abrir_asignar_cliente')
      expect(accionCaja(t('W'), ctx), cobroPaso).toBe('abrir_asignar_cliente')
      expect(accionCaja(t('w'), { ...ctx, enCampoTexto: true }), cobroPaso).toBe('ninguna')
      expect(accionCaja(t('w'), { ...ctx, enRafaga: true }), cobroPaso).toBe('ninguna')
      expect(accionCaja(t('w', { repeat: true }), ctx), cobroPaso).toBe('ninguna')
      expect(accionCaja(t('w'), { ...ctx, enviando: true }), cobroPaso).toBe('ninguna')
      expect(accionCaja(t('w'), { ...ctx, cobroFaltaCliente: false }), cobroPaso).toBe('ninguna')
      expect(accionCaja(t('m'), ctx), cobroPaso).toBe('ninguna')
      expect(accionCaja(t('j'), ctx), cobroPaso).toBe('justo')
    }
    expect(accionCaja(t('w'), { ...COBRO_PIN, cobroFaltaCliente: true })).toBe('ninguna')
  })

  it('en ModalCobro subpaso pin: F5-F8/J/P y dígitos quedan aislados; solo Enter confirma y Esc/Alt+V cancelan', () => {
    for (const k of [t('F5'), t('F6'), t('F7'), t('F8'), t('j'), t('p'), t('1'), t('5'), t('a'), t('w')]) {
      expect(accionCaja(k, COBRO_PIN), `pin ${k.key}`).toBe('ninguna')
    }
    expect(accionCaja(t('Enter'), COBRO_PIN)).toBe('confirmar')
    expect(accionCaja(t('Escape'), COBRO_PIN)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), COBRO_PIN)).toBe('cancelar')
    expect(accionCaja(t('Enter'), { ...COBRO_PIN, enviando: true })).toBe('ninguna')
  })

  it('en ModalCancelarTicket (ignorar): letras escriben motivo, Enter confirma, Esc/Alt+V cancelan', () => {
    for (const k of [t('a'), t('j'), t('p'), t('w'), t('f'), t('F11'), t('ArrowUp'), t('ArrowDown')]) {
      expect(accionCaja(k, CANCELAR_MODAL), k.key).toBe('ninguna')
    }
    expect(accionCaja(t('Enter'), CANCELAR_MODAL)).toBe('confirmar')
    expect(accionCaja(t('Escape'), CANCELAR_MODAL)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), CANCELAR_MODAL)).toBe('cancelar')
    expect(accionCaja(t('Enter'), { ...CANCELAR_MODAL, enviando: true })).toBe('ninguna')
  })

  it('respeta reasignación en el mapa para cobrar, cancelar_ticket y atajos del modo cobro', () => {
    const MAPA_REASIGNADO = crearMapa(
      ATAJOS.map((a) => {
        if (a.accion === 'cobrar') return { ...a, tecla: 'F9' }
        if (a.accion === 'cancelar_ticket') return { ...a, tecla: 'F10' }
        if (a.accion === 'billete_2000') return { ...a, tecla: 'F9' }
        if (a.accion === 'justo') return { ...a, tecla: 'K' }
        if (a.accion === 'confirmar_imprimir') return { ...a, tecla: 'Alt+P' }
        return a
      }),
    )
    const R_ESC: ContextoCaja = { ...ESCANEO, mapa: MAPA_REASIGNADO }
    expect(accionCaja(t('F9'), R_ESC)).toBe('abrir_cobro')
    expect(accionCaja(t(' '), R_ESC)).toBe('ninguna')
    expect(accionCaja(t('F10'), R_ESC)).toBe('cancelar_ticket')
    expect(accionCaja(t('F11'), R_ESC)).toBe('ninguna')

    const R_COBRO: ContextoCaja = { ...COBRO_EFECTIVO, mapa: MAPA_REASIGNADO }
    expect(accionCaja(t('F9'), R_COBRO)).toBe('billete_2000')
    expect(accionCaja(t('F6'), R_COBRO)).toBe('ninguna')
    expect(accionCaja(t('k'), R_COBRO)).toBe('justo')
    expect(accionCaja(t('j'), R_COBRO)).toBe('ninguna')
    expect(accionCaja(t('p', { alt: true }), R_COBRO)).toBe('confirmar_imprimir')
    expect(accionCaja(t('p'), R_COBRO)).toBe('ninguna')
  })
})

// RF-47 RN-15 CP-04 @PC-1 HU-04 (T-PC1-17): «P en modo Escaneo reimprime ese
// ticket». La reimpresión es la última venta Confirmada del dispositivo, de
// cualquier turno, y no toca el ticket en curso: anda con turno abierto o sin
// turno, con un aviso visible y con texto en el campo de código. No en ráfaga,
// repetida, con Ctrl/Meta/Alt ni sin mapa. En Búsqueda la p escribe; en los
// modales no es comando, salvo en el cobro, donde P sigue siendo
// confirmar_imprimir (RF-67, sin cambios).
describe('teclado caja: Alt+P reimprime el último ticket (T-PC1-17, T-DIS-11)', () => {
  // T-PC1-19 cambia a propósito esta aserción: abrir_cajon (G) ya está.
  it('reimprimir_ultimo y abrir_cajon (G) están en ACCIONES_IMPLEMENTADAS', () => {
    expect(ACCIONES_IMPLEMENTADAS.has('reimprimir_ultimo')).toBe(true)
    expect(ACCIONES_IMPLEMENTADAS.has('abrir_cajon')).toBe(true)
  })

  // RF-47: reimprime Alt+P; desde FIX-20261231 (pedido del Dueño) también la P sola.
  it('Alt+P (también con Bloq Mayús o Shift) en Escaneo → reimprimir_ultimo', () => {
    expect(accionCaja(t('p', { alt: true }), ESCANEO)).toBe('reimprimir_ultimo')
    expect(accionCaja(t('P', { alt: true }), ESCANEO)).toBe('reimprimir_ultimo')
    expect(accionCaja(t('P', { alt: true, shift: true }), ESCANEO)).toBe('reimprimir_ultimo')
  })

  it('RF-47: p, P y Shift+P sin Alt también reimprimen en Escaneo', () => {
    expect(accionCaja(t('p'), ESCANEO)).toBe('reimprimir_ultimo')
    expect(accionCaja(t('P'), ESCANEO)).toBe('reimprimir_ultimo')
    expect(accionCaja(t('P', { shift: true }), ESCANEO)).toBe('reimprimir_ultimo')
  })

  it('de cualquier turno y sin tocar el ticket en curso: sin turno, con aviso y con entrada', () => {
    expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, turno: 'sin_turno' })).toBe('reimprimir_ultimo')
    expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, aviso: true })).toBe('reimprimir_ultimo')
    expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, hayEntrada: true })).toBe('reimprimir_ultimo')
    expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, tieneMultiplicador: true })).toBe('reimprimir_ultimo')
  })

  it('mientras carga o con error de turno, no', () => {
    expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, turno: 'cargando' })).toBe('ninguna')
    expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, turno: 'error' })).toBe('ninguna')
  })

  it('repetida, en ráfaga del lector, con Ctrl/Meta/Alt o sin mapa, no', () => {
    expect(accionCaja(t('p', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('p', { ctrl: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('p', { meta: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('p', { alt: true, repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, mapa: null })).toBe('ninguna')
  })

  it('RN-15: en Búsqueda la p escribe (no reimprime)', () => {
    expect(accionCaja(t('p'), BUSQUEDA)).toBe('ninguna')
    expect(accionCaja(t('P', { shift: true }), BUSQUEDA)).toBe('ninguna')
  })

  it('RN-15: en los modales no reimprime; en el cobro P sigue siendo confirmar_imprimir', () => {
    const cobro = { ...ESCANEO, modalAbierto: true, cobroAbierto: true }
    expect(accionCaja(t('p'), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
    expect(accionCaja(t('p'), AYUDA)).toBe('ninguna')
    expect(accionCaja(t('p'), { ...ESCANEO, modalAbierto: true, esperaAbierta: true })).toBe('ninguna')
    expect(accionCaja(t('p'), { ...ESCANEO, modalAbierto: true, clienteAbierto: true })).toBe('ninguna')
    expect(accionCaja(t('p'), { ...ESCANEO, modalAbierto: true, cancelarAbierto: true })).toBe('ninguna')
    expect(accionCaja(t('p'), { ...cobro, cobroPaso: 'selector' })).toBe('ninguna')
    expect(accionCaja(t('p'), { ...cobro, cobroPaso: 'pin' })).toBe('ninguna')
    expect(accionCaja(t('p'), { ...cobro, cobroPaso: 'efectivo' })).toBe('confirmar_imprimir')
    expect(accionCaja(t('p'), { ...cobro, cobroPaso: 'fiado' })).toBe('confirmar_imprimir')
  })

  // T-PC1-19 cambia a propósito esta aserción: G ya abre el cajón.
  it('G (abrir_cajon) ya está disponible', () => {
    expect(accionCaja(t('g'), ESCANEO)).toBe('abrir_cajon')
  })

  it('RF-27: sigue al mapa si se reasigna reimprimir_ultimo', () => {
    const reasignado = crearMapa(ATAJOS.map((a) => (a.accion === 'reimprimir_ultimo' ? { ...a, tecla: 'Alt+K' } : a)))
    const ctx: ContextoCaja = { ...ESCANEO, mapa: reasignado }
    expect(accionCaja(t('k', { alt: true }), ctx)).toBe('reimprimir_ultimo')
    expect(accionCaja(t('p', { alt: true }), ctx)).toBe('ninguna')
    // El P del cobro no depende de reimprimir_ultimo.
    expect(accionCaja(t('p'), { ...ctx, modalAbierto: true, cobroAbierto: true, cobroPaso: 'efectivo' })).toBe('confirmar_imprimir')
  })
})

// ---------------------------------------------------------------------------
// T-PC1-18: movimientos y cierres de caja (R retiro, Alt+I ingreso, Y pago a
// proveedor, F2 declaración, X Cierre X, Z Cierre Z, F6 reimprimir cierre).
// ---------------------------------------------------------------------------

// RF-20 RF-50 RF-69 RN-15 Sec. 5, @PC-1 HU-18 HU-20, supuestos 2, 6 y 12 de
// 02-plan.md: en Escaneo con turno abierto R, Alt+I, Y, F2, X y Z abren su
// modal; con un ticket en curso también (no lo tocan), salvo Z, que avisa
// «Cobrá, cancelá o poné en espera el ticket antes de cerrar.». F6 anda con y
// sin turno (como P). Sin turno, las demás siguen como hoy (nada). En el modal
// de efectivo F6 sigue siendo el billete de $2.000 (RF-67). En Búsqueda las
// letras escriben (CP-25).
describe('teclado caja: movimientos y cierres de caja (T-PC1-18)', () => {
  const ABRE: Array<[string, TeclaCaja, string]> = [
    ['R retiro', t('r'), 'abrir_retiro'],
    ['R con Bloq Mayús', t('R'), 'abrir_retiro'],
    ['Shift+R', t('R', { shift: true }), 'abrir_retiro'],
    ['Alt+I ingreso de valores', t('i', { alt: true }), 'abrir_ingreso'],
    ['Alt+I con Bloq Mayús', t('I', { alt: true }), 'abrir_ingreso'],
    ['Y pago a proveedor', t('y'), 'abrir_pago_proveedor'],
    ['F2 declaración de caja', t('F2'), 'abrir_declaracion'],
    ['X Cierre X', t('x'), 'abrir_cierre_x'],
    ['Z Cierre Z', t('z'), 'abrir_cierre_z'],
    ['Z con Bloq Mayús', t('Z'), 'abrir_cierre_z'],
    ['F6 reimprimir cierre', t('F6'), 'abrir_reimprimir_cierre'],
  ]

  it('las 7 acciones de T-PC1-18 están en ACCIONES_IMPLEMENTADAS', () => {
    for (const acc of [
      'retiro',
      'pago_proveedores',
      'ingreso_valores',
      'declaracion_caja',
      'cierre_x',
      'cierre_z',
      'reimprimir_cierres',
    ]) {
      expect(ACCIONES_IMPLEMENTADAS.has(acc), acc).toBe(true)
    }
  })

  for (const [nombre, tecla, quiero] of ABRE) {
    it(`${nombre} en Escaneo con turno → ${quiero}`, () => {
      expect(accionCaja(tecla, ESCANEO)).toBe(quiero)
    })
  }

  it('supuesto 12: con un ticket en curso R, Alt+I, Y, F2, X y F6 abren igual (no tocan el ticket)', () => {
    const conTicket: ContextoCaja = { ...ESCANEO, ticketConItems: true, hayEntrada: true }
    expect(accionCaja(t('r'), conTicket)).toBe('abrir_retiro')
    expect(accionCaja(t('i', { alt: true }), conTicket)).toBe('abrir_ingreso')
    expect(accionCaja(t('y'), conTicket)).toBe('abrir_pago_proveedor')
    expect(accionCaja(t('F2'), conTicket)).toBe('abrir_declaracion')
    expect(accionCaja(t('x'), conTicket)).toBe('abrir_cierre_x')
    expect(accionCaja(t('F6'), conTicket)).toBe('abrir_reimprimir_cierre')
  })

  it('supuesto 2: Z con un ticket en curso con ítems avisa y no abre; con el ticket vacío abre', () => {
    expect(accionCaja(t('z'), { ...ESCANEO, ticketConItems: true })).toBe('avisar_ticket_en_curso')
    expect(accionCaja(t('Z', { shift: true }), { ...ESCANEO, ticketConItems: true })).toBe('avisar_ticket_en_curso')
    expect(accionCaja(t('z'), { ...ESCANEO, ticketConItems: false })).toBe('abrir_cierre_z')
  })

  it('supuesto 6: F6 anda sin turno (y con un aviso visible); mientras carga o con error, no', () => {
    expect(accionCaja(t('F6'), { ...ESCANEO, turno: 'sin_turno' })).toBe('abrir_reimprimir_cierre')
    expect(accionCaja(t('F6'), { ...ESCANEO, aviso: true })).toBe('abrir_reimprimir_cierre')
    expect(accionCaja(t('F6'), { ...ESCANEO, turno: 'cargando' })).toBe('ninguna')
    expect(accionCaja(t('F6'), { ...ESCANEO, turno: 'error' })).toBe('ninguna')
  })

  it('RF-20: sin turno (o cargando, o con error) R, Alt+I, Y, F2, X y Z no hacen nada', () => {
    for (const turno of ['sin_turno', 'cargando', 'error'] as const) {
      for (const k of [t('r'), t('i', { alt: true }), t('y'), t('F2'), t('x'), t('z')]) {
        expect(accionCaja(k, { ...ESCANEO, turno }), `${turno} ${JSON.stringify(k)}`).toBe('ninguna')
      }
    }
  })

  it('repetidas, en ráfaga del lector, con Ctrl/Meta o sin mapa, no', () => {
    for (const [, tecla] of ABRE) {
      const k = JSON.stringify(tecla)
      expect(accionCaja({ ...tecla, repeat: true }, ESCANEO), `repeat ${k}`).toBe('ninguna')
      expect(accionCaja({ ...tecla, ctrlKey: true }, ESCANEO), `ctrl ${k}`).toBe('ninguna')
      expect(accionCaja({ ...tecla, metaKey: true }, ESCANEO), `meta ${k}`).toBe('ninguna')
      expect(accionCaja(tecla, { ...ESCANEO, mapa: null }), `sin mapa ${k}`).toBe('ninguna')
    }
    for (const k of [t('r'), t('y'), t('x'), t('z'), t('R'), t('Z')]) {
      expect(accionCaja(k, { ...ESCANEO, enRafaga: true }), `ráfaga ${k.key}`).toBe('ninguna')
    }
  })

  it('Alt+R, Alt+Y y Alt+X no son estas acciones; I sola no es ingreso', () => {
    expect(accionCaja(t('r', { alt: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('y', { alt: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('x', { alt: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('i'), ESCANEO)).toBe('ninguna')
  })

  it('CP-25 RN-15: en Búsqueda r, y, x, z escriben; F2, F6 y Alt+I no abren nada', () => {
    for (const k of [t('r'), t('y'), t('x'), t('z'), t('R', { shift: true }), t('F2'), t('F6'), t('i', { alt: true })]) {
      expect(accionCaja(k, BUSQUEDA), JSON.stringify(k)).toBe('ninguna')
    }
  })

  it('RF-67: en el modal de efectivo F6 sigue siendo el billete de $2.000; en el selector y el PIN, nada', () => {
    const cobro: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true }
    expect(accionCaja(t('F6'), { ...cobro, cobroPaso: 'efectivo' })).toBe('billete_2000')
    expect(accionCaja(t('F6'), { ...cobro, cobroPaso: 'fiado' })).toBe('billete_2000')
    expect(accionCaja(t('F6'), { ...cobro, cobroPaso: 'selector' })).toBe('ninguna')
    expect(accionCaja(t('F6'), { ...cobro, cobroPaso: 'pin' })).toBe('ninguna')
    expect(accionCaja(t('F6'), { ...cobro, cobroPaso: 'efectivo', turno: 'sin_turno' })).toBe('billete_2000')
  })

  it('RN-15: en los modales de caja (R, Alt+I, F2, X, Z) las letras y las teclas de caja no son comandos; Enter confirma y Esc/Alt+V cancelan', () => {
    const modal: ContextoCaja = { ...ESCANEO, modalAbierto: true }
    for (const k of [t('r'), t('y'), t('x'), t('z'), t('a'), t('p'), t('F2'), t('F6'), t('i', { alt: true }), t('F11'), t(' ')]) {
      expect(accionCaja(k, modal), JSON.stringify(k)).toBe('ninguna')
    }
    expect(accionCaja(t('Enter'), modal)).toBe('confirmar')
    expect(accionCaja(t('Escape'), modal)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), modal)).toBe('cancelar')
    // Mientras espera la respuesta del backend (doble Enter, riesgo del plan): nada.
    expect(accionCaja(t('Enter'), { ...modal, enviando: true })).toBe('ninguna')
    expect(accionCaja(t('Escape'), { ...modal, enviando: true })).toBe('ninguna')
    expect(accionCaja(t('Enter', { repeat: true }), modal)).toBe('ninguna')
  })

  it('modal Y (pago a proveedor): ↑/↓ mueven la selección; las letras escriben el filtro', () => {
    const y: ContextoCaja = { ...ESCANEO, modalAbierto: true, pagoProveedorAbierto: true }
    expect(accionCaja(t('ArrowUp'), y)).toBe('proveedor_anterior')
    expect(accionCaja(t('ArrowDown'), y)).toBe('proveedor_siguiente')
    expect(accionCaja(t('ArrowDown', { repeat: true }), y)).toBe('proveedor_siguiente')
    for (const k of [t('d'), t('y'), t('r'), t('s'), t('u'), t('F6')]) {
      expect(accionCaja(k, y), k.key).toBe('ninguna')
    }
    expect(accionCaja(t('Enter'), y)).toBe('confirmar')
    expect(accionCaja(t('Escape'), y)).toBe('cancelar')
    expect(accionCaja(t('ArrowDown'), { ...y, enviando: true })).toBe('ninguna')
    // Sin el flag, ↑/↓ en un modal genérico no son de proveedor.
    expect(accionCaja(t('ArrowDown'), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
  })

  it('modal F6 (reimprimir cierre): ↑/↓ mueven la selección, Enter reimprime, Esc cierra; también sin turno', () => {
    const f6: ContextoCaja = { ...ESCANEO, modalAbierto: true, reimprimirCierreAbierto: true }
    for (const ctx of [f6, { ...f6, turno: 'sin_turno' as const }]) {
      expect(accionCaja(t('ArrowUp'), ctx)).toBe('cierre_anterior')
      expect(accionCaja(t('ArrowDown'), ctx)).toBe('cierre_siguiente')
      expect(accionCaja(t('Enter'), ctx)).toBe('confirmar')
      expect(accionCaja(t('Escape'), ctx)).toBe('cancelar')
      expect(accionCaja(t('F6'), ctx)).toBe('ninguna')
      expect(accionCaja(t('p'), ctx)).toBe('ninguna')
    }
    expect(accionCaja(t('Enter'), { ...f6, enviando: true })).toBe('ninguna')
    expect(accionCaja(t('ArrowUp'), { ...f6, enviando: true })).toBe('ninguna')
  })

  it('RF-27: siguen al mapa si se reasignan (retiro → Alt+R, cierre_z → F9, reimprimir_cierres → F10)', () => {
    const reasignado = crearMapa(
      ATAJOS.map((a) => {
        if (a.accion === 'retiro') return { ...a, tecla: 'Alt+R' }
        if (a.accion === 'cierre_z') return { ...a, tecla: 'F9' }
        if (a.accion === 'reimprimir_cierres') return { ...a, tecla: 'F10' }
        return a
      }),
    )
    const ctx: ContextoCaja = { ...ESCANEO, mapa: reasignado }
    expect(accionCaja(t('r', { alt: true }), ctx)).toBe('abrir_retiro')
    expect(accionCaja(t('r'), ctx)).toBe('ninguna')
    expect(accionCaja(t('F9'), ctx)).toBe('abrir_cierre_z')
    expect(accionCaja(t('z'), ctx)).toBe('ninguna')
    expect(accionCaja(t('F10'), { ...ctx, turno: 'sin_turno' })).toBe('abrir_reimprimir_cierre')
    expect(accionCaja(t('F6'), ctx)).toBe('ninguna')
    // El billete de $2.000 del cobro no depende de reimprimir_cierres.
    expect(accionCaja(t('F6'), { ...ctx, modalAbierto: true, cobroAbierto: true, cobroPaso: 'efectivo' })).toBe('billete_2000')
  })
})

// RF-27, RN-15 (T-PC1-19): recargo (E), descuento (D), abrir cajón (G) y
// consultar ventas / devoluciones (Alt+T) habilitados en ACCIONES_IMPLEMENTADAS
// y resueltos desde el mapa en modo Escaneo; G y Alt+T andan también sin turno;
// las teclas de etapas posteriores siguen deshabilitadas ('no_disponible').
// En Búsqueda, ráfaga del lector o modales abiertos ('ignorar'), no disparan.
describe('teclado caja: ajustes E/D, cajón G y consultar ventas Alt+T (T-PC1-19)', () => {
  const ABRE: Array<[string, TeclaCaja, string]> = [
    ['E recargo', t('e'), 'abrir_recargo'],
    ['E con Bloq Mayús', t('E'), 'abrir_recargo'],
    ['Shift+E', t('E', { shift: true }), 'abrir_recargo'],
    ['D descuento', t('d'), 'abrir_descuento'],
    ['D con Bloq Mayús', t('D'), 'abrir_descuento'],
    ['Shift+D', t('D', { shift: true }), 'abrir_descuento'],
    ['G abrir cajón', t('g'), 'abrir_cajon'],
    ['G con Bloq Mayús', t('G'), 'abrir_cajon'],
    ['Shift+G', t('G', { shift: true }), 'abrir_cajon'],
    ['Alt+T consultar ventas', t('t', { alt: true }), 'abrir_consultar_ventas'],
    ['Alt+T con Bloq Mayús', t('T', { alt: true }), 'abrir_consultar_ventas'],
  ]

  it('las 4 acciones están en ACCIONES_IMPLEMENTADAS', () => {
    for (const acc of ['recargo', 'descuento', 'abrir_cajon', 'consultar_ventas']) {
      expect(ACCIONES_IMPLEMENTADAS.has(acc), acc).toBe(true)
    }
  })

  for (const [nombre, tecla, quiero] of ABRE) {
    it(`${nombre} en Escaneo con turno → ${quiero}`, () => {
      expect(accionCaja(tecla, ESCANEO)).toBe(quiero)
    })
  }

  it('sin turno: G y Alt+T abren igual; E y D no hacen nada; cargando/error tampoco', () => {
    expect(accionCaja(t('g'), { ...ESCANEO, turno: 'sin_turno' })).toBe('abrir_cajon')
    expect(accionCaja(t('t', { alt: true }), { ...ESCANEO, turno: 'sin_turno' })).toBe('abrir_consultar_ventas')
    expect(accionCaja(t('e'), { ...ESCANEO, turno: 'sin_turno' })).toBe('ninguna')
    expect(accionCaja(t('d'), { ...ESCANEO, turno: 'sin_turno' })).toBe('ninguna')
    for (const turno of ['cargando', 'error'] as const) {
      for (const k of [t('e'), t('d'), t('g'), t('t', { alt: true })]) {
        expect(accionCaja(k, { ...ESCANEO, turno }), `${turno} ${JSON.stringify(k)}`).toBe('ninguna')
      }
    }
  })

  it('las teclas de etapas posteriores siguen devolviendo no_disponible', () => {
    // T-PC1-20: Alt+E (etiquetas) ya está implementada; ver su bloque.
    // T-PC4-02: sale U (cambiar_usuario implementada; ver operador.test.ts).
    for (const k of [] as TeclaCaja[]) {
      expect(accionCaja(k, ESCANEO), JSON.stringify(k)).toBe('no_disponible')
    }
  })

  it('RN-15: en Búsqueda, en ráfaga del lector, repetidas o con Ctrl/Meta no disparan', () => {
    for (const k of [t('e'), t('d'), t('g'), t('t', { alt: true })]) {
      expect(accionCaja(k, BUSQUEDA), `busqueda ${JSON.stringify(k)}`).toBe('ninguna')
      expect(accionCaja({ ...k, repeat: true }, ESCANEO), `repeat ${JSON.stringify(k)}`).toBe('ninguna')
      expect(accionCaja({ ...k, ctrlKey: true }, ESCANEO), `ctrl ${JSON.stringify(k)}`).toBe('ninguna')
      expect(accionCaja({ ...k, metaKey: true }, ESCANEO), `meta ${JSON.stringify(k)}`).toBe('ninguna')
      expect(accionCaja(k, { ...ESCANEO, mapa: null }), `sin mapa ${JSON.stringify(k)}`).toBe('ninguna')
    }
    for (const k of [t('e'), t('d'), t('g'), t('E'), t('D'), t('G')]) {
      expect(accionCaja(k, { ...ESCANEO, enRafaga: true }), `ráfaga ${k.key}`).toBe('ninguna')
    }
  })

  it('RN-15: con cualquiera de los modales nuevos abierto (ajuste, cajón, consultar ventas, seña/envase), letras/atajos no disparan', () => {
    const modal: ContextoCaja = { ...ESCANEO, modalAbierto: true }
    for (const k of [t('e'), t('d'), t('g'), t('t', { alt: true }), t('a'), t('p'), t(' ')]) {
      expect(accionCaja(k, modal), JSON.stringify(k)).toBe('ninguna')
    }
    expect(accionCaja(t('Enter'), modal)).toBe('confirmar')
    expect(accionCaja(t('Escape'), modal)).toBe('cancelar')
    expect(accionCaja(t('v', { alt: true }), modal)).toBe('cancelar')
    expect(accionCaja(t('Enter'), { ...modal, enviando: true })).toBe('ninguna')
  })

  it('RF-27: siguen al mapa si se reasignan (recargo → Alt+Q, abrir_cajon → F9)', () => {
    const reasignado = crearMapa(
      ATAJOS.map((a) => {
        if (a.accion === 'recargo') return { ...a, tecla: 'Alt+Q' }
        if (a.accion === 'abrir_cajon') return { ...a, tecla: 'F9' }
        return a
      }),
    )
    const ctx: ContextoCaja = { ...ESCANEO, mapa: reasignado }
    expect(accionCaja(t('q', { alt: true }), ctx)).toBe('abrir_recargo')
    expect(accionCaja(t('e'), ctx)).toBe('ninguna')
    expect(accionCaja(t('F9'), ctx)).toBe('abrir_cajon')
    expect(accionCaja(t('g'), ctx)).toBe('ninguna')
  })
})

// RF-13, RF-15, RN-15 (T-PC1-20, T-DIS-18): Alt+E lleva a «Etiquetas y carteles» desde
// Escaneo (con o sin turno); en Búsqueda no.
describe('teclado caja: cola de etiquetas Alt+E (T-PC1-20)', () => {
  const altE = t('e', { alt: true })
  it('Escaneo con o sin turno abre; en Búsqueda y con modal abierto no', () => {
    expect(accionCaja(altE, ESCANEO)).toBe('abrir_etiquetas')
    expect(accionCaja(altE, { ...ESCANEO, turno: 'sin_turno' })).toBe('abrir_etiquetas')
    expect(accionCaja(altE, { ...ESCANEO, turno: 'cargando' })).toBe('ninguna')
    expect(accionCaja(altE, { ...ESCANEO, busqueda: true })).toBe('ninguna')
    expect(accionCaja(altE, { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'selector' })).toBe('ninguna')
  })
})

// RF-64, RN-15, HU-19 (T-PC1-22): Alt+Z abre el informe de ventas desde
// Escaneo, con o sin turno y sin tocar el ticket; en Búsqueda y con un modal no.
describe('teclado caja: informe de ventas Alt+Z (T-PC1-22)', () => {
  const altZ = t('z', { alt: true })

  it('abre con y sin turno, también con Bloq Mayús y con ítems en el ticket', () => {
    expect(accionCaja(altZ, ESCANEO)).toBe('abrir_informe_ventas')
    expect(accionCaja(t('Z', { alt: true }), ESCANEO)).toBe('abrir_informe_ventas')
    expect(accionCaja(altZ, { ...ESCANEO, turno: 'sin_turno' })).toBe('abrir_informe_ventas')
    expect(accionCaja(altZ, { ...ESCANEO, ticketConItems: true })).toBe('abrir_informe_ventas')
  })

  it('no abre cargando, con error, en Búsqueda, repetida ni con un modal abierto', () => {
    for (const turno of ['cargando', 'error'] as const) {
      expect(accionCaja(altZ, { ...ESCANEO, turno }), turno).toBe('ninguna')
    }
    expect(accionCaja(altZ, BUSQUEDA)).toBe('ninguna')
    expect(accionCaja({ ...altZ, repeat: true }, ESCANEO)).toBe('ninguna')
    expect(accionCaja(altZ, { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
  })
})

// RN-15, RNF-16 @PC-1: teclas 2/3/4 en ModalCobro, atajo P inhibido en campos de
// texto (marca/lote/cupón) y bloqueo de ráfaga del lector (lector_umbral_ms) en
// subpasos 2, 3 y 4 con aviso de error. Plan T-PC1-23.
describe('tecladoCobroManualYLector: teclas 2/3/4, P inhibido y lector en subpasos 2/3/4', () => {
  const COBRO_SELECTOR: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'selector' }
  const COBRO_TRANSF: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'transferencia' }
  const COBRO_QR: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'qr' }
  const COBRO_TARJETA: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'tarjeta' }

  // T-DIS-05, decisión 13: ahora con Alt (sin Alt, el dígito no elige medio).
  it('Alt+2, Alt+3 y Alt+4 en ModalCobro selector eligen Transferencia, QR y Tarjeta (si habilitadas)', () => {
    expect(accionCaja(t('2', { alt: true }), COBRO_SELECTOR)).toBe('elegir_transferencia')
    expect(accionCaja(t('3', { alt: true }), COBRO_SELECTOR)).toBe('elegir_qr')
    expect(accionCaja(t('4', { alt: true }), COBRO_SELECTOR)).toBe('elegir_tarjeta')

    expect(accionCaja(t('2', { alt: true, repeat: true }), COBRO_SELECTOR)).toBe('ninguna')
    expect(accionCaja(t('3', { alt: true, ctrl: true }), COBRO_SELECTOR)).toBe('ninguna')
    expect(accionCaja(t('4'), COBRO_SELECTOR)).toBe('ninguna')
    expect(accionCaja(t('2', { alt: true }), { ...COBRO_SELECTOR, transferenciaHabilitada: false })).toBe('sin_cuenta_transferencia')
    expect(accionCaja(t('3', { alt: true }), { ...COBRO_SELECTOR, qrHabilitado: false })).toBe('sin_cuenta_qr')
    expect(accionCaja(t('4', { alt: true }), { ...COBRO_SELECTOR, tarjetaHabilitada: false })).toBe('sin_cuenta_tarjeta')
  })

  it('subpasos 2, 3 y 4 aíslan 1–5 y teclas de Escaneo; Enter confirma y Esc/Alt+V cancelan', () => {
    for (const ctx of [COBRO_TRANSF, COBRO_QR, COBRO_TARJETA]) {
      for (const k of ['1', '2', '3', '4', '5', 'a', 'f', 'm', 'r', 'w', 'Delete']) {
        expect(accionCaja(t(k), ctx), `${ctx.cobroPaso} ${k}`).toBe('ninguna')
      }
      expect(accionCaja(t('Enter'), ctx)).toBe('confirmar')
      expect(accionCaja(t('Escape'), ctx)).toBe('cancelar')
      expect(accionCaja(t('v', { alt: true }), ctx)).toBe('cancelar')
      expect(accionCaja(t('Enter'), { ...ctx, enviando: true })).toBe('ninguna')
    }
  })

  it('RNF-16: atajo P (confirmar_imprimir) opera fuera de campos de texto y se inhibe en marca/lote/cupón', () => {
    for (const ctx of [COBRO_TRANSF, COBRO_QR, COBRO_TARJETA]) {
      expect(accionCaja(t('p'), { ...ctx, enCampoTexto: false })).toBe('confirmar_imprimir')
      expect(accionCaja(t('P', { shift: true }), { ...ctx, enCampoTexto: false })).toBe('confirmar_imprimir')
    }
    // Con foco en marca, lote o cupón, P/J van al campo de texto (no disparan confirmar_imprimir/justo).
    const TARJETA_TEXTO: ContextoCaja = { ...COBRO_TARJETA, enCampoTexto: true }
    expect(accionCaja(t('p'), TARJETA_TEXTO)).toBe('ninguna')
    expect(accionCaja(t('P'), TARJETA_TEXTO)).toBe('ninguna')
    expect(accionCaja(t('P', { shift: true }), TARJETA_TEXTO)).toBe('ninguna')
    expect(accionCaja(t('j'), TARJETA_TEXTO)).toBe('ninguna')
    expect(accionCaja(t('Enter'), TARJETA_TEXTO)).toBe('confirmar')
    expect(accionCaja(t('Escape'), TARJETA_TEXTO)).toBe('cancelar')
  })

  it('RN-15: ráfaga del lector (< lector_umbral_ms) bloqueada en selector y subpasos 2, 3 y 4 con aviso AVISO_COBRO', () => {
    for (const ctx of [COBRO_SELECTOR, COBRO_TRANSF, COBRO_QR, COBRO_TARJETA]) {
      expect(accionCaja(t('2'), { ...ctx, enRafaga: true }), `${ctx.cobroPaso} 2`).toBe('ninguna')
      expect(accionCaja(t('3'), { ...ctx, enRafaga: true }), `${ctx.cobroPaso} 3`).toBe('ninguna')
      expect(accionCaja(t('4'), { ...ctx, enRafaga: true }), `${ctx.cobroPaso} 4`).toBe('ninguna')
      expect(accionCaja(t('p'), { ...ctx, enRafaga: true }), `${ctx.cobroPaso} p`).toBe('ninguna')
    }

    // Secuencia de lector (5 ms < umbral 50 ms) terminada en Enter mientras ModalCobro está abierto:
    // detecta lectura y destinoLectura devuelve ignorar + AVISO_COBRO (dispara audio.error() y banner).
    const detector = new DetectorLector({ umbralMs: 50 })
    const ean = '7790895000997'
    let ts = 1000
    for (const ch of ean) {
      const res = detector.procesar({
        key: ch,
        timeStamp: ts,
        altKey: false,
        ctrlKey: false,
        metaKey: false,
        shiftKey: false,
        repeat: false,
      })
      expect(res.tipo).toBe(ts === 1000 ? 'inicio' : 'rafaga')
      ts += 5
    }
    const lectura = detector.procesar({
      key: 'Enter',
      timeStamp: ts,
      altKey: false,
      ctrlKey: false,
      metaKey: false,
      shiftKey: false,
      repeat: false,
    })
    expect(lectura).toEqual({ tipo: 'lectura', codigo: ean })
    expect(destinoLectura({ modal: 'cobro', busqueda: false, turno: 'abierto' })).toEqual({
      tipo: 'ignorar',
      aviso: AVISO_COBRO,
    })
  })
})

// T-DIS-05, decisión 13 (reemplaza la 7): el cobro abre con Efectivo elegido; los dígitos siempre escriben el
// monto; el medio se cambia con ↑/↓ o con Alt+1…Alt+5 (que con el cobro abierto no cambian la pestaña del panel).
describe('teclado del cobro con un medio elegido (T-DIS-05)', () => {
  const EFECTIVO: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'efectivo' }
  const CAMBIABLE: ContextoCaja = { ...EFECTIVO, cobroMedioCambiable: true }

  it('↑/↓ cambian de medio (con un solo medio) y no con ≥ 2 medios ni en ráfaga', () => {
    expect(accionCaja(t('ArrowUp'), CAMBIABLE)).toBe('medio_anterior')
    expect(accionCaja(t('ArrowDown'), CAMBIABLE)).toBe('medio_siguiente')
    expect(accionCaja(t('ArrowDown'), { ...CAMBIABLE, cobroMedioCambiable: false })).toBe('ninguna')
    expect(accionCaja(t('ArrowDown'), EFECTIVO)).toBe('ninguna')
    expect(accionCaja(t('ArrowDown', { repeat: true }), CAMBIABLE)).toBe('ninguna')
    expect(accionCaja(t('ArrowDown'), { ...CAMBIABLE, enRafaga: true })).toBe('ninguna')
  })

  it('Alt+1…Alt+5 eligen medio; los dígitos sin Alt nunca eligen medio', () => {
    expect(accionCaja(t('1', { alt: true }), CAMBIABLE)).toBe('elegir_efectivo')
    expect(accionCaja(t('2', { alt: true }), CAMBIABLE)).toBe('elegir_transferencia')
    expect(accionCaja(t('3', { alt: true }), CAMBIABLE)).toBe('elegir_qr')
    expect(accionCaja(t('4', { alt: true }), CAMBIABLE)).toBe('elegir_tarjeta')
    expect(accionCaja(t('5', { alt: true }), CAMBIABLE)).toBe('elegir_fiado')
    expect(accionCaja(t('2', { alt: true }), { ...CAMBIABLE, transferenciaHabilitada: false })).toBe('sin_cuenta_transferencia')
    expect(accionCaja(t('5', { alt: true }), { ...CAMBIABLE, fiadoHabilitado: false })).toBe('fiado_apagado')
    // También con el foco en un campo de texto (Alt+dígito no escribe nada).
    expect(accionCaja(t('2', { alt: true }), { ...CAMBIABLE, enCampoTexto: true })).toBe('elegir_transferencia')
    for (const d of ['1', '2', '3', '4', '5', '0', '9']) {
      expect(accionCaja(t(d), CAMBIABLE), d).toBe('ninguna')
    }
    expect(accionCaja(t('2', { alt: true }), { ...CAMBIABLE, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('2', { alt: true, repeat: true }), CAMBIABLE)).toBe('ninguna')
    expect(accionCaja(t('2', { alt: true, ctrl: true }), CAMBIABLE)).toBe('ninguna')
    expect(accionCaja(t('6', { alt: true }), CAMBIABLE)).toBe('ninguna')
    // Con ≥ 2 medios o cobrando, Alt+N no hace nada.
    expect(accionCaja(t('2', { alt: true }), { ...CAMBIABLE, cobroMedioCambiable: false })).toBe('ninguna')
  })

  it('con el cobro abierto, Alt+1…Alt+5 nunca cambian la pestaña del panel', () => {
    for (const n of ['1', '2', '3', '4', '5']) {
      for (const ctx of [CAMBIABLE, EFECTIVO, { ...EFECTIVO, cobroPaso: 'selector' as const }, { ...EFECTIVO, cobroPaso: 'pin' as const }]) {
        expect(accionCaja(t(n, { alt: true }), ctx), `${ctx.cobroPaso} Alt+${n}`).not.toBe('cambiar_pestana')
      }
    }
    // Sin el cobro, Alt+1 sigue siendo la pestaña 1 del panel.
    expect(accionCaja(t('1', { alt: true }), ESCANEO)).toBe('cambiar_pestana')
  })

  it('revisión F4: con el cobro enviando o sin poder cambiar el medio, Alt+1…Alt+5 no hacen nada', () => {
    const pasos = ['efectivo', 'transferencia', 'qr', 'tarjeta', 'fiado'] as const
    for (const cobroPaso of pasos) {
      const enviando: ContextoCaja = { ...CAMBIABLE, cobroPaso, enviando: true }
      const sinTramos: ContextoCaja = { ...CAMBIABLE, cobroPaso, cobroMedioCambiable: false }
      for (const n of ['1', '2', '3', '4', '5']) {
        // Ni pestaña del panel ni medio: 'ninguna'.
        expect(accionCaja(t(n, { alt: true }), enviando), `${cobroPaso} enviando Alt+${n}`).toBe('ninguna')
        expect(accionCaja(t(n, { alt: true }), sinTramos), `${cobroPaso} no cambiable Alt+${n}`).toBe('ninguna')
      }
    }
  })
})

// RF-08, RN-03 (auditoría 2026-12-26, U-063; decisión D10 a; revisión de la Tanda 4): en la espera de un cobro, Esc
// mantenido no cuenta como un segundo Esc. La repetición automática llega a medio segundo y se comía el aviso.
describe('accionCaja: Esc mantenido en la espera de un cobro', () => {
  const ESPERA = { ...MODAL, esperandoQR: true }
  it('el primer Esc cancela (la caja decide si avisa o cancela)', () => {
    expect(accionCaja(t('Escape'), ESPERA)).toBe('cancelar')
  })
  it('la repetición de Esc, y la de Alt+V, no hacen nada', () => {
    expect(accionCaja(t('Escape', { repeat: true }), ESPERA)).toBe('ninguna')
    expect(accionCaja(t('v', { alt: true, repeat: true }), ESPERA)).toBe('ninguna')
  })
  it('fuera de la espera, Esc mantenido sigue cancelando', () => {
    expect(accionCaja(t('Escape', { repeat: true }), MODAL)).toBe('cancelar')
  })
})

// Auditoría 2026-12-26, U-068: con «No encontramos el código…» a la vista, Enter abre el alta.
describe('teclado caja: Enter con el aviso de código inexistente', () => {
  const C: ContextoCaja = { turno: 'abierto', modalAbierto: false, enviando: false, mapa: MAPA, codigoSinProducto: true }
  it('con el campo vacío abre el alta', () => expect(accionCaja(t('Enter'), C)).toBe('crear_producto'))
  it('el Enter de una lectura del lector no la abre (RN-15)', () => expect(accionCaja(t('Enter'), { ...C, enRafaga: true })).toBe('ninguna'))
  it('con algo escrito manda el código', () => expect(accionCaja(t('Enter'), { ...C, hayEntrada: true })).toBe('enviar_codigo'))
  it('mantenida, sin aviso o mandando algo, no hace nada', () => {
    expect(accionCaja(t('Enter', { repeat: true }), C)).toBe('ninguna')
    expect(accionCaja(t('Enter'), { ...C, codigoSinProducto: false })).toBe('ninguna')
    expect(accionCaja(t('Enter'), { ...C, enviando: true })).toBe('ninguna')
  })
  it('con una ventana abierta (Q + Enter) sigue confirmando la ventana', () =>
    expect(accionCaja(t('Enter'), { ...C, modalAbierto: true, esperaAbierta: true })).toBe('confirmar'))
})

// Propuesta 0161-35 (RN-15): + y - suman y restan uno al renglón elegido, solo en modo Escaneo.
describe('teclado caja: + y - en el ticket', () => {
  it('en Escaneo con turno', () => {
    expect(accionCaja(t('+'), ESCANEO)).toBe('sumar_uno')
    expect(accionCaja(t('-'), ESCANEO)).toBe('restar_uno')
  })
  it('en Búsqueda, en una ventana, sin turno o dentro de una ráfaga no hacen nada', () => {
    for (const k of ['+', '-']) {
      expect(accionCaja(t(k), BUSQUEDA)).toBe('ninguna')
      expect(accionCaja(t(k), MODAL)).toBe('ninguna')
      expect(accionCaja(t(k), SIN_TURNO)).toBe('ninguna')
      expect(accionCaja(t(k), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    }
  })
})

// FIX-20261231: ← → eligen el medio igual que ↑ ↓, salvo que la flecha sea del elemento con foco.
describe('cobro: ← → cambian de medio (FIX-20261231)', () => {
  const COBRO: ContextoCaja = { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'efectivo', cobroMedioCambiable: true }

  it('← es el anterior y → el siguiente, en el ticket y en la deuda', () => {
    for (const ctx of [COBRO, { ...ESCANEO, modalAbierto: true, cobroCCAbierto: true, cobroMedioCambiable: true }]) {
      expect(accionCaja(t('ArrowLeft'), ctx)).toBe('medio_anterior')
      expect(accionCaja(t('ArrowRight'), ctx)).toBe('medio_siguiente')
      expect(accionCaja(t('ArrowUp'), ctx)).toBe('medio_anterior')
      expect(accionCaja(t('ArrowDown'), ctx)).toBe('medio_siguiente')
    }
  })

  it('mismas guardas que ↑ ↓, y no si la flecha es del campo o del grupo con foco', () => {
    for (const k of [t('ArrowRight', { repeat: true }), t('ArrowRight', { alt: true }), t('ArrowRight', { ctrl: true })]) {
      expect(accionCaja(k, COBRO)).toBe('ninguna')
    }
    expect(accionCaja(t('ArrowRight'), { ...COBRO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('ArrowRight'), { ...COBRO, cobroMedioCambiable: false })).toBe('ninguna')
    expect(accionCaja(t('ArrowRight'), { ...COBRO, flechaOcupada: true })).toBe('ninguna')
  })
})

describe('Escaneo: ← → cambian el rubro de los productos rápidos (FIX-20261231)', () => {
  it('← anterior y → siguiente con el campo libre', () => {
    expect(accionCaja(t('ArrowLeft'), ESCANEO)).toBe('rubro_anterior')
    expect(accionCaja(t('ArrowRight'), ESCANEO)).toBe('rubro_siguiente')
    expect(accionCaja(t('ArrowRight'), { ...ESCANEO, flechaOcupada: true })).toBe('ninguna')
    expect(accionCaja(t('ArrowRight'), { ...ESCANEO, turno: 'sin_turno' })).toBe('ninguna')
    expect(accionCaja(t('ArrowRight', { alt: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('ArrowRight'), { ...ESCANEO, busqueda: true })).toBe('ninguna')
  })
})

describe('Escaneo: P también reimprime el último ticket (FIX-20261231, RF-47)', () => {
  it('P y p reimprimen, con o sin turno; Alt+P sigue', () => {
    for (const turno of ['abierto', 'sin_turno'] as const) {
      expect(accionCaja(t('p'), { ...ESCANEO, turno })).toBe('reimprimir_ultimo')
      expect(accionCaja(t('P'), { ...ESCANEO, turno })).toBe('reimprimir_ultimo')
      expect(accionCaja(t('p', { alt: true }), { ...ESCANEO, turno })).toBe('reimprimir_ultimo')
    }
  })

  it('no con ventana abierta, en Búsqueda, repetida ni en ráfaga del lector', () => {
    expect(accionCaja(t('p'), { ...ESCANEO, modalAbierto: true })).toBe('ninguna')
    expect(accionCaja(t('p'), { ...ESCANEO, busqueda: true })).toBe('ninguna')
    expect(accionCaja(t('p', { repeat: true }), ESCANEO)).toBe('ninguna')
    expect(accionCaja(t('p'), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
  })

  it('si P está asignada a otra acción de Escaneo, gana el mapa', () => {
    const mapa = crearMapa([{ accion: 'consultar_precio', tecla: 'P', modo: 'escaneo', descripcion: '', etapa: 'PC-1' }])
    expect(accionCaja(t('p'), { ...ESCANEO, mapa })).toBe('abrir_consultor')
  })
})
