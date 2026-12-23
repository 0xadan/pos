// RF-82: el interruptor del asistente no apaga el resto de la IA (boletas, listas, quitar fondo).
import { describe, expect, it } from 'vitest'
import { asistenteActivo, cambiosAsistente } from './iaLlaves'

const TODAS = new Set(['ia_module_enabled', 'asistente_enabled'])

describe('llaves del asistente', () => {
  it('prendido solo si están las dos', () => {
    expect(asistenteActivo({ ia_module_enabled: true, asistente_enabled: true })).toBe(true)
    expect(asistenteActivo({ ia_module_enabled: true, asistente_enabled: false })).toBe(false)
    expect(asistenteActivo({ ia_module_enabled: false, asistente_enabled: true })).toBe(false)
  })

  it('apagarlo escribe solo el asistente y deja el módulo', () => {
    expect(cambiosAsistente(false, { ia_module_enabled: true, asistente_enabled: true }, TODAS)).toEqual({ asistente_enabled: false })
  })

  it('prenderlo con el módulo prendido escribe solo el asistente', () => {
    expect(cambiosAsistente(true, { ia_module_enabled: true, asistente_enabled: false }, TODAS)).toEqual({ asistente_enabled: true })
  })

  it('prenderlo con el módulo apagado prende los dos', () => {
    expect(cambiosAsistente(true, { ia_module_enabled: false, asistente_enabled: false }, TODAS)).toEqual({ asistente_enabled: true, ia_module_enabled: true })
  })

  it('nunca apaga el módulo, aunque estuviera apagado', () => {
    expect(cambiosAsistente(false, { ia_module_enabled: false, asistente_enabled: false }, TODAS)).toEqual({ asistente_enabled: false })
  })

  it('respeta lo que no es editable', () => {
    expect(cambiosAsistente(true, { ia_module_enabled: false }, new Set(['asistente_enabled']))).toEqual({ asistente_enabled: true })
  })
})
