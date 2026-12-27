// Auditoría 2026-12-26, U-151: la lista de acciones para filtrar va agrupada.
import { describe, expect, it } from 'vitest'
import { gruposAccion, opcionesAccion, ROTULOS_ACCION } from './auditoriaVista'

describe('acciones agrupadas', () => {
  const todas = opcionesAccion({ acciones: Object.keys(ROTULOS_ACCION), usuarios: [] })
  const grupos = gruposAccion(todas)
  it('están todas, una sola vez, y «Todas» queda afuera', () => {
    const valores = grupos.flatMap((g) => g.opciones.map((o) => o.valor))
    expect([...valores].sort()).toEqual(todas.map((o) => o.valor).filter((v) => v !== '').sort())
  })
  it('ninguna conocida cae en «Otras» y cada grupo conserva el orden alfabético', () => {
    expect(grupos.map((g) => g.nombre)).not.toContain('Otras')
    const caja = grupos.find((g) => g.nombre === 'Caja y turno')!
    expect(caja.opciones.map((o) => o.valor)).toContain('CIERRE_Z')
    expect(caja.opciones.map((o) => o.nombre)).toEqual([...caja.opciones.map((o) => o.nombre)].sort((a, b) => a.localeCompare(b, 'es')))
  })
  it('un código nuevo va en «Otras»', () => {
    expect(gruposAccion(opcionesAccion({ acciones: ['ALGO_NUEVO'], usuarios: [] })).map((g) => g.nombre)).toEqual(['Otras'])
  })
})
