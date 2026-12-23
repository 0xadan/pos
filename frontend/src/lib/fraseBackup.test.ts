// T-PC6-14 tanda 1. RNF-04 RN-21 RN-15 CP-44: lógica pura de la frase del backup.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import { TEXTO_FRASE_INVALIDA, errorDeFrase, fechaCargada, tarjetaFrase, validarFrase } from './fraseBackup'

describe('validarFrase', () => {
  it('vacía: «Escribí la contraseña.» bajo Frase', () => {
    expect(validarFrase('', '')).toEqual({ campo: 'frase', texto: 'Escribí la contraseña.' })
  })
  it('distintas: «Las dos contraseñas no coinciden.» bajo Repetila', () => {
    expect(validarFrase('uno dos', 'uno dos ')).toEqual({ campo: 'repetida', texto: 'Las dos contraseñas no coinciden.' })
  })
  it('iguales: sin error', () => {
    expect(validarFrase('caballo verde', 'caballo verde')).toBeNull()
  })
})

describe('errorDeFrase', () => {
  const e = (codigo: string, mensaje = 'x') => new ErrorApi(codigo, mensaje, 400)
  it('frase_invalida usa el texto corto del Dueño bajo Frase', () => {
    expect(errorDeFrase(e('frase_invalida', 'La frase no puede empezar ni terminar con espacios…'))).toEqual({ campo: 'frase', texto: TEXTO_FRASE_INVALIDA })
    expect(TEXTO_FRASE_INVALIDA).toBe('Sin espacios al principio o al final y hasta 200 caracteres.')
  })
  it('frase_vacia y frases_distintas van bajo su campo', () => {
    expect(errorDeFrase(e('frase_vacia'))?.campo).toBe('frase')
    expect(errorDeFrase(e('frases_distintas'))?.campo).toBe('repetida')
  })
  it('otro error: no es de campo', () => {
    expect(errorDeFrase(e('datos_invalidos'))).toBeNull()
    expect(errorDeFrase(new Error('x'))).toBeNull()
  })
})

describe('tarjetaFrase', () => {
  it('sin cargar: insignia roja y «Cargar contraseña»', () => {
    expect(tarjetaFrase({ cargada: false, cargadaEn: null })).toEqual({ insignia: { tono: 'error', texto: '✕ Sin cargar' }, boton: 'Cargar contraseña', detalle: '' })
  })
  it('cargada: insignia verde con fecha en Buenos Aires y «Cambiar»', () => {
    expect(tarjetaFrase({ cargada: true, cargadaEn: '2026-12-15T02:00:00Z' })).toEqual({
      insignia: { tono: 'exito', texto: '✓ Cargada' },
      boton: 'Cambiar',
      detalle: 'Cargada el 14/12/2026',
    })
  })
  it('fechaCargada: dd/mm/aaaa', () => {
    expect(fechaCargada('2026-12-15T12:00:00Z')).toBe('15/12/2026')
  })
})
