// RF-32 (U cambia de operador), RN-21 (permisos del Cajero y bloqueo por PIN), HU-03 (@PC-4), supuesto 3
// (bloqueo 5 intentos, 5 min). Funciones puras de lib/operador.ts (T-PC4-02, tanda 1).
//
// Contrato que asumen estas pruebas (frontend/src/lib/operador.ts, plan «Estado del operador»):
//   export type RolOperador = 'DUENO' | 'CAJERO'
//   export interface Operador { usuarioId: number; nombre: string; rol: RolOperador; duenoVerificado: boolean }
//   export function horaBloqueo(hasta: Date): string          // 'HH:MM' en America/Argentina/Buenos_Aires
//   export function textoIndicador(op: Operador): { nombre: string; estado: string }
//        // Cajero: 'Cajero'; Dueño sin verificar: 'pide PIN'; Dueño verificado: '✓ Verificado'
//   export function textoSesion(op: Operador): string          // 'Sesión: Dueño' / 'Sesión: Ana (Cajero)'
//   export type Visible = 'compras' | 'aumento' | 'historial' | 'costos' | 'usuarios' | 'facturacion' | 'tope-anual'
//   export function puedeVer(op: Operador, que: Visible): boolean
//   export function pinsIguales(a: string, b: string): boolean // iguales y de 4 a 8 números
import { describe, expect, it } from 'vitest'
import { horaBloqueo, pinsIguales, puedeVer, textoIndicador, textoSesion, type Operador, type Visible } from './operador'

const DUENO: Operador = { usuarioId: 1, nombre: 'Dueño', rol: 'DUENO', duenoVerificado: false }
const DUENO_OK: Operador = { ...DUENO, duenoVerificado: true }
const ANA: Operador = { usuarioId: 2, nombre: 'Ana', rol: 'CAJERO', duenoVerificado: false }

describe('horaBloqueo: «Bloqueado hasta HH:MM» en hora de Buenos Aires (HU-03, RN-21)', () => {
  it('bloqueado_hasta en UTC se muestra a UTC-3', () => {
    expect(horaBloqueo(new Date('2026-12-14T15:05:00.000Z'))).toBe('12:05')
  })
  it('ahora + Retry-After: 15:00 UTC + 300 s = 12:05', () => {
    const ahora = Date.parse('2026-12-14T15:00:00.000Z')
    expect(horaBloqueo(new Date(ahora + 300 * 1000))).toBe('12:05')
  })
  it('pasa de día: 02:30 UTC es 23:30 del día anterior en Buenos Aires', () => {
    expect(horaBloqueo(new Date('2026-12-15T02:30:00.000Z'))).toBe('23:30')
  })
  it('medianoche de Buenos Aires: 03:00 UTC es 00:00', () => {
    expect(horaBloqueo(new Date('2026-12-15T03:00:00.000Z'))).toBe('00:00')
  })
  it('siempre dos dígitos', () => {
    expect(horaBloqueo(new Date('2026-12-14T12:09:00.000Z'))).toBe('09:09')
  })
  it('no depende de la zona de la PC ni del horario de verano', () => {
    expect(horaBloqueo(new Date('2027-01-10T23:59:00.000Z'))).toBe('20:59')
  })
})

describe('textoIndicador y textoSesion (HU-03; dibujos CajaOperador*)', () => {
  it('Cajero: nombre y «Cajero»', () => {
    expect(textoIndicador(ANA)).toEqual({ nombre: 'Ana', estado: 'Cajero' })
  })
  it('Dueño sin verificar: «pide PIN»', () => {
    expect(textoIndicador(DUENO)).toEqual({ nombre: 'Dueño', estado: 'pide PIN' })
  })
  it('Dueño verificado: «✓ Verificado»', () => {
    expect(textoIndicador(DUENO_OK)).toEqual({ nombre: 'Dueño', estado: '✓ Verificado' })
  })
  it('sesión de Configuración', () => {
    expect(textoSesion(DUENO)).toBe('Sesión: Dueño')
    expect(textoSesion(DUENO_OK)).toBe('Sesión: Dueño')
    expect(textoSesion(ANA)).toBe('Sesión: Ana (Cajero)')
  })
})

describe('puedeVer por rol (RN-21, RF-32)', () => {
  const COMUNES: Visible[] = ['compras', 'aumento', 'historial', 'costos', 'facturacion', 'tope-anual']
  it.each(COMUNES)('el Cajero no ve %s', (que) => {
    expect(puedeVer(ANA, que)).toBe(false)
  })
  it('el Cajero tampoco ve «usuarios»', () => {
    expect(puedeVer(ANA, 'usuarios')).toBe(false)
  })
  it.each(COMUNES)('el Dueño, verificado o no, ve %s', (que) => {
    expect(puedeVer(DUENO, que)).toBe(true)
    expect(puedeVer(DUENO_OK, que)).toBe(true)
  })
  it('«Usuarios» solo con el Dueño verificado (decisión 1)', () => {
    expect(puedeVer(DUENO, 'usuarios')).toBe(false)
    expect(puedeVer(DUENO_OK, 'usuarios')).toBe(true)
  })
})

describe('pinsIguales: «Repetí el PIN» (RN-21)', () => {
  it('iguales y de 4 a 8 números', () => {
    expect(pinsIguales('1234', '1234')).toBe(true)
    expect(pinsIguales('12345678', '12345678')).toBe(true)
  })
  it('distintos', () => {
    expect(pinsIguales('1234', '1235')).toBe(false)
  })
  it('iguales pero fuera de 4 a 8 números', () => {
    expect(pinsIguales('123', '123')).toBe(false)
    expect(pinsIguales('123456789', '123456789')).toBe(false)
    expect(pinsIguales('', '')).toBe(false)
  })
  it('iguales pero con letras', () => {
    expect(pinsIguales('12a4', '12a4')).toBe(false)
  })
})
