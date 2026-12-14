// T-DIS-04 carril A: motivo de la cancelación en píldoras (HU-17, RN-21: motivo obligatorio, 1–500 caracteres).
import { describe, expect, it } from 'vitest'
import { fraseCancelar, MOTIVOS_CANCELAR, motivoCancelacion } from './cancelarTicket'

describe('motivoCancelacion', () => {
  it('textos de las píldoras del lienzo', () => {
    expect(MOTIVOS_CANCELAR.map((m) => m.nombre)).toEqual(['El cliente no lo lleva', 'Error de carga', 'Otro'])
  })
  it('sin píldora elegida no se puede (no hay preelegida, decisión 9)', () => {
    expect(motivoCancelacion(null, '')).toEqual({ error: 'Elegí por qué se cancela.' })
  })
  it('una píldora manda su texto e ignora lo escrito', () => {
    expect(motivoCancelacion('no_lo_lleva', 'x')).toEqual({ motivo: 'El cliente no lo lleva' })
    expect(motivoCancelacion('error_carga', '')).toEqual({ motivo: 'Error de carga' })
  })
  it('«Otro» pide el texto, recortado, de 1 a 500 caracteres', () => {
    expect(motivoCancelacion('otro', '   ')).toEqual({ error: 'Escribí el motivo.' })
    expect(motivoCancelacion('otro', '  Se olvidó la billetera ')).toEqual({ motivo: 'Se olvidó la billetera' })
    expect(motivoCancelacion('otro', 'ñ'.repeat(500))).toEqual({ motivo: 'ñ'.repeat(500) })
    expect(motivoCancelacion('otro', 'a'.repeat(501))).toEqual({ error: 'El motivo no puede superar 500 caracteres.' })
  })
})

describe('fraseCancelar', () => {
  it('artículos y total del ticket', () => {
    expect(fraseCancelar(9, 2_320_000)).toBe('Se borran los 9 artículos ($23.200).')
    expect(fraseCancelar(1, 150_050)).toBe('Se borra el artículo ($1.500,50).')
  })
})
