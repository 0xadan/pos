// Detección del lector por velocidad: RN-15 (una lectura es una ráfaga de
// caracteres a menos de lector_umbral_ms entre sí terminada en Enter),
// documento maestro 10.5 (lector_umbral_ms = 50), hueco 9 (mínimo 4
// caracteres), RNF-01 (la detección no demora ninguna tecla: decide en el
// mismo keydown) y la protección para códigos con letras aprobada en la
// Parada 1 (una letra a menos del umbral del carácter anterior es parte de
// una ráfaga, no un comando). Tiempos inyectados (event.timeStamp), sin reloj
// real ni esperas. Plan T-PC1-11, "Detector". T-PC1-11.
//
// Contrato que asumen estas pruebas (frontend/src/teclado/lector.ts):
//
//   export const LARGO_MINIMO_LECTURA = 4
//   export interface TeclaLector {
//     key: string; altKey: boolean; ctrlKey: boolean; metaKey: boolean; shiftKey: boolean
//     repeat: boolean
//     timeStamp: number            // ms (KeyboardEvent.timeStamp)
//   }
//   export type ResultadoLector =
//     | { tipo: 'inicio' }                     // carácter que arranca una ráfaga posible
//     | { tipo: 'rafaga' }                     // carácter a < umbral del anterior: parte de la ráfaga
//     | { tipo: 'lectura'; codigo: string }    // Enter a < umbral que cierra una ráfaga ≥ 4
//     | { tipo: 'nada' }                       // cualquier otra tecla (corta la ráfaga salvo Shift)
//   export class DetectorLector {
//     constructor(op: { umbralMs: number; minimo?: number })   // minimo por defecto 4
//     procesar(t: TeclaLector): ResultadoLector
//     reiniciar(): void
//   }
//
// Reglas: carácter = key de un solo carácter sin Ctrl/Alt/Meta y sin repeat.
// Se suma a la ráfaga si llega a MENOS del umbral del carácter anterior
// (exactamente el umbral no suma: arranca otra). Enter sin modificadores, sin
// repeat, a menos del umbral del último carácter y con ≥ mínimo caracteres
// → lectura con el código tal cual (mayúsculas incluidas). La tecla Shift
// sola no corta ni cuenta. Repeat, Ctrl/Alt/Meta y cualquier otra tecla
// cortan. Después de una lectura (o de un corte) la ráfaga vuelve a cero.
import { describe, expect, it } from 'vitest'
import { DetectorLector, LARGO_MINIMO_LECTURA, type ResultadoLector, type TeclaLector } from './lector'
import { AVISO_COBRO, AVISO_MODAL, destinoLectura, entradaParaLectura, type TipoModal } from './modos'

type Mods = { alt?: boolean; ctrl?: boolean; meta?: boolean; shift?: boolean; repeat?: boolean }

function k(key: string, timeStamp: number, m: Mods = {}): TeclaLector {
  return {
    key,
    timeStamp,
    altKey: !!m.alt,
    ctrlKey: !!m.ctrl,
    metaKey: !!m.meta,
    shiftKey: !!m.shift,
    repeat: !!m.repeat,
  }
}

/** Teclas de `texto` cada `paso` ms desde `desde`, y Enter `pasoEnter` ms después de la última. */
function secuencia(texto: string, desde: number, paso: number, pasoEnter = paso): TeclaLector[] {
  const out: TeclaLector[] = []
  let t = desde
  for (const ch of texto) {
    out.push(k(ch, t))
    t += paso
  }
  out.push(k('Enter', t - paso + pasoEnter))
  return out
}

function correr(d: DetectorLector, teclas: TeclaLector[]): ResultadoLector[] {
  return teclas.map((t) => d.procesar(t))
}

const EAN_COCA = '7790895000997'

describe('lector: ráfaga del lector = lectura (RN-15, 10.5)', () => {
  it('el mínimo es 4 caracteres (hueco 9)', () => {
    expect(LARGO_MINIMO_LECTURA).toBe(4)
  })

  it('EAN-13 a 5 ms + Enter → inicio, ráfaga…, lectura con el código', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    const r = correr(d, secuencia(EAN_COCA, 1000, 5))
    expect(r[0]).toEqual({ tipo: 'inicio' })
    for (const x of r.slice(1, -1)) expect(x).toEqual({ tipo: 'rafaga' })
    expect(r[r.length - 1]).toEqual({ tipo: 'lectura', codigo: EAN_COCA })
  })

  it('exactamente 4 caracteres alcanzan', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(correr(d, secuencia('1234', 0, 5)).at(-1)).toEqual({ tipo: 'lectura', codigo: '1234' })
  })

  it('a 49 ms entre teclas todavía es ráfaga', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(correr(d, secuencia('12345', 0, 49)).at(-1)).toEqual({ tipo: 'lectura', codigo: '12345' })
  })

  it('el umbral es configurable (10.5)', () => {
    const d = new DetectorLector({ umbralMs: 20 })
    expect(correr(d, secuencia('12345', 0, 25)).at(-1)).toEqual({ tipo: 'nada' })
    const d2 = new DetectorLector({ umbralMs: 30 })
    expect(correr(d2, secuencia('12345', 0, 25)).at(-1)).toEqual({ tipo: 'lectura', codigo: '12345' })
  })

  it('dos lecturas seguidas salen por separado', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(correr(d, secuencia('11112222', 0, 5)).at(-1)).toEqual({ tipo: 'lectura', codigo: '11112222' })
    const r = correr(d, secuencia(EAN_COCA, 2000, 5))
    expect(r[0]).toEqual({ tipo: 'inicio' })
    expect(r.at(-1)).toEqual({ tipo: 'lectura', codigo: EAN_COCA })
  })
})

describe('lector: no es lectura', () => {
  it('3 caracteres + Enter rápido (02, 101) → nada', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(correr(d, secuencia('101', 0, 5)).at(-1)).toEqual({ tipo: 'nada' })
    expect(correr(d, secuencia('02', 500, 5)).at(-1)).toEqual({ tipo: 'nada' })
  })

  it('humano a 120 ms: cada tecla es inicio y el Enter es nada', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    const r = correr(d, secuencia('20000', 0, 120))
    for (const x of r.slice(0, -1)) expect(x).toEqual({ tipo: 'inicio' })
    expect(r.at(-1)).toEqual({ tipo: 'nada' })
  })

  it('umbral exacto: 50 ms entre teclas no suma (RN-15 «a menos de»)', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    const r = correr(d, secuencia('12345', 0, 50))
    for (const x of r.slice(0, -1)) expect(x).toEqual({ tipo: 'inicio' })
    expect(r.at(-1)).toEqual({ tipo: 'nada' })
  })

  it('Enter tardío (≥ umbral después del último carácter) → nada', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(correr(d, secuencia(EAN_COCA, 0, 5, 50)).at(-1)).toEqual({ tipo: 'nada' })
    expect(correr(d, secuencia(EAN_COCA, 1000, 5, 200)).at(-1)).toEqual({ tipo: 'nada' })
  })

  it('una pausa en el medio corta: lo anterior no se suma', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    const r = correr(d, [k('1', 0), k('2', 5), k('3', 10), k('4', 200), k('5', 205), k('6', 210), k('Enter', 215)])
    expect(r[3]).toEqual({ tipo: 'inicio' })
    expect(r.at(-1)).toEqual({ tipo: 'nada' }) // "456" son 3
  })

  it('Enter mantenido (repeat) → nada', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    const r = correr(d, [...secuencia('12345', 0, 5).slice(0, -1), k('Enter', 25, { repeat: true })])
    expect(r.at(-1)).toEqual({ tipo: 'nada' })
  })

  it('Ctrl+Enter, Alt+Enter → nada', () => {
    for (const m of [{ ctrl: true }, { alt: true }, { meta: true }]) {
      const d = new DetectorLector({ umbralMs: 50 })
      const r = correr(d, [...secuencia('12345', 0, 5).slice(0, -1), k('Enter', 25, m)])
      expect(r.at(-1), JSON.stringify(m)).toEqual({ tipo: 'nada' })
    }
  })
})

describe('lector: qué corta la ráfaga', () => {
  const cortes: Array<[string, TeclaLector]> = [
    ['repeat', k('5', 12, { repeat: true })],
    ['Ctrl+tecla', k('c', 12, { ctrl: true })],
    ['Alt+tecla', k('v', 12, { alt: true })],
    ['Meta+tecla', k('a', 12, { meta: true })],
    ['Backspace', k('Backspace', 12)],
    ['Tab', k('Tab', 12)],
    ['flecha', k('ArrowUp', 12)],
    ['F3', k('F3', 12)],
    ['Escape', k('Escape', 12)],
  ]
  for (const [nombre, corte] of cortes) {
    it(`${nombre} corta: la ráfaga vuelve a empezar`, () => {
      const d = new DetectorLector({ umbralMs: 50 })
      const r = correr(d, [k('1', 0), k('2', 4), k('3', 8), corte, k('4', 16), k('5', 20), k('6', 24), k('Enter', 28)])
      expect(r[3], nombre).toEqual({ tipo: 'nada' })
      expect(r[4], nombre).toEqual({ tipo: 'inicio' })
      expect(r.at(-1), nombre).toEqual({ tipo: 'nada' }) // "456" son 3
    })
  }

  it('Shift no corta ni cuenta; la mayúscula entra tal cual', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    const r = correr(d, [
      k('7', 0),
      k('Shift', 3, { shift: true }),
      k('A', 6, { shift: true }),
      k('1', 9),
      k('2', 12),
      k('Enter', 15),
    ])
    expect(r[1]).toEqual({ tipo: 'nada' })
    expect(r[2]).toEqual({ tipo: 'rafaga' })
    expect(r.at(-1)).toEqual({ tipo: 'lectura', codigo: '7A12' })
  })

  it('reiniciar() descarta la ráfaga en curso', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    correr(d, [k('1', 0), k('2', 5), k('3', 10), k('4', 15)])
    d.reiniciar()
    expect(d.procesar(k('Enter', 20))).toEqual({ tipo: 'nada' })
  })
})

// Protección para códigos con letras (Parada 1): la letra que llega a menos
// del umbral del carácter anterior sale como 'rafaga' (la caja no la ejecuta
// como comando); a ≥ umbral sale como 'inicio' (sí es comando). La primera
// letra de una lectura que empieza con letra es 'inicio' (límite conocido).
describe('lector: protección para códigos con letras', () => {
  it('7HMF1234: H, M y F dentro de la ráfaga son ráfaga; la lectura trae las letras', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    const r = correr(d, secuencia('7HMF1234', 0, 5))
    expect(r[0]).toEqual({ tipo: 'inicio' })
    expect(r[1]).toEqual({ tipo: 'rafaga' })
    expect(r[2]).toEqual({ tipo: 'rafaga' })
    expect(r[3]).toEqual({ tipo: 'rafaga' })
    expect(r.at(-1)).toEqual({ tipo: 'lectura', codigo: '7HMF1234' })
  })

  it('una letra a ≥ umbral del carácter anterior es inicio (comando)', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(d.procesar(k('3', 0))).toEqual({ tipo: 'inicio' })
    expect(d.procesar(k('h', 50))).toEqual({ tipo: 'inicio' })
    expect(d.procesar(k('r', 300))).toEqual({ tipo: 'inicio' })
  })

  it('una letra a < umbral es ráfaga aunque no termine en lectura', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(d.procesar(k('3', 0))).toEqual({ tipo: 'inicio' })
    expect(d.procesar(k('r', 30))).toEqual({ tipo: 'rafaga' })
  })

  it('límite conocido: la primera letra de una lectura que empieza con letra es inicio', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    const r = correr(d, secuencia('Ver1356', 1000, 5))
    expect(r[0]).toEqual({ tipo: 'inicio' })
    expect(r.at(-1)).toEqual({ tipo: 'lectura', codigo: 'Ver1356' })
  })
})

// RF-27, RN-15 (T-PC1-19): los modales nuevos (ajuste E/D, abrir_cajon G,
// consultar_ventas Alt+T y sena_envase) operan con TipoModal = 'ignorar'.
// Toda lectura rápida del lector (ráfaga < umbralMs terminada en Enter) se
// ignora con aviso (dispara sonido de error en la caja), incluso sobre la
// búsqueda o sin turno.
describe('lector: modales nuevos de T-PC1-19 ignoran ráfagas (RF-27, RN-15)', () => {
  const MODALES_NUEVOS: ReadonlyArray<{ nombre: string; tipoModal: TipoModal; turno: 'abierto' | 'sin_turno' }> = [
    { nombre: 'ajuste (E/D)', tipoModal: 'ignorar', turno: 'abierto' },
    { nombre: 'abrir_cajon (G) con turno', tipoModal: 'ignorar', turno: 'abierto' },
    { nombre: 'abrir_cajon (G) sin turno', tipoModal: 'ignorar', turno: 'sin_turno' },
    { nombre: 'consultar_ventas (Alt+T) con turno', tipoModal: 'ignorar', turno: 'abierto' },
    { nombre: 'consultar_ventas (Alt+T) sin turno', tipoModal: 'ignorar', turno: 'sin_turno' },
    // T-PC1-22 (RF-64): el informe también ignora el lector.
    { nombre: 'informe de ventas (Alt+Z) con turno', tipoModal: 'ignorar', turno: 'abierto' },
    { nombre: 'informe de ventas (Alt+Z) sin turno', tipoModal: 'ignorar', turno: 'sin_turno' },
    { nombre: 'sena_envase (+ Seña / + Envase / Devolver)', tipoModal: 'ignorar', turno: 'abierto' },
  ]

  for (const m of MODALES_NUEVOS) {
    it(`${m.nombre}: ráfaga rápida se detecta e ignora con AVISO_MODAL`, () => {
      const d = new DetectorLector({ umbralMs: 50 })
      const res = correr(d, secuencia(EAN_COCA, 100, 5))
      expect(res.at(-1)).toEqual({ tipo: 'lectura', codigo: EAN_COCA })
      expect(destinoLectura({ modal: m.tipoModal, busqueda: false, turno: m.turno })).toEqual({
        tipo: 'ignorar',
        aviso: AVISO_MODAL,
      })
      expect(destinoLectura({ modal: m.tipoModal, busqueda: true, turno: m.turno })).toEqual({
        tipo: 'ignorar',
        aviso: AVISO_MODAL,
      })
    })
  }
})

// T-PC4-01, tanda 3 (RN-15, RF-03, @PC-4 HU-02): la etiqueta EAN-13 de la balanza
// es una lectura más. No hay cambios en teclado/: estas pruebas fijan que el
// detector y el destino por modo la traten igual que cualquier código; la
// interpreta el backend (prefijo, PLU, importe), nunca el frontend.
describe('lector: etiqueta de balanza (RN-15, T-PC4-01)', () => {
  const ETIQUETA = '2000101012009'

  it('la ráfaga de 13 dígitos + Enter es una lectura con el código tal cual', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(correr(d, secuencia(ETIQUETA, 100, 5)).at(-1)).toEqual({ tipo: 'lectura', codigo: ETIQUETA })
  })

  it('tipeada por una persona (120 ms) no es lectura: no se interpreta como etiqueta', () => {
    const d = new DetectorLector({ umbralMs: 50 })
    expect(correr(d, secuencia(ETIQUETA, 100, 120)).at(-1)).toEqual({ tipo: 'nada' })
  })

  for (const busqueda of [false, true]) {
    it(`en ${busqueda ? 'Búsqueda' : 'Escaneo'} con turno abierto llega al ticket como lector`, () => {
      expect(destinoLectura({ modal: null, busqueda, turno: 'abierto' })).toEqual({ tipo: 'ticket' })
    })
  }

  it('en el modal de cobro se ignora con aviso (sonido de error)', () => {
    expect(destinoLectura({ modal: 'cobro', busqueda: false, turno: 'abierto' })).toEqual({ tipo: 'ignorar', aviso: AVISO_COBRO })
  })

  it('en el modal de pesable y en los de fondo se ignora con aviso', () => {
    for (const modal of ['pesable', 'ignorar'] as const) {
      expect(destinoLectura({ modal, busqueda: false, turno: 'abierto' })).toEqual({ tipo: 'ignorar', aviso: AVISO_MODAL })
    }
  })

  it('en un modal con campo de código llena el campo, no el ticket', () => {
    expect(destinoLectura({ modal: 'campo_codigo', busqueda: false, turno: 'abierto' })).toEqual({ tipo: 'campo_codigo' })
    expect(destinoLectura({ modal: 'consultor', busqueda: false, turno: 'sin_turno' })).toEqual({ tipo: 'campo_codigo' })
  })

  it('viaja sin tocar: sin multiplicador la entrada es la etiqueta; el backend decide', () => {
    expect(entradaParaLectura('', ETIQUETA, 1)).toBe(ETIQUETA)
    expect(entradaParaLectura('3*', ETIQUETA, 1)).toBe(`3*${ETIQUETA}`) // el backend la rechaza (datos_invalidos)
  })
})
