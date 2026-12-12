// T-PC3-06 (revisión ronda 1, hallazgo caja 2): respuestas viejas descartadas. RF-55 RN-13.
import { describe, expect, it } from 'vitest'
import { crearVigencia } from './vigencia'

describe('vigencia', () => {
  it('solo el último pedido es vigente', () => {
    const v = crearVigencia()
    const a = v.nueva()
    expect(v.esVigente(a)).toBe(true)
    const b = v.nueva()
    expect(v.esVigente(a)).toBe(false)
    expect(v.esVigente(b)).toBe(true)
  })
  it('invalidar descarta lo que está en vuelo', () => {
    const v = crearVigencia()
    const a = v.nueva()
    v.invalidar()
    expect(v.esVigente(a)).toBe(false)
  })
  // RF-55: dos pedidos que resuelven en orden inverso (venta A lenta, venta B rápida): solo B se aplica.
  it('RF-55: la respuesta vieja que llega tarde no pisa a la nueva', async () => {
    const v = crearVigencia()
    let aplicado = ''
    const pedir = async (nombre: string, ms: number) => {
      const token = v.nueva()
      await new Promise((r) => setTimeout(r, ms))
      if (!v.esVigente(token)) return
      aplicado = nombre
    }
    await Promise.all([pedir('A', 30), pedir('B', 1)])
    expect(aplicado).toBe('B')
  })
  it('RF-55: desmontar invalida las respuestas en vuelo', async () => {
    const v = crearVigencia()
    let aplicado = false
    const token = v.nueva()
    const p = new Promise((r) => setTimeout(r, 5)).then(() => {
      if (v.esVigente(token)) aplicado = true
    })
    v.invalidar()
    await p
    expect(aplicado).toBe(false)
  })
})
