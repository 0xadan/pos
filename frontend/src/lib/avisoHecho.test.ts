// RN-15 (auditoría 2026-12-26, U-003): lo que salió bien («Cajón abierto.», «Ticket cancelado.») se va solo con lo
// próximo que entra al ticket; no hay que cerrarlo.
import { describe, expect, it } from 'vitest'
import { seguirAvisoHecho, SIN_AVISO_HECHO, tamanoDelTicket } from './avisoHecho'

const item = (cantidadMilesimas: number) => ({ cantidadMilesimas })
const hecho = { hecho: true }

describe('seguirAvisoHecho', () => {
  it('se va cuando entra un renglón nuevo', () => {
    let s = seguirAvisoHecho(SIN_AVISO_HECHO, hecho, tamanoDelTicket({ items: [item(1000)] }))
    expect(s.cerrar).toBe(false)
    s = seguirAvisoHecho(s.sigue, hecho, tamanoDelTicket({ items: [item(1000)] }))
    expect(s.cerrar).toBe(false)
    s = seguirAvisoHecho(s.sigue, hecho, tamanoDelTicket({ items: [item(1000), item(350)] }))
    expect(s.cerrar).toBe(true)
  })

  it('se va cuando el mismo producto suma otra unidad', () => {
    const s = seguirAvisoHecho(SIN_AVISO_HECHO, hecho, tamanoDelTicket({ items: [item(1000)] }))
    expect(seguirAvisoHecho(s.sigue, hecho, tamanoDelTicket({ items: [item(2000)] })).cerrar).toBe(true)
  })

  it('«Ticket cancelado.» no se va cuando el ticket se vacía, sino con la primera lectura del que sigue', () => {
    let s = seguirAvisoHecho(SIN_AVISO_HECHO, hecho, tamanoDelTicket({ items: [item(1000), item(1000)] }))
    s = seguirAvisoHecho(s.sigue, hecho, tamanoDelTicket(null))
    expect(s.cerrar).toBe(false)
    s = seguirAvisoHecho(s.sigue, hecho, tamanoDelTicket({ items: [item(1000)] }))
    expect(s.cerrar).toBe(true)
  })

  it('un aviso nuevo empieza a contar desde el ticket que hay cuando sale', () => {
    const otro = { hecho: true }
    let s = seguirAvisoHecho(SIN_AVISO_HECHO, hecho, tamanoDelTicket({ items: [item(1000)] }))
    s = seguirAvisoHecho(s.sigue, otro, tamanoDelTicket({ items: [item(1000), item(1000)] }))
    expect(s.cerrar).toBe(false)
    expect(seguirAvisoHecho(s.sigue, otro, tamanoDelTicket({ items: [item(1000), item(1000), item(1000)] })).cerrar).toBe(true)
  })

  it('lo que sigue esperando (azul) y la falta de aviso no se cierran por acá', () => {
    const espera = { hecho: false }
    const s = seguirAvisoHecho(SIN_AVISO_HECHO, espera, tamanoDelTicket(null))
    expect(seguirAvisoHecho(s.sigue, espera, tamanoDelTicket({ items: [item(1000)] })).cerrar).toBe(false)
    expect(seguirAvisoHecho(SIN_AVISO_HECHO, null, tamanoDelTicket({ items: [item(1000)] })).cerrar).toBe(false)
  })
})
