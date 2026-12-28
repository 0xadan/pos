// RF-07, visual completa punto 91: lo mal escrito se dice debajo del campo CUIT (el foco se prueba en e2e).
import { describe, expect, it } from 'vitest'
import { errorDeCuit, TEXTO_CUIT } from './CuitAlta.svelte'

describe('errorDeCuit', () => {
  it.each(['20300000011', '20-30000001-1'])('«%s» tiene los 11 números', (n) => {
    expect(errorDeCuit(n)).toBe('')
  })
  it.each(['', '123', '2030000001a', '203000000111'])('«%s» no', (n) => {
    expect(errorDeCuit(n)).toBe(TEXTO_CUIT)
  })
})
