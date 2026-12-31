// FIX-20261231 (RN-15): cuándo una flecha es del elemento con foco y cuándo queda libre para elegir en una fila.
// Sin DOM: los elementos son dobles que contestan `matches` y `closest`.
import { describe, expect, it } from 'vitest'
import { flechaOcupada, indiceVecino } from './flechas'

interface Doble {
  tipo?: string
  valor?: string
  inicio?: number | null
  fin?: number | null
  cumple?: string[]
  dentro?: string[]
}

function el(d: Doble): EventTarget {
  const cumple = d.cumple ?? []
  return {
    type: d.tipo,
    value: d.valor,
    selectionStart: d.inicio ?? null,
    selectionEnd: d.fin ?? d.inicio ?? null,
    matches: (s: string) => s.split(',').some((p) => cumple.includes(p.trim())),
    closest: (s: string) => (s.split(',').some((p) => (d.dentro ?? []).includes(p.trim())) ? {} : null),
  } as unknown as EventTarget
}

const tecla = (key: string, target: EventTarget | null = null, extra: Partial<KeyboardEvent> = {}) =>
  ({ key, target, defaultPrevented: false, shiftKey: false, ...extra }) as unknown as KeyboardEvent

const texto = (valor: string, inicio: number | null, fin = inicio) => el({ tipo: 'text', valor, inicio, fin, cumple: ['input'] })

describe('flechaOcupada', () => {
  it('sin elemento o en un botón común, la flecha queda libre', () => {
    expect(flechaOcupada(tecla('ArrowRight'))).toBe(false)
    expect(flechaOcupada(tecla('ArrowLeft', el({ cumple: ['button'] })))).toBe(false)
  })

  it('campo de texto vacío: libre', () => {
    expect(flechaOcupada(tecla('ArrowRight', texto('', 0)))).toBe(false)
    expect(flechaOcupada(tecla('ArrowLeft', texto('', 0)))).toBe(false)
  })

  it('con contenido: mueve el cursor y queda libre recién en la punta de ese lado', () => {
    expect(flechaOcupada(tecla('ArrowRight', texto('1500', 2)))).toBe(true)
    expect(flechaOcupada(tecla('ArrowLeft', texto('1500', 2)))).toBe(true)
    expect(flechaOcupada(tecla('ArrowRight', texto('1500', 4)))).toBe(false)
    expect(flechaOcupada(tecla('ArrowLeft', texto('1500', 4)))).toBe(true)
    expect(flechaOcupada(tecla('ArrowLeft', texto('1500', 0)))).toBe(false)
    expect(flechaOcupada(tecla('ArrowRight', texto('1500', 0)))).toBe(true)
  })

  it('una selección parcial es del campo, aunque toque una punta', () => {
    expect(flechaOcupada(tecla('ArrowLeft', texto('1500', 0, 2)))).toBe(true)
    expect(flechaOcupada(tecla('ArrowRight', texto('1500', 2, 4)))).toBe(true)
  })

  it('con todo seleccionado el campo está sin tocar: libre', () => {
    expect(flechaOcupada(tecla('ArrowLeft', texto('1500', 0, 4)))).toBe(false)
    expect(flechaOcupada(tecla('ArrowRight', texto('1500', 0, 4)))).toBe(false)
  })

  it('campo sin cursor legible (number) con contenido: es del campo', () => {
    expect(flechaOcupada(tecla('ArrowRight', el({ tipo: 'number', valor: '3', cumple: ['input'] })))).toBe(true)
  })

  it('↑/↓ no miran el cursor del campo de texto', () => {
    expect(flechaOcupada(tecla('ArrowDown', texto('1500', 2)))).toBe(false)
  })

  it('select, radios, pestañas y opciones con foco usan las flechas ellos', () => {
    for (const s of ['select', 'input[type="radio"]', '[role="radio"]', '[role="tab"]']) {
      expect(flechaOcupada(tecla('ArrowRight', el({ cumple: [s] }))), s).toBe(true)
      expect(flechaOcupada(tecla('ArrowUp', el({ cumple: [s] }))), s).toBe(true)
    }
  })

  it('el botón de cuenta y el grupo de cuotas, donde el foco cae solo, dejan las flechas libres', () => {
    const cuenta = el({ cumple: ['button'], dentro: ['[data-campo="cuenta"]'] })
    const cuotas = el({ dentro: ['[role="group"][aria-label="Cuotas"]'] })
    for (const t of [cuenta, cuotas]) {
      expect(flechaOcupada(tecla('ArrowLeft', t))).toBe(false)
      expect(flechaOcupada(tecla('ArrowRight', t))).toBe(false)
    }
  })

  it('ya atendida por otro, o con Shift (seleccionar): ocupada', () => {
    expect(flechaOcupada(tecla('ArrowRight', null, { defaultPrevented: true }))).toBe(true)
    expect(flechaOcupada(tecla('ArrowRight', null, { shiftKey: true }))).toBe(true)
  })
})

describe('indiceVecino', () => {
  it('da la vuelta; sin elegida, → va a la primera y ← a la última', () => {
    expect(indiceVecino(0, 1, 3)).toBe(1)
    expect(indiceVecino(2, 1, 3)).toBe(0)
    expect(indiceVecino(0, -1, 3)).toBe(2)
    expect(indiceVecino(-1, 1, 3)).toBe(0)
    expect(indiceVecino(-1, -1, 3)).toBe(2)
  })
})
