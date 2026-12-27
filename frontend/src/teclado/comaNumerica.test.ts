// RN-15, RF-27, RN-22 (auditoría 2026-12-25, I3): la tecla «.» en los importes y en el porcentaje del ajuste.
import { beforeAll, describe, expect, it } from 'vitest'
import { escribirComaNumerica } from './comaNumerica'
import { entradaDesdeTexto, formatearEntrada } from '../lib/montoEntrada'
import { crearGuardaRafaga } from '../lib/rafaga'

beforeAll(() => {
  // Vitest corre sin DOM.
  globalThis.InputEvent ??= class extends Event {
    inputType: string
    constructor(tipo: string, init: InputEventInit) {
      super(tipo, init)
      this.inputType = init.inputType ?? ''
    }
  } as unknown as typeof InputEvent
})

function campo(value: string, selectionStart = value.length, selectionEnd = selectionStart) {
  return {
    value,
    selectionStart,
    selectionEnd,
    eventos: [] as InputEvent[],
    dispatchEvent(ev: InputEvent) {
      this.eventos.push(ev)
      this.value = formatearEntrada(entradaDesdeTexto(this.value)).replace('$', '')
    },
    setSelectionRange(i: number, f: number) {
      this.selectionStart = i
      this.selectionEnd = f
    },
  }
}

function teclear(c: ReturnType<typeof campo>, code: string, porcentaje?: boolean): boolean {
  let frenada = false
  const ev = { key: '.', code, ctrlKey: false, altKey: false, metaKey: false, currentTarget: c, preventDefault: () => (frenada = true) }
  escribirComaNumerica(ev as unknown as KeyboardEvent, porcentaje)
  return frenada
}

describe('escribirComaNumerica', () => {
  it.each([
    ['al final', campo('1.500'), '1.500,', 6],
    ['donde está el cursor, con los miles reacomodados', campo('150.050', 5), '1.500,50', 6],
    ['en lugar de lo elegido', campo('3.300,50', 0, 8), '0,', 2],
  ])('el punto del numérico escribe la coma %s', (_, c, texto, cursor) => {
    expect(teclear(c, 'NumpadDecimal')).toBe(true)
    expect(c.value).toBe(texto)
    expect(c.selectionStart).toBe(cursor)
  })

  it('con una coma ya escrita no cambia nada', () => {
    const c = campo('1,5')
    expect(teclear(c, 'NumpadDecimal')).toBe(true)
    expect(c.value).toBe('1,5')
    expect(c.eventos).toHaveLength(0)
  })

  it('el punto principal separa miles en un importe y es la coma en un porcentaje', () => {
    const importe = campo('1')
    expect(teclear(importe, 'Period')).toBe(false)
    expect(importe.value).toBe('1')
    const porcentaje = campo('2')
    expect(teclear(porcentaje, 'Period', true)).toBe(true)
    expect(porcentaje.value).toBe('2,')
  })

  it('la guarda del lector no la toma por la vuelta atrás de una lectura', () => {
    const c = campo('1500')
    teclear(c, 'NumpadDecimal')
    const aplicados: string[] = []
    const guarda = crearGuardaRafaga<string>({ capturar: () => '1', aplicar: (p) => aplicados.push(p), esDeRafaga: () => true })
    guarda.alTeclear({ key: '5' } as KeyboardEvent)
    expect(guarda.restaurarSi(c.eventos[0], () => true)).toBe(false)
    expect(guarda.restaurarSi(new Event('input'), () => true)).toBe(true)
    expect(aplicados).toEqual(['1'])
  })
})
