// RF-91 CP-72 @PC-4 HU-06 "Nota para el turno siguiente" (T-PC4-08, tanda 1): lógica pura de la banda, el botón y los modales de notas.
//
// Firmas que asumen estas pruebas (frontend/src/lib/notasTurno.ts; sin DOM ni stores):
//
//   export interface NotaTurno { id: number; texto: string; creadaPor: string; creadaEn: string; hecha: boolean;
//                                hechaPor: string | null; hechaEn: string | null }   // ISO UTC; el tipo vive en notasTurnoApi.ts y se reexporta acá
//   export const TOPE_NOTA = 200
//   export function cuandoNota(iso: string, ahora: Date): string
//     // hora de America/Argentina/Buenos_Aires: «hoy H:MM», «ayer H:MM», «D/M H:MM», «D/M/AAAA H:MM» (otro año); H sin cero, MM con cero
//   export function pieNota(n: NotaTurno, ahora: Date): string
//     // pendiente «Dueño · ayer 21:05»; hecha «✓ Ana · hoy 8:12» (usa hechaPor/hechaEn)
//   export function largoNota(texto: string): number            // code points (como utf8.RuneCountInString)
//   export function recortarAlTope(texto: string, tope?: number): string   // corta a `tope` code points (por defecto 200)
//   export function puedeDejar(texto: string): boolean          // false si vacío o solo espacios
//   export function notasDeLaBanda(pendientes: readonly NotaTurno[], aperturaISO: string): NotaTurno[]
//     // solo las de creadaEn < apertura, en el orden recibido
//   export function presentacion(a: { hayBanda: boolean; cerradaConX: boolean; conCliente: boolean }): 'banda' | 'boton' | null
//   export function verLasN(n: number): string                  // «Ver las 3»
//   export function botonNotas(n: number): string               // «1 nota» / «3 notas»
//   export function pendientesMenu(n: number): string           // «1 pendiente» / «3 pendientes»; 0 → ''
//   export function claveCierre(turnoId: number): string        // «pos.notas.cerradas.turno=<id>»
import { describe, expect, it } from 'vitest'
import {
  TOPE_NOTA,
  botonNotas,
  claveCierre,
  cuandoNota,
  largoNota,
  notasDeLaBanda,
  pendientesMenu,
  pieNota,
  presentacion,
  puedeDejar,
  recortarAlTope,
  unaLinea,
  verLasN,
  type NotaTurno,
} from './notasTurno'

const nota = (o: Partial<NotaTurno> = {}): NotaTurno => ({
  id: 1,
  texto: 'Controlar vencimiento de lácteos',
  creadaPor: 'Dueño',
  creadaEn: '2026-12-17T00:05:00Z',
  hecha: false,
  hechaPor: null,
  hechaEn: null,
  ...o,
})

// 2026-12-17 12:00 en Buenos Aires (UTC-3)
const AHORA = new Date('2026-12-17T15:00:00Z')

describe('cuandoNota (RF-91): hora de Buenos Aires desde UTC', () => {
  it.each([
    ['2026-12-17T11:12:00Z', AHORA, 'hoy 8:12'],
    ['2026-12-17T00:05:00Z', AHORA, 'ayer 21:05'], // 21:05 del 16 en BA
    ['2026-12-10T13:30:00Z', AHORA, '10/12 10:30'],
    ['2026-01-03T12:07:00Z', AHORA, '3/1 9:07'],
    ['2025-03-05T12:07:00Z', AHORA, '5/3/2025 9:07'],
    // borde de medianoche de BA (03:00Z)
    ['2026-12-17T02:59:00Z', new Date('2026-12-17T03:00:00Z'), 'ayer 23:59'],
    ['2026-12-17T03:00:00Z', new Date('2026-12-17T03:00:00Z'), 'hoy 0:00'],
    ['2026-12-17T02:58:00Z', new Date('2026-12-17T02:59:00Z'), 'hoy 23:58'],
    // en UTC ya es el 17 pero en BA sigue el 16
    ['2026-12-16T23:30:00Z', new Date('2026-12-17T01:00:00Z'), 'hoy 20:30'],
    // fin de año: ayer cruza de año
    ['2026-12-31T20:00:00Z', new Date('2027-01-01T15:00:00Z'), 'ayer 17:00'],
    ['2026-12-30T20:00:00Z', new Date('2027-01-01T15:00:00Z'), '30/12/2026 17:00'],
  ])('%s con ahora %s → %s', (iso, ahora, esperado) => {
    expect(cuandoNota(iso, ahora)).toBe(esperado)
  })
})

describe('pieNota', () => {
  it('pendiente: «Dueño · ayer 21:05»', () => {
    expect(pieNota(nota(), AHORA)).toBe('Dueño · ayer 21:05')
  })
  it('hecha: «✓ Ana · hoy 8:12»', () => {
    expect(pieNota(nota({ hecha: true, hechaPor: 'Ana', hechaEn: '2026-12-17T11:12:00Z' }), AHORA)).toBe('✓ Ana · hoy 8:12')
  })
})

describe('largo y tope de 200 (code points)', () => {
  it('el tope es 200', () => expect(TOPE_NOTA).toBe(200))
  it.each([
    ['', 0],
    ['abc', 3],
    ['lácteos ñandú', 13],
    ['a😀b', 3],
    ['👨‍👩‍👧', 5], // cada code point cuenta, como en Go
  ])('largoNota(%j) = %i', (t, n) => expect(largoNota(t)).toBe(n))

  it('recortarAlTope deja 200 y no parte un emoji', () => {
    expect(recortarAlTope('a'.repeat(205), 200)).toBe('a'.repeat(200))
    expect(recortarAlTope('a'.repeat(199) + '😀😀', 200)).toBe('a'.repeat(199) + '😀')
    expect(recortarAlTope('corto', 200)).toBe('corto')
    expect(recortarAlTope('a'.repeat(205))).toBe('a'.repeat(200))
  })
})

describe('puedeDejar', () => {
  it.each([
    ['', false],
    ['   ', false],
    ['\n\t ', false],
    ['x', true],
    ['  hola  ', true],
  ])('%j → %s', (t, ok) => expect(puedeDejar(t)).toBe(ok))
})

describe('notasDeLaBanda: solo las creadas antes de la apertura (decisión 1)', () => {
  const apertura = '2026-12-17T11:00:00Z'
  const a = nota({ id: 1, creadaEn: '2026-12-16T22:00:00Z' })
  const b = nota({ id: 2, creadaEn: '2026-12-17T10:59:59Z' })
  const igual = nota({ id: 3, creadaEn: apertura })
  const durante = nota({ id: 4, creadaEn: '2026-12-17T12:00:00Z' })
  it('descarta las de igual o posterior apertura y respeta el orden recibido', () => {
    expect(notasDeLaBanda([b, a, igual, durante], apertura).map((n) => n.id)).toEqual([2, 1])
  })
  it('sin pendientes → []', () => expect(notasDeLaBanda([], apertura)).toEqual([]))
})

describe('presentacion: banda o botón, nunca los dos', () => {
  it.each([
    [false, false, false, null],
    [false, false, true, null],
    [false, true, false, null],
    [false, true, true, null],
    [true, false, false, 'banda'],
    [true, false, true, 'boton'],
    [true, true, false, 'boton'],
    [true, true, true, 'boton'],
  ] as const)('hayBanda=%s cerradaConX=%s conCliente=%s → %s', (hayBanda, cerradaConX, conCliente, esperado) => {
    expect(presentacion({ hayBanda, cerradaConX, conCliente })).toBe(esperado)
  })
})

describe('textos', () => {
  it('verLasN', () => expect(verLasN(3)).toBe('Ver las 3'))
  it.each([
    [1, '1 nota'],
    [3, '3 notas'],
  ])('botonNotas(%i)', (n, t) => expect(botonNotas(n)).toBe(t))
  it.each([
    [0, ''],
    [1, '1 pendiente'],
    [3, '3 pendientes'],
  ])('pendientesMenu(%i)', (n, t) => expect(pendientesMenu(n)).toBe(t))
  it('claveCierre', () => expect(claveCierre(214)).toBe('pos.notas.cerradas.turno=214'))
})

describe('unaLinea (decisión c): saltos de línea a espacios', () => {
  it.each([
    ['a\nb', 'a b'],
    ['a\r\nb', 'a b'],
    ['sin saltos', 'sin saltos'],
  ])('%j → %j', (t, e) => expect(unaLinea(t)).toBe(e))
})
