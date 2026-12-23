// Primer uso: los pasos sin backend no se ven y los que quedan se numeran sin huecos (docs/tareas/BACKEND-PENDIENTE.md).
import { describe, expect, it } from 'vitest'
import { pasoDe, pasosPrimerUso } from './primerUso'
import { PENDIENTE } from './pendientesGestion'

describe('pasos del primer uso', () => {
  it('sin el paso de la impresora quedan cuatro, en orden', () => {
    expect(pasosPrimerUso().map((p) => p.clave)).toEqual(['local', 'cobros', 'usuarios', 'productos'])
  })

  it('pasoDe acota al total de pasos que se ven', () => {
    const total = pasosPrimerUso().length
    expect(pasoDe(['4'], total)).toBe(4)
    expect(pasoDe(['5'], total)).toBe(1)
    expect(pasoDe([], total)).toBe(1)
    expect(pasoDe(['x'], total)).toBe(1)
  })

  it('con la impresora disponible vuelve el paso 2', () => {
    const todos = [
      { clave: 'local', nombre: 'a', titulo: '', bajada: '', visible: true },
      { clave: 'impresora', nombre: 'b', titulo: '', bajada: '', visible: true },
      { clave: 'cobros', nombre: 'c', titulo: '', bajada: '', visible: true },
    ] as const
    expect(pasosPrimerUso(todos).map((p) => p.clave)).toEqual(['local', 'impresora', 'cobros'])
  })
})

describe('lo que no tiene backend está apagado', () => {
  it('ninguna bandera de PENDIENTE está prendida', () => {
    expect(Object.entries(PENDIENTE).filter(([, v]) => v)).toEqual([])
  })
})
