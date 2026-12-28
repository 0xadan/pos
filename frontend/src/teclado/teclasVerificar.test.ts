// CP-46 "Atajos capturados" (parte automatizable), RNF-16 (incluidas F3, F6,
// F7, F11, Alt+E, Alt+T, Alt+V) y sección 5 del documento maestro (tabla
// completa, con las teclas de adentro de los modales). Hueco 4a: más
// Alt+1…Alt+5 (RF-63, panel) y las teclas que el navegador usaría (F5,
// Ctrl+R, F12, F7, Alt solo, Ctrl+W/Q/P/F/+/-). Hueco 5a: gestos táctiles y
// clic derecho como filas aparte. Plan T-PC1-08 (b), "teclasVerificar: lista
// completa". T-PC1-08 (b).
//
// Contrato que asumen estas pruebas (frontend/src/teclado/teclasVerificar.ts):
//
//   export type GrupoTecla = 'seccion5' | 'modal' | 'panel' | 'bloqueada'
//   export interface TeclaVerificar {
//     id: string          // único, como se muestra: 'A', '0', '*', 'Espacio', 'Enter', 'Esc',
//                         // 'Supr', '↑', '↓', 'F3', 'Alt+E', 'Alt+1', 'Alt', 'Ctrl+R', 'Ctrl++', 'Ctrl+-'
//     tecla: string       // KeyboardEvent.key del keydown: letras en minúscula ('a', 'r'),
//                         // ' ', 'Enter', 'Escape', 'Delete', 'ArrowUp', 'F3', '1', '+', 'Alt'
//     alt: boolean; ctrl: boolean; shift: boolean   // modificadores del keydown (Alt solo: alt = true)
//     descripcion: string // qué hace en la caja (o qué haría el navegador)
//     grupo: GrupoTecla
//   }
//   export interface GestoVerificar { id: string; descripcion: string }
//   export const TECLAS: readonly TeclaVerificar[]
//   export const GESTOS: readonly GestoVerificar[]  // ids: 'pellizcar', 'deslizar-volver',
//                                                   //      'toque-largo', 'teclado-en-pantalla', 'clic-derecho'
//   export function identificar(ev: { key: string; altKey: boolean; ctrlKey: boolean;
//                                     shiftKey: boolean; metaKey: boolean }): string | null
//   // id de la tecla de la lista, o null. Letras sin importar mayúscula (Bloq Mayús);
//   // Shift no cuenta en los símbolos ('*' con Shift+8 es '*'). Una modificadora sola
//   // ('Alt') se identifica por su key.
//
// Desde T-PC1-11 (RF-27, sección 5): config/atajos.json y el vector
// compartido con Go (testdata/teclado/catalogo.json) usan exactamente las
// teclas de esta lista (sin las fijas del campo de código): toda tecla del
// mapa se captura (CP-46) y toda tecla capturada de la sección 5 tiene acción.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { GESTOS, TECLAS, identificar } from './teclasVerificar'

type Mods = { alt?: boolean; ctrl?: boolean; shift?: boolean }
function ev(key: string, m: Mods = {}) {
  return { key, altKey: !!m.alt, ctrlKey: !!m.ctrl, shiftKey: !!m.shift, metaKey: false }
}

// Escrita a mano desde la tabla de la sección 5 (id, keydown esperado).
const SECCION5: Array<[string, ReturnType<typeof ev>]> = [
  // Campo de código en modo Escaneo: números, `*`, `,` y `.`; `N*` y `01` + Enter.
  ...'0123456789'.split('').map((d): [string, ReturnType<typeof ev>] => [d, ev(d)]),
  ['*', ev('*')],
  [',', ev(',')],
  ['.', ev('.')],
  ['Enter', ev('Enter')],
  ['Espacio', ev(' ')],
  ['A', ev('a')],
  ['M', ev('m')],
  ['B', ev('b')],
  ['W', ev('w')],
  ['C', ev('c')],
  ['G', ev('g')],
  ['Q', ev('q')],
  ['F3', ev('F3')],
  ['Alt+S', ev('s', { alt: true })],
  ['E', ev('e')],
  ['D', ev('d')],
  ['R', ev('r')],
  ['Y', ev('y')],
  ['F', ev('f')],
  ['F2', ev('F2')],
  ['X', ev('x')],
  ['Z', ev('z')],
  ['F6', ev('F6')],
  ['F11', ev('F11')],
  ['Alt+W', ev('w', { alt: true })],
  ['Alt+E', ev('e', { alt: true })],
  ['Alt+T', ev('t', { alt: true })],
  ['Alt+Z', ev('z', { alt: true })],
  ['Alt+V', ev('v', { alt: true })],
  ['Esc', ev('Escape')],
  ['Alt+I', ev('i', { alt: true })],
  ['Alt+P', ev('p', { alt: true })],
  ['P', ev('p')],
  ['V', ev('v')],
  ['U', ev('u')],
  ['H', ev('h')],
  ['Supr', ev('Delete')],
  ['+', ev('+')],
  ['-', ev('-')],
  ['↑', ev('ArrowUp')],
  ['↓', ev('ArrowDown')],
]

// Adentro del modal de cobro: 1–5 (ya están), F5…F8 billetes, J justo, Enter, P.
const MODAL: Array<[string, ReturnType<typeof ev>]> = [
  ['F5', ev('F5')],
  ['F7', ev('F7')],
  ['F8', ev('F8')],
  ['J', ev('j')],
]

// Hueco 4a: panel de genéricos (RF-63).
const PANEL: Array<[string, ReturnType<typeof ev>]> = [1, 2, 3, 4, 5].map((n) => [`Alt+${n}`, ev(String(n), { alt: true })])

// Hueco 4a + último párrafo de la sección 5: teclas que el navegador usaría.
const BLOQUEADAS: Array<[string, ReturnType<typeof ev>]> = [
  ['Ctrl+R', ev('r', { ctrl: true })],
  ['F12', ev('F12')],
  ['Alt', ev('Alt', { alt: true })],
  ['Ctrl+W', ev('w', { ctrl: true })],
  ['Ctrl+Q', ev('q', { ctrl: true })],
  ['Ctrl+P', ev('p', { ctrl: true })],
  ['Ctrl+F', ev('f', { ctrl: true })],
  ['Ctrl++', ev('+', { ctrl: true })],
  ['Ctrl+-', ev('-', { ctrl: true })],
  // Revisión ronda 1, ítem 3.
  ['Ctrl+Tab', ev('Tab', { ctrl: true })],
  ...'123456789'.split('').map((d): [string, ReturnType<typeof ev>] => [`Ctrl+${d}`, ev(d, { ctrl: true })]),
  ['Ctrl+0', ev('0', { ctrl: true })],
  ['Ctrl+L', ev('l', { ctrl: true })],
  ['Ctrl+T', ev('t', { ctrl: true })],
  ['Ctrl+N', ev('n', { ctrl: true })],
  ['Ctrl+U', ev('u', { ctrl: true })],
  ['Ctrl+Shift+Supr', ev('Delete', { ctrl: true, shift: true })],
  ['Shift+F10', ev('F10', { shift: true })],
]

const ESPERADAS = [...SECCION5, ...MODAL, ...PANEL, ...BLOQUEADAS]
const ids = TECLAS.map((t) => t.id)

describe('teclasVerificar: lista completa (CP-46, RNF-16)', () => {
  it('la lista escrita a mano no tiene repetidas (control de la prueba)', () => {
    const propios = ESPERADAS.map(([id]) => id)
    expect(new Set(propios).size).toBe(propios.length)
  })

  it.each(ESPERADAS)('está %s', (id) => {
    expect(ids).toContain(id)
  })

  it('RNF-16 nombra explícitamente F3, F6, F7, F11, Alt+E, Alt+T y Alt+V', () => {
    for (const id of ['F3', 'F6', 'F7', 'F11', 'Alt+E', 'Alt+T', 'Alt+V']) expect(ids).toContain(id)
  })

  it('lo que sobra respecto de la lista a mano solo puede ser una tecla bloqueada del navegador', () => {
    const esperadas = new Set(ESPERADAS.map(([id]) => id))
    const extra = TECLAS.filter((t) => !esperadas.has(t.id))
    for (const t of extra) expect(t.grupo, `extra ${t.id}`).toBe('bloqueada')
  })

  it('no figuran las eliminadas de StarPOS (N, L, F9, F4, I) ni la reservada K', () => {
    for (const id of ['N', 'L', 'F9', 'F4', 'I', 'K']) expect(ids).not.toContain(id)
    for (const k of ['n', 'l', 'i', 'k', 'F9', 'F4']) expect(identificar(ev(k)), k).toBeNull()
  })

  it('sin ids repetidos ni dos entradas con el mismo keydown', () => {
    expect(new Set(ids).size).toBe(ids.length)
    const firmas = TECLAS.map((t) => `${t.alt ? 'A' : ''}${t.ctrl ? 'C' : ''}${t.shift ? 'S' : ''}|${t.tecla}`)
    expect(new Set(firmas).size).toBe(firmas.length)
  })

  it('cada entrada tiene descripción y un grupo válido', () => {
    for (const t of TECLAS) {
      expect(t.descripcion.trim(), t.id).not.toBe('')
      expect(['seccion5', 'modal', 'panel', 'bloqueada'], t.id).toContain(t.grupo)
    }
  })

  it('Alt+1…Alt+5 van en el grupo panel; Ctrl+R, F12, Alt solo, Ctrl+W/Q/P/F/+/-/Tab/0-9/L/T/N/U, Ctrl+Shift+Supr y Shift+F10 en bloqueada', () => {
    const grupo = (id: string) => TECLAS.find((t) => t.id === id)?.grupo
    for (const [id] of PANEL) expect(grupo(id), id).toBe('panel')
    for (const [id] of BLOQUEADAS) expect(grupo(id), id).toBe('bloqueada')
  })
})

describe('teclasVerificar: identificar', () => {
  it.each(ESPERADAS)('el keydown de %s se identifica', (id, e) => {
    expect(identificar(e)).toBe(id)
  })

  it('cada entrada se identifica con su propio keydown (la usa la pantalla y Playwright)', () => {
    for (const t of TECLAS) {
      expect(identificar({ key: t.tecla, altKey: t.alt, ctrlKey: t.ctrl, shiftKey: t.shift, metaKey: false }), t.id).toBe(t.id)
    }
  })

  it('letras con Bloq Mayús: mismo id', () => {
    expect(identificar(ev('A'))).toBe('A')
    expect(identificar(ev('E', { alt: true }))).toBe('Alt+E')
  })

  it('`*` escrito con Shift (Shift+8 o Shift++ según el teclado) es `*`', () => {
    expect(identificar(ev('*', { shift: true }))).toBe('*')
  })

  it('distingue la letra sola de Alt+letra y de Ctrl+letra', () => {
    expect(identificar(ev('r'))).toBe('R')
    expect(identificar(ev('r', { ctrl: true }))).toBe('Ctrl+R')
    expect(identificar(ev('e', { alt: true }))).toBe('Alt+E')
    expect(identificar(ev('1', { alt: true }))).toBe('Alt+1')
    expect(identificar(ev('1'))).toBe('1')
  })

  it('teclas fuera de la lista → null', () => {
    for (const e of [ev('F1'), ev('F10'), ev('Tab'), ev('x', { ctrl: true }), ev('9', { alt: true }),ev('9', { alt: true, ctrl: true })]) {
      expect(identificar(e), JSON.stringify(e)).toBeNull()
    }
  })
})

describe('teclasVerificar: gestos (hueco 5a)', () => {
  it('pellizcar, deslizar para volver, toque largo, teclado en pantalla y clic derecho', () => {
    expect(GESTOS.map((g) => g.id).sort()).toEqual(
      ['clic-derecho', 'deslizar-volver', 'pellizcar', 'teclado-en-pantalla', 'toque-largo'].sort(),
    )
    for (const g of GESTOS) expect(g.descripcion.trim(), g.id).not.toBe('')
  })

  it('los ids de gestos no chocan con los de teclas', () => {
    for (const g of GESTOS) expect(ids).not.toContain(g.id)
  })
})

// RF-27 sección 5 CP-46 (T-PC1-11): teclasVerificar ↔ config/atajos.json ↔ vector.
describe('teclasVerificar: coincide con config/atajos.json y el vector compartido', () => {
  function leer<T>(rel: string): T {
    return JSON.parse(readFileSync(new URL(rel, import.meta.url), 'utf8')) as T
  }
  const vector = leer<{ acciones: Array<{ accion: string; tecla: string }>; fijas: string[] }>(
    '../../../testdata/teclado/catalogo.json',
  )
  const capturadas = TECLAS.filter((t) => t.grupo !== 'bloqueada').map((t) => t.id)
  const fijas = new Set(vector.fijas)

  it('las teclas del vector son las capturadas de la sección 5, el cobro y el panel, sin las fijas', () => {
    const delVector = new Set(vector.acciones.map((a) => a.tecla))
    const esperadas = new Set(capturadas.filter((id) => !fijas.has(id)))
    expect([...delVector].sort()).toEqual([...esperadas].sort())
  })

  it('las fijas del vector están todas en la lista', () => {
    for (const f of vector.fijas) expect(capturadas, f).toContain(f)
  })

  it('config/atajos.json tiene las mismas acciones y teclas que el vector', () => {
    const repo = leer<{ version: number; teclas: Record<string, string> }>('../../../config/atajos.json')
    expect(repo.version).toBe(1)
    expect(repo.teclas).toEqual(Object.fromEntries(vector.acciones.map((a) => [a.accion, a.tecla])))
  })
})
