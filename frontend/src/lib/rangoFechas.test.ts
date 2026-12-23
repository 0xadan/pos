// Período invertido: mismo aviso y sin pedido en todos los informes (Ganancia, Mermas y Control).
import { describe, expect, it } from 'vitest'
import { MENSAJE_RANGO_INVERTIDO, rangoInvertido } from './rangoFechas'

describe('rangoInvertido', () => {
  it('solo con las dos fechas y desde después de hasta', () => {
    expect(rangoInvertido('2026-12-10', '2026-12-01')).toBe(true)
    expect(rangoInvertido('2026-12-01', '2026-12-01')).toBe(false)
    expect(rangoInvertido('2026-12-01', '2026-12-10')).toBe(false)
    expect(rangoInvertido('', '2026-12-10')).toBe(false)
    expect(rangoInvertido('2026-12-10', '')).toBe(false)
  })
  it('el mensaje nombra los dos campos', () => {
    expect(MENSAJE_RANGO_INVERTIDO).toContain('Desde')
    expect(MENSAJE_RANGO_INVERTIDO).toContain('Hasta')
  })
})
