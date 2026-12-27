// RF-20, CP-45 (auditoría 2026-12-26, U-083): al cerrar los tickets que se abrieron desde el Cierre Z, vuelve el Cierre Z.
import { describe, expect, it } from 'vitest'
import { pasoVolverAlCierre } from './volverAlCierre'

const BASE = { esperaAbierta: false, productosEnTicket: 0, turnoAbierto: true }

describe('pasoVolverAlCierre', () => {
  it('con la lista a la vista, espera', () => expect(pasoVolverAlCierre({ ...BASE, esperaAbierta: true })).toBe('seguir'))
  it('al cerrarla sin productos, reabre', () => expect(pasoVolverAlCierre(BASE)).toBe('reabrir'))
  it('si se retomó un ticket, no', () => expect(pasoVolverAlCierre({ ...BASE, productosEnTicket: 2 })).toBe('olvidar'))
  it('sin turno, no', () => expect(pasoVolverAlCierre({ ...BASE, turnoAbierto: false })).toBe('olvidar'))
})
