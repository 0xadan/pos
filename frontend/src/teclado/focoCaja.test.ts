import { describe, expect, it } from 'vitest'
import { clasificarFoco, debeRecuperarFoco, teclaParaCampo, type ElementoMirado } from './focoCaja'

function el(tagName: string, extra: Partial<ElementoMirado> & { role?: string } = {}): ElementoMirado {
  const { role, ...resto } = extra
  return { tagName, getAttribute: (n) => (n === 'role' ? (role ?? null) : null), ...resto }
}
const tecla = (key: string, mod: Partial<{ ctrlKey: boolean; altKey: boolean; metaKey: boolean }> = {}) => ({
  key,
  ctrlKey: false,
  altKey: false,
  metaKey: false,
  ...mod,
})

describe('foco de la caja (T-DIS-15, RN-15)', () => {
  it('clasifica el foco', () => {
    expect(clasificarFoco(null)).toBe('libre')
    expect(clasificarFoco(el('BODY'))).toBe('libre')
    expect(clasificarFoco(el('INPUT', { type: 'text' }))).toBe('campo')
    expect(clasificarFoco(el('input', { type: 'number' }))).toBe('campo')
    expect(clasificarFoco(el('INPUT', { type: 'checkbox' }))).toBe('control')
    expect(clasificarFoco(el('TEXTAREA'))).toBe('campo')
    expect(clasificarFoco(el('SELECT'))).toBe('campo')
    expect(clasificarFoco(el('DIV', { isContentEditable: true }))).toBe('campo')
    expect(clasificarFoco(el('BUTTON'))).toBe('control')
    expect(clasificarFoco(el('A'))).toBe('control')
    expect(clasificarFoco(el('DIV', { role: 'option' }))).toBe('control')
    expect(clasificarFoco(el('DIV'))).toBe('inerte')
  })

  it('recupera el foco solo si quedó en el body o en un elemento inerte', () => {
    expect(debeRecuperarFoco(null)).toBe(true)
    expect(debeRecuperarFoco(el('BODY'))).toBe(true)
    expect(debeRecuperarFoco(el('DIV'))).toBe(true)
    expect(debeRecuperarFoco(el('INPUT', { type: 'text' }))).toBe(false)
    expect(debeRecuperarFoco(el('BUTTON'))).toBe(false)
  })

  it('dígitos, *, coma y punto van al campo con el foco en el body', () => {
    for (const k of ['4', '*', ',', '.', 'x']) expect(teclaParaCampo(tecla(k), el('BODY'))).toBe(true)
  })

  it('con el foco en un campo no se toca (RN-15: no robar el foco)', () => {
    expect(teclaParaCampo(tecla('4'), el('INPUT', { type: 'text' }))).toBe(false)
    expect(teclaParaCampo(tecla('Enter'), el('INPUT', { type: 'text' }))).toBe(false)
    expect(teclaParaCampo(tecla('a'), el('TEXTAREA'))).toBe(false)
  })

  it('con un botón con foco: las imprimibles van al campo; Enter y espacio activan el botón', () => {
    expect(teclaParaCampo(tecla('7'), el('BUTTON'))).toBe(true)
    expect(teclaParaCampo(tecla('Enter'), el('BUTTON'))).toBe(false)
    expect(teclaParaCampo(tecla(' '), el('BUTTON'))).toBe(false)
  })

  it('Enter con el foco en el body pasa al campo', () => {
    expect(teclaParaCampo(tecla('Enter'), el('BODY'))).toBe(true)
  })

  it('los atajos con modificador y las teclas de función siguen como hoy', () => {
    expect(teclaParaCampo(tecla('i', { altKey: true }), el('BODY'))).toBe(false)
    expect(teclaParaCampo(tecla('c', { ctrlKey: true }), el('BODY'))).toBe(false)
    expect(teclaParaCampo(tecla('v', { metaKey: true }), el('BODY'))).toBe(false)
    expect(teclaParaCampo(tecla('F2'), el('BODY'))).toBe(false)
    expect(teclaParaCampo(tecla('Escape'), el('BODY'))).toBe(false)
    expect(teclaParaCampo(tecla('ArrowDown'), el('BODY'))).toBe(false)
    expect(teclaParaCampo({ ...tecla('a'), isComposing: true }, el('BODY'))).toBe(false)
  })
})
