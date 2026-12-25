// T-PC1-13: suma el modal 'consultor' (RF-30, RN-15).
// Modos de teclado y destino de cada lectura del lector: RF-27 (tres modos:
// Escaneo, Búsqueda y Modal; prioridad modal > búsqueda > escaneo), RN-15
// (en Escaneo y Búsqueda la lectura va al ticket; en un modal con campo de
// código llena ese campo; en el cobro, el pesable y los demás modales se
// ignora con sonido de error), CP-37 (lector con el cobro abierto: «Terminá el
// cobro antes de escanear»), CP-38 (lector en «Crear producto ahora» llena
// Código), huecos 8, 10 y 14 del análisis. Lógica pura, sin DOM.
// Plan T-PC1-11, "Modos" y "Destino de la lectura". T-PC1-11.
//
// Contrato que asumen estas pruebas (frontend/src/teclado/modos.ts):
//
//   export type ModoTeclado = 'escaneo' | 'busqueda' | 'modal'
//   export type TipoModal = 'campo_codigo' | 'ignorar' | 'cobro' | 'pesable' | 'consultor'
//     // 'consultor' (T-PC1-13, RF-30): modal V con campo de código; la lectura
//     // llena su campo y consulta, también sin turno (destino 'campo_codigo')
//   export interface EstadoModos { modal: TipoModal | null; busqueda: boolean }
//   export function modoDe(e: EstadoModos): ModoTeclado
//   export type DestinoLectura =
//     | { tipo: 'ticket' }
//     | { tipo: 'campo_codigo' }
//     | { tipo: 'ignorar'; aviso: string }
//   export function destinoLectura(e: EstadoModos & { turno: CargaTurno }): DestinoLectura
//     // CargaTurno de ../stores/turno.svelte ('cargando' | 'sin_turno' | 'abierto' | 'error')
//   export const AVISO_SIN_TURNO = 'Abrí la caja con F antes de escanear.'
//   export const AVISO_COBRO = 'Terminá el cobro antes de escanear'
//   export const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'
//   export function entradaParaLectura(tecleado: string, lectura: string): string
//     // la lectura reemplaza lo tecleado a mano; un multiplicador N* al
//     // principio de lo tecleado se conserva (hueco 10)
import { describe, expect, it } from 'vitest'
import {
  AVISO_COBRO,
  AVISO_MODAL,
  AVISO_SIN_TURNO,
  avisoLecturasSinCaja,
  destinoLectura,
  entradaParaLectura,
  modoDe,
  type TipoModal,
} from './modos'

const TIPOS: TipoModal[] = ['campo_codigo', 'ignorar', 'cobro', 'pesable', 'consultor']

describe('modos: modoDe (RF-27, prioridad modal > búsqueda > escaneo)', () => {
  it('sin modal ni búsqueda → escaneo', () => {
    expect(modoDe({ modal: null, busqueda: false })).toBe('escaneo')
  })
  it('búsqueda abierta → busqueda', () => {
    expect(modoDe({ modal: null, busqueda: true })).toBe('busqueda')
  })
  it('cualquier modal → modal, aunque la búsqueda esté abierta', () => {
    for (const modal of TIPOS) {
      expect(modoDe({ modal, busqueda: false }), modal).toBe('modal')
      expect(modoDe({ modal, busqueda: true }), modal).toBe('modal')
    }
  })
})

describe('modos: textos de los avisos (huecos 8 y 14)', () => {
  it('son los del documento y del análisis', () => {
    expect(AVISO_SIN_TURNO).toBe('Abrí la caja con F antes de escanear.')
    expect(AVISO_COBRO).toBe('Terminá el cobro antes de escanear')
    expect(AVISO_MODAL).toBe('Cerrá esta ventana antes de escanear.')
  })
})

describe('modos: destinoLectura (RN-15)', () => {
  const casos: Array<[string, Parameters<typeof destinoLectura>[0], ReturnType<typeof destinoLectura>]> = [
    // Escaneo y Búsqueda con turno: al ticket (la búsqueda queda abierta).
    ['escaneo con turno', { modal: null, busqueda: false, turno: 'abierto' }, { tipo: 'ticket' }],
    ['búsqueda con turno', { modal: null, busqueda: true, turno: 'abierto' }, { tipo: 'ticket' }],
    // Sin turno (hueco 14).
    ['escaneo sin turno', { modal: null, busqueda: false, turno: 'sin_turno' }, { tipo: 'ignorar', aviso: AVISO_SIN_TURNO }],
    ['cargando el turno (espera en la cola, sin aviso)', { modal: null, busqueda: false, turno: 'cargando' }, { tipo: 'ticket' }],
    ['error al leer el turno', { modal: null, busqueda: false, turno: 'error' }, { tipo: 'ignorar', aviso: 'No se cargó la caja. Reintentá y escaneá de nuevo.' }],
    // CP-38: modal con campo de código («Crear producto ahora»).
    ['modal con campo de código', { modal: 'campo_codigo', busqueda: false, turno: 'abierto' }, { tipo: 'campo_codigo' }],
    ['modal con campo de código sobre la búsqueda', { modal: 'campo_codigo', busqueda: true, turno: 'abierto' }, { tipo: 'campo_codigo' }],
    // CP-37: cobro.
    ['cobro', { modal: 'cobro', busqueda: false, turno: 'abierto' }, { tipo: 'ignorar', aviso: AVISO_COBRO }],
    // Pesable y demás modales (genérico, fondo fijo, ayuda).
    ['pesable', { modal: 'pesable', busqueda: false, turno: 'abierto' }, { tipo: 'ignorar', aviso: AVISO_MODAL }],
    ['genérico (ignorar)', { modal: 'ignorar', busqueda: false, turno: 'abierto' }, { tipo: 'ignorar', aviso: AVISO_MODAL }],
    ['ayuda sobre la búsqueda', { modal: 'ignorar', busqueda: true, turno: 'abierto' }, { tipo: 'ignorar', aviso: AVISO_MODAL }],
    // Fondo fijo: se abre sin turno; manda el modal (hueco 8).
    ['fondo fijo sin turno', { modal: 'ignorar', busqueda: false, turno: 'sin_turno' }, { tipo: 'ignorar', aviso: AVISO_MODAL }],
    // T-PC1-13 RF-30 RN-15: consultor V (modal con campo de código): la
    // lectura llena su campo, con o sin turno, también abierto sobre la búsqueda.
    ['consultor con turno', { modal: 'consultor', busqueda: false, turno: 'abierto' }, { tipo: 'campo_codigo' }],
    ['consultor sin turno', { modal: 'consultor', busqueda: false, turno: 'sin_turno' }, { tipo: 'campo_codigo' }],
    ['consultor cargando el turno', { modal: 'consultor', busqueda: false, turno: 'cargando' }, { tipo: 'campo_codigo' }],
  ]
  for (const [nombre, estado, quiero] of casos) {
    it(nombre, () => {
      expect(destinoLectura(estado)).toEqual(quiero)
    })
  }
})

// RN-15 hueco 10, CP-01 (HU-01 «Multiplicador…»: "3*" + escaneo → x3).
describe('modos: entradaParaLectura (la lectura reemplaza lo tecleado; N* se conserva)', () => {
  const EAN = '7790895000997'
  const casos: Array<[string, string, string]> = [
    ['campo vacío', '', EAN],
    ['dígitos a medias se descartan', '12', EAN],
    ['genérico a medias se descarta', '0', EAN],
    ['3* se conserva', '3*', `3*${EAN}`],
    ['3* con dígitos a medias: queda 3*', '3*12', `3*${EAN}`],
    ['multiplicador de varios dígitos', '12*', `12*${EAN}`],
    ['coma suelta se descarta', '1,', EAN],
  ]
  for (const [nombre, tecleado, quiero] of casos) {
    it(nombre, () => {
      expect(entradaParaLectura(tecleado, EAN)).toBe(quiero)
    })
  }
})

// Revisión ronda 1, hallazgo 9 (RN-15, CP-01): el multiplicador N* ya fijado
// en el ticket se captura al leer y viaja con la lectura; así no se pierde si
// la lectura queda en la cola detrás de otra que lo vuelve a 1.
describe('modos: entradaParaLectura con multiplicador pendiente (hallazgo 9)', () => {
  const EAN = '7790895000997'
  const casos: Array<[string, string, number, string]> = [
    ['sin multiplicador', '', 1, EAN],
    ['multiplicador fijado 3', '', 3, `3*${EAN}`],
    ['multiplicador fijado con dígitos a medias', '12', 4, `4*${EAN}`],
    ['lo tecleado N* manda', '2*', 3, `2*${EAN}`],
  ]
  for (const [nombre, tecleado, mult, quiero] of casos) {
    it(nombre, () => {
      expect(entradaParaLectura(tecleado, EAN, mult)).toBe(quiero)
    })
  }

  it('una lectura que no es un código no se lleva el multiplicador', () => {
    expect(entradaParaLectura('', 'A123456', 3)).toBe('A123456')
  })
})

// RN-15 (T-PC1-18): los modales de caja nuevos no tienen campo de código; la
// caja los marca como 'ignorar' (mecanismo existente de «los demás modales»)
// y una lectura del lector se ignora con sonido de error y «Cerrá esta ventana
// antes de escanear.», también sobre la búsqueda y, en F6, sin turno. Guardia
// de regresión del destino: el cableado de cada modal con 'ignorar' lo
// verifica caja-cierre.spec.ts (Playwright).
describe('modos: lectura en los modales de caja de T-PC1-18 (RN-15)', () => {
  // R, Alt+I, Y, F2, X, Z y F6: ninguno tiene campo de código.
  it('con turno, también sobre la búsqueda: se ignora con aviso', () => {
    expect(destinoLectura({ modal: 'ignorar', busqueda: false, turno: 'abierto' })).toEqual({ tipo: 'ignorar', aviso: AVISO_MODAL })
    expect(destinoLectura({ modal: 'ignorar', busqueda: true, turno: 'abierto' })).toEqual({ tipo: 'ignorar', aviso: AVISO_MODAL })
  })
  it('Reimprimir cierre (F6) sin turno: manda el modal, no el aviso de sin turno', () => {
    expect(destinoLectura({ modal: 'ignorar', busqueda: false, turno: 'sin_turno' })).toEqual({ tipo: 'ignorar', aviso: AVISO_MODAL })
  })
})

// RF-13, RN-15 (T-PC1-20): el modal de etiquetas (Alt+E) es un modal con
// campo de código: la caja lo marca 'campo_codigo' y la lectura va a
// «Agregar producto» (no al ticket), también sobre la búsqueda. Guardia del
// destino; el cableado del modal lo verifica productos-etiquetas.spec.ts.
describe('modos: lectura en el modal de etiquetas Alt+E (RN-15, T-PC1-20)', () => {
  it('con turno, también sobre la búsqueda: llena el campo de código', () => {
    expect(destinoLectura({ modal: 'campo_codigo', busqueda: false, turno: 'abierto' })).toEqual({ tipo: 'campo_codigo' })
    expect(destinoLectura({ modal: 'campo_codigo', busqueda: true, turno: 'abierto' })).toEqual({ tipo: 'campo_codigo' })
  })
  it('el modo es Modal: las letras no son comandos', () => {
    expect(modoDe({ modal: 'campo_codigo', busqueda: false })).toBe('modal')
  })
})

// T-PC2-07 (H5, RN-15): mientras se reabre el cobro tras un tramo parcial, el modo es Modal
// y la lectura se ignora con aviso de cobro.
import { tipoModalCobro } from './modos'
describe('tipoModalCobro (reapertura del cobro parcial)', () => {
  it('durante la reapertura el modo no es Escaneo y la lectura se ignora', () => {
    const modal = tipoModalCobro({ cobroAbierto: false, esperaQR: false, reabriendo: true })
    expect(modal).toBe('cobro')
    expect(modoDe({ modal, busqueda: false })).toBe('modal')
    expect(destinoLectura({ modal, busqueda: false, turno: 'abierto' })).toEqual({ tipo: 'ignorar', aviso: AVISO_COBRO })
  })
  it('sin cobro ni reapertura no hay modal de cobro', () => {
    expect(tipoModalCobro({ cobroAbierto: false, esperaQR: false, reabriendo: false })).toBeNull()
  })
  it('cobro abierto o espera de QR siguen siendo modal de cobro', () => {
    expect(tipoModalCobro({ cobroAbierto: true, esperaQR: false, reabriendo: false })).toBe('cobro')
    expect(tipoModalCobro({ cobroAbierto: false, esperaQR: true, reabriendo: false })).toBe('cobro')
  })
})

// T-DIS-02 F4 ronda 1: con un menú desplegado la lectura se ignora como en un modal (RN-15).
describe('destinoLectura con un menú desplegado', () => {
  it('ignora con el aviso de modal; sin menú va al ticket', () => {
    expect(destinoLectura({ modal: null, busqueda: false, turno: 'abierto', menu: true })).toEqual({ tipo: 'ignorar', aviso: AVISO_MODAL })
    expect(destinoLectura({ modal: null, busqueda: false, turno: 'abierto', menu: false })).toEqual({ tipo: 'ticket' })
  })
  it('un modal con campo de código sigue ganando', () => {
    expect(destinoLectura({ modal: 'campo_codigo', busqueda: false, turno: 'abierto', menu: true })).toEqual({ tipo: 'campo_codigo' })
  })
})

describe('lecturas en cola con la carga del turno fallida', () => {
  it.each([
    [1, 'No se cargó la caja. Reintentá y escaneá de nuevo.'],
    [3, 'No se cargó la caja. Reintentá y escaneá de nuevo. No entraron 3 productos.'],
  ])('%i lectura(s)', (n, aviso) => {
    expect(avisoLecturasSinCaja(n)).toBe(aviso)
  })
})
