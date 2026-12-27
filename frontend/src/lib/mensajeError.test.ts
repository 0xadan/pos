// F-101: un solo «mensaje del error» para todas las pantallas (RNF-04).
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION, mensajeError } from './api'

describe('mensajeError', () => {
  it('sin conexión: siempre el texto de sin conexión, traiga el mensaje que traiga', () => {
    expect(mensajeError(new ErrorApi('sin_conexion', 'x', 0))).toBe(MENSAJE_SIN_CONEXION)
    expect(mensajeError(new ErrorApi('sin_conexion', MENSAJE_GENERICO, 0))).toBe(MENSAJE_SIN_CONEXION)
  })
  it('otro código: el mensaje del backend, tal cual (también vacío)', () => {
    expect(mensajeError(new ErrorApi('otro', 'Código repetido', 409))).toBe('Código repetido')
    expect(mensajeError(new ErrorApi('otro', '', 500))).toBe('')
  })
  it('lo que no es de la API: el genérico', () => {
    expect(mensajeError(new Error('boom'))).toBe(MENSAJE_GENERICO)
    expect(mensajeError(null)).toBe(MENSAJE_GENERICO)
    expect(mensajeError(undefined)).toBe(MENSAJE_GENERICO)
    expect(mensajeError('texto')).toBe(MENSAJE_GENERICO)
  })
  it('extra gana cuando contesta; si no, sigue el camino normal', () => {
    class Propio extends Error {}
    const extra = (e: unknown) => (e instanceof Propio ? e.message : undefined)
    expect(mensajeError(new Propio('No se guardó.'), extra)).toBe('No se guardó.')
    expect(mensajeError(new Error('boom'), extra)).toBe(MENSAJE_GENERICO)
    expect(mensajeError(new ErrorApi('sin_conexion', 'x', 0), extra)).toBe(MENSAJE_SIN_CONEXION)
    expect(mensajeError(new ErrorApi('otro', 'Código repetido', 409), extra)).toBe('Código repetido')
  })
})
