// RN-21 (auditoría 2026-12-26, U-098): con una cajera, Enter en «Cuánto» del descuento no marca error por un PIN que
// todavía no pudo escribir: lleva al campo del PIN. El error sale recién al confirmar desde ahí.
import { describe, expect, it } from 'vitest'
import { pasoPinAlConfirmar } from './ventanaPin'

describe('pasoPinAlConfirmar', () => {
  it('PIN vacío y Enter en otro campo: pasa al PIN, sin error', () => {
    expect(pasoPinAlConfirmar('', false)).toBe('pasar')
  })
  it('PIN vacío con el foco ya en el PIN, o con el botón: error', () => {
    expect(pasoPinAlConfirmar('', true)).toBe('error')
  })
  it('PIN corto escrito: error, esté donde esté el foco', () => {
    expect(pasoPinAlConfirmar('12', false)).toBe('error')
    expect(pasoPinAlConfirmar('12', true)).toBe('error')
  })
  it('PIN completo: sigue', () => {
    expect(pasoPinAlConfirmar('1234', false)).toBe('listo')
  })
})
