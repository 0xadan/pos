// RF-36, propuesta 0143: el renglón de vencimientos de Hoy.
import { describe, expect, it } from 'vitest'
import { resumenVencen } from './hoyVencen'

const HOY = '2026-12-26'
const p = (nombre: string, venceEl: string | null, tipo: 'NORMAL' | 'PRECIO_LIBRE' = 'NORMAL') => ({ nombre, venceEl, tipo })

describe('resumenVencen', () => {
  it('sin ninguno cerca no hay renglón', () => {
    expect(resumenVencen([], HOY)).toBeNull()
    expect(resumenVencen([p('Arroz', '2027-03-01'), p('Sal', null)], HOY)).toBeNull()
  })
  it('uno solo: el botón va derecho a su oferta', () => {
    const leche = p('Leche', '2026-12-27')
    expect(resumenVencen([leche], HOY)).toEqual({ titulo: '1 producto vence esta semana.', detalle: 'Leche (mañana).', conOferta: true, unico: leche })
  })
  it('separa los que ya vencieron y nombra tres', () => {
    const r = resumenVencen([p('Pan', '2026-12-24'), p('Leche', '2026-12-26'), p('Yogur', '2026-12-28'), p('Queso', '2027-01-02')], HOY)
    expect(r).toMatchObject({ titulo: '1 producto ya venció y 3 vencen esta semana.', detalle: 'Pan (vencido), Leche (hoy), Yogur (en 2 días) y 1 más.', conOferta: true, unico: null })
  })
  it('a lo vencido no se le arma oferta', () => {
    expect(resumenVencen([p('Pan', '2026-12-24')], HOY)).toMatchObject({ titulo: '1 producto ya venció.', conOferta: false, unico: null })
  })
})
