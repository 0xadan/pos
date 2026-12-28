// P-Ofertas: el margen de la ficha trunca como el del backend (RN-25); la lista y la oferta dicen lo mismo.
import { describe, expect, it } from 'vitest'
import { textoMargenDelForm, type ResumenMargen } from './margenOferta'
import { formNuevo } from './ofertasVista'

const resumen = (costoTotal: number): ResumenMargen => ({ costos: [costoTotal], costoTotal, normalTotal: 0, normalComplemento: 0, normalDisparadores: 0 })
const form = (precio: string) => ({ ...formNuevo(null, '2026-12-01'), precio })

describe('textoMargenDelForm', () => {
  it('16,639… queda en 16,63 (no redondea a 16,64)', () => {
    expect(textoMargenDelForm(form('3500'), resumen(300_080), 'pesos')).toBe('16,63')
  })
  it('sin precio o sin costo, vacío', () => {
    expect(textoMargenDelForm(form(''), resumen(300_000), 'pesos')).toBe('')
    expect(textoMargenDelForm(form('3500'), resumen(0), 'pesos')).toBe('')
  })
})
