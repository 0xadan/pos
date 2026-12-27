// RF-02 (auditoría 2026-12-26, U-110): con renglones que no se ven, el encabezado dice cuántos hay.
import { describe, expect, it } from 'vitest'
import { textoRenglones } from './lineaTicket'

describe('textoRenglones', () => {
  it('solo cuando la lista no entra', () => {
    expect(textoRenglones(37, true)).toBe('37 renglones')
    expect(textoRenglones(8, false)).toBeNull()
  })
})
