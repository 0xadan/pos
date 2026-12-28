// RF-27 CP-46 RN-15 (T-PC1-24): campo que captura la tecla de un atajo en
// #/configuracion. Pura, sin DOM; tiempos inyectados.
//
// Contrato (teclado/capturaTecla.ts):
//
//   export type ListasTeclas = Pick<ConfigTeclado, 'fijas' | 'eliminadas' | 'reservadas' | 'bloqueadas'>
//   export type ResultadoCaptura =
//     | { tipo: 'asignada'; tecla: string }
//     | { tipo: 'rechazada'; tecla: string; mensaje: string }  // tecla = la apretada; mensaje la nombra
//     | { tipo: 'lectura' }                                    // lector: se ignora con sonido de error
//     | { tipo: 'nada' }
//   export class CapturaTecla {
//     constructor(op: { tecla: string; listas: ListasTeclas; umbralMs: number })
//     get tecla(): string   // valor del campo
//     procesar(ev: TeclaLector): ResultadoCaptura
//   }
//
// Tab, Esc, Enter y los modificadores solos dan 'nada' (conservan su función).
// Los choques entre acciones y las letras en Búsqueda los valida el backend al
// guardar (así se pueden intercambiar dos teclas).
import { describe, expect, it } from 'vitest'
import { CapturaTecla } from './capturaTecla'
import type { TeclaLector } from './lector'

const LISTAS = {
  fijas: ['0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '*', ',', '.', 'Enter', 'Esc'],
  eliminadas: ['N', 'L', 'F9', 'F4', 'F12', 'I'],
  reservadas: ['K'],
  bloqueadas: ['F12', 'Alt', 'Ctrl+R', 'Ctrl+W', 'Ctrl+P', 'Shift+F10'],
}

function ev(key: string, timeStamp: number, mods: Partial<TeclaLector> = {}): TeclaLector {
  return { key, timeStamp, altKey: false, ctrlKey: false, metaKey: false, shiftKey: false, repeat: false, ...mods }
}

function campo(tecla = 'R') {
  return new CapturaTecla({ tecla, listas: LISTAS, umbralMs: 50 })
}

describe('capturaTecla: teclas válidas (RF-27)', () => {
  it.each([
    ['t', {}, 'T'],
    ['F3', {}, 'F3'],
    ['r', { altKey: true }, 'Alt+R'],
    ['1', { altKey: true }, 'Alt+1'],
    [' ', {}, 'Espacio'],
    ['Delete', {}, 'Supr'],
    ['ArrowUp', {}, '↑'],
    ['ArrowDown', {}, '↓'],
  ] as const)('%s %o → %s', (key, mods, quiero) => {
    const c = campo()
    expect(c.procesar(ev(key, 1000, mods))).toEqual({ tipo: 'asignada', tecla: quiero })
    expect(c.tecla).toBe(quiero)
  })
})

describe('capturaTecla: teclas prohibidas (CP-46)', () => {
  it.each([
    ['F12', {}, 'F12'], // bloqueada y eliminada
    ['F9', {}, 'F9'],
    ['n', {}, 'N'],
    ['i', {}, 'I'],
    ['k', {}, 'K'], // reservada
    ['5', {}, '5'], // fija
    ['*', {}, '*'],
    ['r', { ctrlKey: true }, 'Ctrl+R'],
    ['F10', { shiftKey: true }, 'Shift+F10'],
  ] as const)('%s %o se rechaza y el campo no cambia', (key, mods, nombre) => {
    const c = campo()
    const r = c.procesar(ev(key, 1000, mods))
    expect(r).toMatchObject({ tipo: 'rechazada', tecla: nombre })
    expect((r as { mensaje: string }).mensaje).toContain(nombre)
    expect(c.tecla).toBe('R')
  })

  it.each(['Tab', 'Escape', 'Enter', 'Shift', 'Control', 'Alt', 'Meta'])('%s sola no hace nada', (key) => {
    const c = campo()
    expect(c.procesar(ev(key, 1000))).toEqual({ tipo: 'nada' })
    expect(c.tecla).toBe('R')
  })
})

describe('capturaTecla: lectura del lector (RN-15)', () => {
  it.each(['7790895000997', 'ABC123', 'TTTT'])('%s no asigna ninguna tecla', (codigo) => {
    const c = campo()
    let t = 1000
    for (const k of codigo) c.procesar(ev(k, (t += 5)))
    expect(c.procesar(ev('Enter', t + 5))).toEqual({ tipo: 'lectura' })
    expect(c.tecla).toBe('R')
  })

  it('una lectura no borra la tecla que la persona había elegido antes', () => {
    const c = campo()
    c.procesar(ev('t', 1000))
    let t = 2000
    for (const k of 'QWERTY') c.procesar(ev(k, (t += 5)))
    expect(c.procesar(ev('Enter', t + 5))).toEqual({ tipo: 'lectura' })
    expect(c.tecla).toBe('T')
  })

  it('teclas de una persona (≥ umbral) se asignan una tras otra', () => {
    const c = campo()
    c.procesar(ev('t', 1000))
    c.procesar(ev('y', 1120))
    expect(c.tecla).toBe('Y')
  })
})

describe('capturaTecla: según el modo de la acción (CP-46)', () => {
  const conModo = (modo: 'global' | 'busqueda' | 'escaneo') => new CapturaTecla({ tecla: 'F3', modo, listas: LISTAS, umbralMs: 50 })

  it.each([
    [' ', 'Espacio'],
    ['Delete', 'Supr'],
    ['ArrowUp', '↑'],
    ['ArrowDown', '↓'],
  ])('%s se rechaza en global y búsqueda, no en escaneo', (key, nombre) => {
    for (const modo of ['global', 'busqueda'] as const) {
      expect(conModo(modo).procesar(ev(key, 1000))).toMatchObject({ tipo: 'rechazada', tecla: nombre })
    }
    expect(conModo('escaneo').procesar(ev(key, 1000))).toEqual({ tipo: 'asignada', tecla: nombre })
  })

  // D41: en el cobro las flechas ya recorren los medios.
  it('↑/↓ se rechazan para un medio del cobro, no para otra acción del cobro', () => {
    const de = (accion: string) => new CapturaTecla({ tecla: 'Alt+1', accion, modo: 'cobro', listas: LISTAS, umbralMs: 50 })
    for (const [key, nombre] of [['ArrowUp', '↑'], ['ArrowDown', '↓']] as const) {
      expect(de('medio_efectivo').procesar(ev(key, 1000))).toMatchObject({ tipo: 'rechazada', tecla: nombre })
      expect(de('justo').procesar(ev(key, 1000))).toEqual({ tipo: 'asignada', tecla: nombre })
    }
  })

  it.each([
    ['0', { altKey: true }, 'Alt+0'],
    ['PageDown', {}, 'Av Pág'],
    ['Backspace', {}, 'Retroceso'],
  ] as const)('%s %o se rechaza como %s', (key, mods, nombre) => {
    expect(campo().procesar(ev(key, 1000, mods))).toMatchObject({ tipo: 'rechazada', tecla: nombre })
  })
})
