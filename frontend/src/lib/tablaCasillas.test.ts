// Auditoría 2026-12-26, U-134 (revisor de caja): la casilla del encabezado cuenta solo las filas que se pueden marcar.
// Con una etiqueta sin precio en la cola quedaba en guion para siempre y, al tocarla, tildada sin nada marcado.
import { describe, expect, it } from 'vitest'
import { casillaTodas } from './tablaCasillas'

describe('casillaTodas', () => {
  it('todas las que se pueden marcar están marcadas: tildada, aunque haya filas que no se pueden', () => {
    expect(casillaTodas(4, 4)).toEqual({ checked: true, indeterminate: false, disabled: false })
  })
  it('algunas: en guion', () => {
    expect(casillaTodas(2, 4)).toEqual({ checked: false, indeterminate: true, disabled: false })
  })
  it('ninguna: destildada', () => {
    expect(casillaTodas(0, 4)).toEqual({ checked: false, indeterminate: false, disabled: false })
  })
  it('sin filas para marcar: apagada', () => {
    expect(casillaTodas(0, 0)).toEqual({ checked: false, indeterminate: false, disabled: true })
  })
})
