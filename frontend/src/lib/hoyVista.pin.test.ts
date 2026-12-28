// RF-75, RN-21 (auditoría 2026-12-26, B-022): los bloqueos de PIN por intentos fallidos se avisan en «Hoy», al Dueño.
// No salen en la caja ni en el Cierre Z: la cajera no tiene nada que hacer con ese aviso.
import { describe, expect, it } from 'vitest'
import { accionDeAviso, partirAvisoHoy } from './hoyVista'
import { avisosParaCaja, avisosParaCierre } from './salud'
import type { Aviso } from './saludApi'

const aviso: Aviso = {
  codigo: 'PIN_BLOQUEADO',
  nivel: 'advertencia',
  texto: 'Hubo 3 bloqueos de PIN en las últimas 24 horas: Ana y Dueño.',
  datos: { cantidad: 3, usuarios: ['Ana', 'Dueño'] },
}

describe('aviso de bloqueos de PIN', () => {
  it('no sale en la caja ni en el Cierre Z', () => {
    expect(avisosParaCaja([aviso])).toEqual([])
    expect(avisosParaCierre([aviso])).toEqual([])
  })

  it('en «Hoy» va para tener en cuenta, con su detalle y el botón a la Auditoría', () => {
    const p = partirAvisoHoy(aviso)
    expect(p.titulo).toBe('Hubo 3 bloqueos de PIN en las últimas 24 horas: Ana y Dueño.')
    expect(p.detalle).toBe('Alguien escribió mal un PIN cinco veces seguidas. Mirá cuándo fue.')
    expect(p.grupo).toBe('tener-en-cuenta')
    expect(accionDeAviso('PIN_BLOQUEADO')).toEqual({ rotulo: 'Ir a Auditoría', href: '#/informes/control/auditoria' })
  })
})
